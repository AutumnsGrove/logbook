package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func TestStepsFor(t *testing.T) {
	for _, tc := range []struct {
		name string
		cmd  string
		ok   bool
	}{{"happy", "check", true}, {"happy fast", "check-fast", true}, {"bad", "nonsense", false}, {"sad", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			steps, err := stepsFor(tc.cmd)
			if (err == nil) != tc.ok || (tc.ok && len(steps) == 0) {
				t.Fatalf("got %d steps, %v", len(steps), err)
			}
		})
	}
}

func TestSeedDevData(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "snapshot.db")
	write(t, from, "real")
	to := filepath.Join(dir, "data-dev", "logbook.db")
	write(t, to, "old")
	write(t, to+"-wal", "stale")

	t.Run("happy copies and drops the old journal", func(t *testing.T) {
		if err := seedDevData(from, to); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(to)
		if err != nil || string(got) != "real" {
			t.Fatalf("got %q, %v", got, err)
		}
		if _, err := os.Stat(to + "-wal"); !os.IsNotExist(err) {
			t.Fatalf("stale journal left behind: %v", err)
		}
		if src, err := os.ReadFile(from); err != nil || string(src) != "real" {
			t.Fatalf("source changed: %q, %v", src, err)
		}
	})
	t.Run("bad refuses a live database", func(t *testing.T) {
		write(t, from+"-wal", "x")
		if err := seedDevData(from, to); err == nil {
			t.Fatal("a database with a journal beside it is not a snapshot")
		}
	})
	t.Run("sad missing source keeps the target", func(t *testing.T) {
		if err := seedDevData(filepath.Join(dir, "none.db"), to); err == nil {
			t.Fatal("want an error")
		}
		if got, err := os.ReadFile(to); err != nil || string(got) != "real" {
			t.Fatalf("got %q, %v", got, err)
		}
	})
}

func TestSeedDev(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data-dev", "logbook.db")
	ctx := t.Context()

	t.Run("happy seeds once with open and done rows", func(t *testing.T) {
		if err := seedDev(ctx, path); err != nil {
			t.Fatal(err)
		}
		checkSeed(t, path)
		// A second run leaves what is there alone.
		if err := seedDev(ctx, path); err != nil {
			t.Fatal(err)
		}
		checkSeed(t, path)
	})
	t.Run("bad refuses when the folder cannot be made", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "in the way")
		write(t, file, "x")
		if err := seedDev(ctx, filepath.Join(file, "logbook.db")); err == nil {
			t.Fatal("want an error")
		}
	})
}

func checkSeed(t *testing.T, path string) {
	t.Helper()
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	todos, err := s.Todos(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done := 0
	for _, todo := range todos {
		if todo.DoneAt != nil {
			done++
		}
	}
	if len(todos) != len(sampleTodos) || done != 2 {
		t.Fatalf("got %d to-dos, %d done; want %d and 2", len(todos), done, len(sampleTodos))
	}
	habits, err := s.Habits(t.Context())
	if err != nil || len(habits) != len(sampleHabits) {
		t.Fatalf("habits %d %v", len(habits), err)
	}
	for i, habit := range habits {
		if len(habit.Days) != len(sampleHabits[i].daysAgo) {
			t.Fatalf("habit %q days %v, want %d", habit.Title, habit.Days, len(sampleHabits[i].daysAgo))
		}
	}
	lastDones, err := s.LastDones(t.Context())
	if err != nil || len(lastDones) != len(sampleLastDones) {
		t.Fatalf("last-done items %d %v", len(lastDones), err)
	}
	for _, item := range lastDones {
		if len(item.Days) != 1 {
			t.Fatalf("last-done item %q days %v, want 1", item.Title, item.Days)
		}
	}
}

func TestSeedDevShowsEveryScreen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	if err := seedDev(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	goals, err := s.Goals(t.Context())
	if err != nil || len(goals) != len(sampleGoals) || len(goals[0].Entries) == 0 {
		t.Fatalf("goals %v %v", goals, err)
	}
	moods, err := s.Moods(t.Context(), "0001-01-01", "9999-12-31")
	if err != nil || len(moods) != len(sampleMoods) {
		t.Fatalf("moods %v %v", moods, err)
	}
}

func TestCopyDist(t *testing.T) {
	dir := t.TempDir()
	build, dist := filepath.Join(dir, "build"), filepath.Join(dir, "dist")
	write(t, filepath.Join(build, "a", "b.js"), "js")
	write(t, filepath.Join(dist, "gone.js"), "old")
	if err := copyDist(build, dist); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(dist, "a", "b.js"), filepath.Join(dist, ".gitkeep")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dist, "gone.js")); !os.IsNotExist(err) {
		t.Fatalf("old file kept: %v", err)
	}
	if err := copyDist(filepath.Join(dir, "none"), dist); err == nil {
		t.Fatal("a missing build must fail")
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
