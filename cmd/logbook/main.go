// Command logbook serves Logbook. "serve" runs it, "healthcheck" asks a running one whether it is up
// (a distroless image has no curl), "snapshot" copies the database before an update, "doctor"
// checks the install, "version" prints the build and "pushkey" prints a new Web Push key for .env.
// "--env-file <path>" before the command reads settings from a file.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/AutumnsGrove/logbook/internal/assist"
	"github.com/AutumnsGrove/logbook/internal/config"
	"github.com/AutumnsGrove/logbook/internal/push"
	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
	"github.com/AutumnsGrove/logbook/internal/update"
	"github.com/AutumnsGrove/logbook/internal/version"
	"github.com/AutumnsGrove/logbook/internal/webui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout)
	stop()
	if err != nil {
		slog.Error("logbook", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, out io.Writer) error {
	if len(args) > 0 && args[0] == "--env-file" {
		if len(args) < 2 {
			return errors.New("--env-file needs a path")
		}
		withFile, err := config.WithFile(getenv, args[1])
		if err != nil {
			return err
		}
		getenv, args = withFile, args[2:]
	}
	// Before the settings are checked: the updater asks a build for its version whatever they say.
	if len(args) > 0 && args[0] == "version" {
		_, err := fmt.Fprintln(out, version.Version)
		return err
	}
	cfg, err := config.From(getenv)
	if err != nil {
		return err
	}
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		return serveLogged(ctx, cfg)
	case "healthcheck":
		return healthcheck(ctx, cfg.Addr)
	case "snapshot":
		return snapshot(ctx, cfg, args[1:], out)
	case "doctor":
		return doctor(ctx, cfg, time.Now(), out)
	case "pushkey":
		return pushkey(out)
	default:
		return fmt.Errorf("unknown command %q: use serve, healthcheck, snapshot, doctor, version or pushkey", cmd)
	}
}

// The log is kept from one start to the next, up to about this size twice over.
const maxLog = 5 << 20

// serveLogged sends the log, and the reason serving stopped, to the log file when there is one.
func serveLogged(ctx context.Context, cfg config.Config) error {
	if cfg.LogFile == "" {
		return serve(ctx, cfg)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.LogFile), 0o700); err != nil {
		return fmt.Errorf("make log directory: %w", err)
	}
	if info, err := os.Stat(cfg.LogFile); err == nil && info.Size() > maxLog {
		if err := os.Rename(cfg.LogFile, cfg.LogFile+".1"); err != nil {
			return fmt.Errorf("rotate log: %w", err)
		}
	}
	f, err := os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer func() { _ = f.Close() }()
	previous := slog.Default()
	defer slog.SetDefault(previous)
	slog.SetDefault(slog.New(slog.NewTextHandler(f, nil)))
	if err := serve(ctx, cfg); err != nil {
		slog.Error("logbook stopped", "err", err)
		return err
	}
	return nil
}

func serve(ctx context.Context, cfg config.Config) error {
	db, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	web, err := webui.FS()
	if err != nil {
		return fmt.Errorf("open embedded app: %w", err)
	}
	handler := server.Config{
		AllowedHosts: cfg.AllowedHosts,
		FrameOrigins: cfg.FrameOrigins,
		Version:      version.Version,
		Web:          web,
		Update:       update.Dir(cfg.UpdateDir),
		Todos:        db,
		PushStore:    db,
		Habits:       db,
		LastDones:    db,
		Goals:        db,
		Journal:      db,
		Backup:       func() (time.Time, bool, error) { return backupHeartbeat(cfg.DataDir) },
	}
	if cfg.ModelKey != "" {
		handler.Assistant = assist.New(assist.Config{
			Key: cfg.ModelKey, BaseURL: cfg.ModelBaseURL, ZDR: cfg.ModelZDR,
			DecisionModel: cfg.DecisionModel, ChatModel: cfg.ChatModel, CapUSD: cfg.ModelCapUSD, Store: db,
		})
	}
	if cfg.VAPIDKey != "" {
		sender, err := push.New(cfg.VAPIDKey)
		if err != nil {
			return fmt.Errorf("LOGBOOK_VAPID_KEY: %w", err)
		}
		handler.Push = sender
		go server.RunNudges(ctx, sender, db, db)
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(handler),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.Addr, "version", version.Version)

	select {
	case err := <-failed:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}

// pushkey prints a fresh private Web Push key for LOGBOOK_VAPID_KEY. Replace one and every phone
// has to turn notifications on again.
func pushkey(out io.Writer) error {
	key, err := push.GenerateKey()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, key)
	return err
}

func healthcheck(ctx context.Context, addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("read address: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort("127.0.0.1", port)+"/healthz", nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("probe: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("probe: status %d", res.StatusCode)
	}
	return nil
}

// snapshot writes a consistent copy of the database inside backups/ in the data directory. -out
// picks the file: the updater's default is backups/pre-update.db, the nightly backup uses its own
// name. Staying inside backups/ keeps a snapshot from overwriting the live database or its sidecars.
func snapshot(ctx context.Context, cfg config.Config, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	rel := fs.String("out", filepath.Join("backups", "pre-update.db"), "snapshot path inside the data directory")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("snapshot: unexpected argument %q", fs.Arg(0))
	}
	clean := filepath.Clean(*rel)
	if filepath.IsAbs(clean) || !strings.HasPrefix(clean, "backups"+string(filepath.Separator)) {
		return fmt.Errorf("snapshot: -out must be a file inside backups/ in the data directory")
	}
	dest := filepath.Join(cfg.DataDir, clean)
	db, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	serr := db.Snapshot(ctx, dest)
	_ = db.Close()
	if serr != nil {
		return serr
	}
	info, err := store.Verify(ctx, dest)
	if err != nil {
		return fmt.Errorf("verify snapshot: %w", err)
	}
	_, err = fmt.Fprintf(out, "snapshot ok: %s (%d to-do(s))\n", clean, info.Todos)
	return err
}

// doctor prints one line per check and fails if any did. It never prints a value from .env.
func doctor(ctx context.Context, cfg config.Config, now time.Time, out io.Writer) error {
	failed := 0
	report := func(name string, err error) {
		if err != nil {
			failed++
			_, _ = fmt.Fprintf(out, "FAIL %s: %v\n", name, err)
			return
		}
		_, _ = fmt.Fprintf(out, "ok   %s\n", name)
	}
	report("listens on loopback", nil) // config.From refused anything else already
	db, err := store.Open(ctx, cfg.DatabasePath())
	report("data directory and database", err)
	if err == nil {
		_ = db.Close()
		info, statErr := os.Stat(cfg.DatabasePath()) //nolint:gosec // the operator's own data directory
		// Windows has no Unix mode bits to check: it reports every file as readable.
		if statErr == nil && runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			statErr = fmt.Errorf("mode is %o, run chmod 600", info.Mode().Perm())
		}
		report("database is private", statErr)
	}
	report("update watcher", update.Dir(cfg.UpdateDir).Alive(now))
	// The nightly backup's heartbeat: none yet is a warning (a fresh box has not had its first
	// night), an unreadable or stale one is a failure.
	at, ok, herr := backupHeartbeat(cfg.DataDir)
	switch {
	case herr != nil:
		report("backup heartbeat", herr)
	case !ok:
		_, _ = fmt.Fprintf(out, "warn backup heartbeat: none yet: the nightly backup has not run on this box\n")
	case now.Sub(at) > 48*time.Hour:
		report("backup heartbeat", fmt.Errorf("last backup was %s ago; check logbook-backup.timer and the backup log", now.Sub(at).Round(time.Hour)))
	default:
		_, _ = fmt.Fprintf(out, "ok   backup heartbeat (last backup %s ago)\n", now.Sub(at).Round(time.Minute))
	}
	if failed > 0 {
		return fmt.Errorf("%d check(s) failed", failed)
	}
	return nil
}

// backupHeartbeat reads data/backups/heartbeat, the UTC stamp the backup script writes on success.
func backupHeartbeat(dataDir string) (at time.Time, ok bool, err error) {
	raw, err := os.ReadFile(filepath.Join(dataDir, "backups", "heartbeat")) //nolint:gosec // the operator's own data directory
	if errors.Is(err, os.ErrNotExist) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("read heartbeat: %w; check the data directory", err)
	}
	at, err = time.Parse(time.RFC3339, strings.TrimSpace(string(raw)))
	if err != nil {
		return time.Time{}, false, fmt.Errorf("unreadable timestamp: %w", err)
	}
	return at, true, nil
}
