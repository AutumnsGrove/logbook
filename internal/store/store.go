// Package store is the SQLite database: append-only migrations and the pre-update snapshot.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	_ "modernc.org/sqlite" // pure Go SQLite, so CGO stays off
)

// Store owns the database: one writer, and a pool of readers so a slow read never queues the rest
// (house sheet 2.4, trap 22).
type Store struct {
	db     *sql.DB
	read   *sql.DB
	origin string // this install's id, stamped on what it creates
}

// migrations are positional and append only. Never edit one that has shipped.
var migrations = []string{
	`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT`,
	// Ids are unique across installs, times are UTC and a delete leaves a row, so that sharing between
	// two installs stays possible (docs/COLLABORATION.md).
	`CREATE TABLE todos (
		id         TEXT PRIMARY KEY,
		title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		done_at    TEXT,
		deleted_at TEXT
	) STRICT`,
	// One row per phone that turned notifications on. The endpoint is the push service's URL and
	// the browser gives a new one when a subscription is replaced.
	`CREATE TABLE push_subscriptions (
		endpoint   TEXT PRIMARY KEY,
		p256dh     TEXT NOT NULL,
		auth       TEXT NOT NULL,
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	) STRICT`,
	// Habits count days per week, never streaks: a missed day resets nothing (decision 34, mockups
	// kinds.html). Day is the phone's own calendar day, so weeks are the person's weeks.
	`CREATE TABLE habits (
		id         TEXT PRIMARY KEY,
		title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
		per_week   INTEGER NOT NULL CHECK (per_week BETWEEN 1 AND 7),
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		deleted_at TEXT
	) STRICT;
	CREATE TABLE habit_checks (
		habit_id TEXT NOT NULL REFERENCES habits(id),
		day      TEXT NOT NULL,
		origin   TEXT NOT NULL,
		created_at TEXT NOT NULL,
		PRIMARY KEY (habit_id, day)
	) STRICT`,
	// Last done: something you do again and again, with an optional usual gap in days.
	`CREATE TABLE last_dones (
		id           TEXT PRIMARY KEY,
		title        TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
		usual_days   INTEGER NOT NULL DEFAULT 0 CHECK (usual_days BETWEEN 0 AND 3650),
		origin       TEXT NOT NULL,
		created_at   TEXT NOT NULL,
		updated_at   TEXT NOT NULL,
		deleted_at   TEXT
	) STRICT;
	CREATE TABLE last_done_events (
		id         TEXT PRIMARY KEY,
		item_id    TEXT NOT NULL REFERENCES last_dones(id),
		done_on    TEXT NOT NULL,
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		UNIQUE (item_id, done_on)
	) STRICT`,
	// The rest of the pitch (mockups/2026-12-30): what a to-do can carry, mood, goals, the monthly
	// line and settings. Deletes stay soft, so sharing between installs stays possible.
	`ALTER TABLE todos ADD COLUMN due_on TEXT NOT NULL DEFAULT '';
	ALTER TABLE todos ADD COLUMN weight INTEGER NOT NULL DEFAULT 0 CHECK (weight BETWEEN 0 AND 3);
	ALTER TABLE todos ADD COLUMN weight_suggested INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE todos ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE todos ADD COLUMN notes TEXT NOT NULL DEFAULT '';
	ALTER TABLE todos ADD COLUMN first_step TEXT NOT NULL DEFAULT '';
	CREATE TABLE moods (
		id         TEXT PRIMARY KEY,
		day        TEXT NOT NULL,
		halves     INTEGER NOT NULL CHECK (halves BETWEEN 2 AND 10),
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL
	) STRICT;
	CREATE INDEX moods_day ON moods (day);
	CREATE TABLE goals (
		id         TEXT PRIMARY KEY,
		kind       TEXT NOT NULL CHECK (kind IN ('yearly', 'project')),
		title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
		year       INTEGER NOT NULL DEFAULT 0,
		note       TEXT NOT NULL DEFAULT '',
		loop       TEXT NOT NULL DEFAULT '[]',
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		deleted_at TEXT
	) STRICT;
	CREATE TABLE goal_steps (
		id         TEXT PRIMARY KEY,
		goal_id    TEXT NOT NULL REFERENCES goals(id),
		title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		done_at    TEXT,
		deleted_at TEXT
	) STRICT;
	CREATE TABLE goal_entries (
		id         TEXT PRIMARY KEY,
		goal_id    TEXT NOT NULL REFERENCES goals(id),
		title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
		day        TEXT NOT NULL,
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		deleted_at TEXT
	) STRICT;
	CREATE TABLE checkins (
		month      TEXT PRIMARY KEY,
		note       TEXT NOT NULL,
		origin     TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	) STRICT`,
	// What each model call cost, for the monthly cap (decision 29).
	`CREATE TABLE model_calls (
		id                TEXT PRIMARY KEY,
		purpose           TEXT NOT NULL,
		model             TEXT NOT NULL,
		cost_usd          REAL NOT NULL,
		prompt_tokens     INTEGER NOT NULL,
		completion_tokens INTEGER NOT NULL,
		origin            TEXT NOT NULL,
		created_at        TEXT NOT NULL
	) STRICT;
	CREATE INDEX model_calls_at ON model_calls (created_at)`,
}

// Open creates the file private to its owner and brings it up to date.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("make data directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // the operator's own data directory
	switch {
	case err == nil:
		_ = f.Close()
	case !errors.Is(err, fs.ErrExist):
		return nil, fmt.Errorf("create database: %w", err)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.setUp(ctx, path); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) setUp(ctx context.Context, path string) error {
	if err := s.migrate(ctx); err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("name this install: %w", err)
	}
	if _, err = s.db.ExecContext(ctx, "INSERT INTO meta (key, value) VALUES ('install_id', ?) ON CONFLICT DO NOTHING",
		id.String()); err != nil {
		return fmt.Errorf("name this install: %w", err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key = 'install_id'").Scan(&s.origin); err != nil {
		return fmt.Errorf("read the install id: %w", err)
	}
	read, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=query_only(1)")
	if err != nil {
		return fmt.Errorf("open readers: %w", err)
	}
	read.SetMaxOpenConns(4)
	s.read = read
	return nil
}

// Close releases the database.
func (s *Store) Close() error {
	var readErr error
	if s.read != nil {
		readErr = s.read.Close()
	}
	return errors.Join(readErr, s.db.Close())
}

// Version is the number of migrations applied.
func (s *Store) Version(ctx context.Context) (int, error) {
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return v, nil
}

func (s *Store) migrate(ctx context.Context) error {
	have, err := s.Version(ctx)
	if err != nil {
		return err
	}
	if have > len(migrations) {
		return fmt.Errorf("the database is at version %d, newer than this build (%d)", have, len(migrations))
	}
	for i := have; i < len(migrations); i++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", i+1, err)
		}
		_, err = tx.ExecContext(ctx, migrations[i])
		if err == nil {
			// PRAGMA takes no placeholder; the value is a loop counter.
			_, err = tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", i+1))
		}
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", i+1, err)
		}
	}
	return nil
}

// SnapshotInfo is what Verify counts in a snapshot.
type SnapshotInfo struct{ Todos int }

// Verify opens a snapshot read-only and checks it is a whole, sound database.
func Verify(ctx context.Context, path string) (SnapshotInfo, error) {
	if _, err := os.Stat(path); err != nil {
		return SnapshotInfo{}, fmt.Errorf("open snapshot: %w", err)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=query_only(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return SnapshotInfo{}, fmt.Errorf("open snapshot: %w", err)
	}
	defer func() { _ = db.Close() }()
	var check string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check); err != nil {
		return SnapshotInfo{}, fmt.Errorf("integrity check: %w", err)
	}
	if check != "ok" {
		return SnapshotInfo{}, fmt.Errorf("integrity check: %s", check)
	}
	var info SnapshotInfo
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM todos").Scan(&info.Todos); err != nil {
		return SnapshotInfo{}, fmt.Errorf("count to-dos: %w", err)
	}
	return info, nil
}

// Snapshot writes a consistent copy to path, replacing any earlier one.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("make backup directory: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear old snapshot: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		return fmt.Errorf("protect snapshot: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	return nil
}
