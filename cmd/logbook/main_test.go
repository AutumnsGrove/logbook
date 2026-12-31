package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AutumnsGrove/logbook/internal/push"
	"github.com/AutumnsGrove/logbook/internal/store"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestHealthcheck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		ok     bool
	}{{"happy", http.StatusOK, true}, {"bad", http.StatusInternalServerError, false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) }))
			defer srv.Close()
			_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			if err := healthcheck(t.Context(), ":"+port); (err == nil) != tc.ok {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestPushkeyAndBadKey(t *testing.T) {
	var out bytes.Buffer
	if err := run(t.Context(), []string{"pushkey"}, env(nil), &out); err != nil {
		t.Fatal(err)
	}
	if _, err := push.New(strings.TrimSpace(out.String())); err != nil {
		t.Fatalf("pushkey printed something unusable: %v", err)
	}

	dir := t.TempDir()
	getenv := env(map[string]string{
		"LOGBOOK_DATA_DIR":   filepath.Join(dir, "data"),
		"LOGBOOK_UPDATE_DIR": filepath.Join(dir, "signal"),
		"LOGBOOK_VAPID_KEY":  "not a key",
	})
	if err := run(t.Context(), []string{"serve"}, getenv, &out); err == nil || !strings.Contains(err.Error(), "LOGBOOK_VAPID_KEY") {
		t.Fatalf("a bad key must stop startup, got %v", err)
	}
}

func TestSnapshotAndDoctor(t *testing.T) {
	dir := t.TempDir()
	getenv := env(map[string]string{
		"LOGBOOK_DATA_DIR":   filepath.Join(dir, "data"),
		"LOGBOOK_UPDATE_DIR": filepath.Join(dir, "signal"),
	})
	var out bytes.Buffer
	if err := run(t.Context(), []string{"snapshot"}, getenv, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "backups", "pre-update.db")); err != nil {
		t.Fatal(err)
	}
	// With no watcher heartbeat the doctor says so and fails.
	if err := run(t.Context(), []string{"doctor"}, getenv, &out); err == nil || !strings.Contains(out.String(), "FAIL update watcher") {
		t.Fatalf("got %v\n%s", err, out.String())
	}
	if err := run(t.Context(), []string{"nonsense"}, getenv, &out); err == nil {
		t.Fatal("an unknown command must fail")
	}
	if !strings.Contains(out.String(), "warn backup heartbeat: none yet") {
		t.Fatalf("a fresh box should warn about no backup yet:\n%s", out.String())
	}
}

func TestSnapshotOutAndBackupHeartbeat(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	getenv := env(map[string]string{
		"LOGBOOK_DATA_DIR":   data,
		"LOGBOOK_UPDATE_DIR": filepath.Join(dir, "signal"),
	})
	db, err := store.Open(t.Context(), filepath.Join(data, "logbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddTodo(t.Context(), "Water the plants"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	var out bytes.Buffer
	if err := run(t.Context(), []string{"snapshot", "-out", "backups/logbook-2026-12-31.db"}, getenv, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(data, "backups", "logbook-2026-12-31.db")); err != nil {
		t.Fatal(err)
	}
	want := "snapshot ok: " + filepath.Join("backups", "logbook-2026-12-31.db") + " (1 to-do(s))"
	if !strings.Contains(out.String(), want) {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
	for name, args := range map[string][]string{
		"escape":         {"snapshot", "-out", "../outside.db"},
		"absolute":       {"snapshot", "-out", filepath.Join(dir, "outside.db")},
		"live database":  {"snapshot", "-out", "logbook.db"},
		"backups itself": {"snapshot", "-out", "backups"},
		"dotdot":         {"snapshot", "-out", "backups/../logbook.db"},
		"extra arg":      {"snapshot", "extra"},
		"bad flag":       {"snapshot", "-nope"},
	} {
		if err := run(t.Context(), args, getenv, &out); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	writeBeat := func(body string) {
		t.Helper()
		beat := filepath.Join(data, "backups", "heartbeat")
		if err := os.MkdirAll(filepath.Dir(beat), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(beat, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fresh := time.Now().UTC().Format(time.RFC3339) + "\n"
	writeBeat(fresh)
	out.Reset()
	_ = run(t.Context(), []string{"doctor"}, getenv, &out)
	if !strings.Contains(out.String(), "ok   backup heartbeat") {
		t.Fatalf("fresh heartbeat:\n%s", out.String())
	}
	stale := time.Now().UTC().Add(-49*time.Hour).Format(time.RFC3339) + "\n"
	writeBeat(stale)
	out.Reset()
	_ = run(t.Context(), []string{"doctor"}, getenv, &out)
	if !strings.Contains(out.String(), "FAIL backup heartbeat") {
		t.Fatalf("stale heartbeat:\n%s", out.String())
	}
	writeBeat("not a time\n")
	out.Reset()
	_ = run(t.Context(), []string{"doctor"}, getenv, &out)
	if !strings.Contains(out.String(), "FAIL backup heartbeat") {
		t.Fatalf("garbled heartbeat:\n%s", out.String())
	}
}

func TestVersionCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run(t.Context(), []string{"version"}, env(nil), &out); err != nil || out.String() != "dev\n" {
		t.Fatalf("got %q %v", out.String(), err)
	}
}

func TestEnvFileFlag(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".env")
	if err := os.WriteFile(file, []byte("LOGBOOK_DATA_DIR="+filepath.Join(dir, "from-file")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"--env-file", file, "snapshot"}, env(nil), &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "from-file", "backups", "pre-update.db")); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"--env-file"}, env(nil), &out); err == nil {
		t.Fatal("a flag with no path must fail")
	}
}

// A background task has no console, so a failure to serve has to reach the log file.
func TestServeWritesLogFile(t *testing.T) {
	dir := t.TempDir()
	busy := httptest.NewServer(http.NotFoundHandler())
	defer busy.Close()
	log := filepath.Join(dir, "logs", "logbook.log")
	getenv := env(map[string]string{
		"LOGBOOK_ADDR":     busy.Listener.Addr().String(),
		"LOGBOOK_DATA_DIR": filepath.Join(dir, "data"),
		"LOGBOOK_LOG_FILE": log,
	})
	var out bytes.Buffer
	if err := run(t.Context(), []string{"serve"}, getenv, &out); err == nil {
		t.Fatal("the port is taken")
	}
	body, err := os.ReadFile(log)
	if err != nil || !strings.Contains(string(body), "listen") {
		t.Fatalf("got %q %v", body, err)
	}
}
