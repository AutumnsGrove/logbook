package invariants

import (
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/store"

	_ "modernc.org/sqlite"
)

// Tables only the hosted copy needs, such as its login (docs/HOSTED.md).
var hostedOnly = []string{"sessions", "login_attempts"}

// schemaOf reads every table and index as its SQL with the layout taken out, so that a column added
// by ALTER TABLE compares equal to one written in CREATE TABLE.
func schemaOf(t *testing.T, path string) map[string]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.QueryContext(t.Context(), "SELECT name, sql FROM sqlite_schema WHERE sql IS NOT NULL")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var name, body string
		if err := rows.Scan(&name, &body); err != nil {
			t.Fatal(err)
		}
		out[name] = strings.Join(strings.Fields(body), "")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// The hosted copy keeps the same tables as the installs, so that sharing later stays possible
// (docs/COLLABORATION.md). A change to store.go's migrations needs a matching D1 migration.
func TestHostedSchemaMatchesGo(t *testing.T) {
	dir := t.TempDir()
	goPath := filepath.Join(dir, "go.db")
	s, err := store.Open(t.Context(), goPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}

	files, err := filepath.Glob("../../worker/migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no D1 migrations found: %v", err)
	}
	slices.Sort(files)
	d1Path := filepath.Join(dir, "d1.db")
	db, err := sql.Open("sqlite", "file:"+d1Path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		body, err := os.ReadFile(f) //nolint:gosec // the repo's own migrations
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(t.Context(), string(body)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	want, got := schemaOf(t, goPath), schemaOf(t, d1Path)
	for _, name := range hostedOnly {
		delete(got, name)
	}
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if got[name] != want[name] {
			t.Errorf("%s differs\n  go: %s\n  d1: %s", name, want[name], got[name])
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("%s is only in the D1 migrations: add it to hostedOnly if that is meant", name)
		}
	}
}
