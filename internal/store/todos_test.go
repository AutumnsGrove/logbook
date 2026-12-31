package store_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func open(t *testing.T, path string) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestTodos(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s := open(t, path)
	if got, err := s.Todos(t.Context()); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("want an empty list, not null: %v %v", got, err)
	}
	first, err := s.AddTodo(t.Context(), "  Water the plants  ")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.AddTodo(t.Context(), "Post the parcel")
	if err != nil {
		t.Fatal(err)
	}
	if first.Title != "Water the plants" || first.CreatedAt.IsZero() || first.DoneAt != nil {
		t.Fatalf("got %+v", first)
	}
	if _, parseErr := uuid.Parse(first.ID); parseErr != nil || first.ID == second.ID {
		t.Fatalf("ids %q %q: %v", first.ID, second.ID, parseErr)
	}

	done, err := s.SetDone(t.Context(), second.ID, true)
	if err != nil || done.DoneAt == nil {
		t.Fatalf("got %+v %v", done, err)
	}
	// Ticking twice keeps the first time.
	again, err := s.SetDone(t.Context(), second.ID, true)
	if err != nil || !again.DoneAt.Equal(*done.DoneAt) {
		t.Fatalf("got %+v %v", again, err)
	}
	// Open ones come first.
	got, err := s.Todos(t.Context())
	if err != nil || len(got) != 2 || got[0].ID != first.ID || got[1].ID != second.ID {
		t.Fatalf("got %+v %v", got, err)
	}
	if undone, err := s.SetDone(t.Context(), second.ID, false); err != nil || undone.DoneAt != nil {
		t.Fatalf("got %+v %v", undone, err)
	}
	// Both survive a restart.
	_ = s.Close()
	if got, err := open(t, path).Todos(t.Context()); err != nil || len(got) != 2 {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestTodosRefuse(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	for name, title := range map[string]string{
		"empty": "", "blank": "  \t ", "long": strings.Repeat("é", 501), "control": "a\x00b", "newline": "a\nb", "not utf8": "a\xff",
	} {
		if _, err := s.AddTodo(t.Context(), title); !errors.Is(err, store.ErrBadTitle) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if _, err := s.AddTodo(t.Context(), strings.Repeat("é", 500)); err != nil {
		t.Errorf("500 characters: %v", err)
	}
	if _, err := s.SetDone(t.Context(), "nope", true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func FuzzCleanTitle(f *testing.F) {
	for _, seed := range []string{"", "a", " a ", "a\x00", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		out, err := store.CleanTitle(in)
		if err == nil {
			if again, err := store.CleanTitle(out); err != nil || again != out || out == "" {
				t.Fatalf("%q -> %q -> %q %v", in, out, again, err)
			}
		}
	})
}
