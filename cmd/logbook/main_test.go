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

	"github.com/AutumnsGrove/logbook/internal/push"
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
