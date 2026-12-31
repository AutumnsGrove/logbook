package store_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func TestOpenSnapshotRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data", "a.db")
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	info, err := os.Stat(path)
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("database mode %v %v", info.Mode(), err)
	}
	copyTo := filepath.Join(dir, "restore", "a.db")
	for range 2 { // the second run replaces the first
		if err = s.Snapshot(t.Context(), copyTo); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := store.Open(t.Context(), copyTo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = restored.Close() }()
	want, _ := s.Version(t.Context())
	got, err := restored.Version(t.Context())
	if err != nil || got != want || got == 0 {
		t.Fatalf("restored version %d want %d %v", got, want, err)
	}
}

func TestVerify(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(t.Context(), filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for _, title := range []string{"Water the plants", "Post the parcel"} {
		if _, err := s.AddTodo(t.Context(), title); err != nil {
			t.Fatal(err)
		}
	}
	copyTo := filepath.Join(dir, "snap.db")
	if err := s.Snapshot(t.Context(), copyTo); err != nil {
		t.Fatal(err)
	}
	if info, err := store.Verify(t.Context(), copyTo); err != nil || info.Todos != 2 {
		t.Fatalf("got %+v %v", info, err)
	}

	// A snapshot that is not a database, or is not there, is refused.
	bad := filepath.Join(dir, "bad.db")
	if err := os.WriteFile(bad, []byte("this is not a database, not even slightly"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Verify(t.Context(), bad); err == nil {
		t.Fatal("verified garbage")
	}
	if _, err := store.Verify(t.Context(), filepath.Join(dir, "missing.db")); err == nil {
		t.Fatal("verified a missing file")
	}
}

func TestOpenRefusesGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	if err := os.WriteFile(path, []byte("this is not a database, not even slightly"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := store.Open(t.Context(), path); err == nil {
		_ = s.Close()
		t.Fatal("opened garbage")
	}
}
