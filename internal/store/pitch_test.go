package store_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func ptr[T any](v T) *T { return &v }

func today() string { return time.Now().UTC().Format("2006-01-02") }

func TestTodoDetailsEditAndDelete(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	td, err := s.CreateTodo(t.Context(), store.TodoFields{
		Title: ptr("Renew the car registration"), DueOn: ptr("2031-01-15"), Weight: ptr(3),
		WeightSuggested: ptr(true), FirstStep: ptr(" Find the insurance details "), Notes: ptr("Bring it\nalong"),
	})
	if err != nil || td.DueOn != "2031-01-15" || td.Weight != 3 || !td.WeightSuggested ||
		td.FirstStep != "Find the insurance details" || td.Notes != "Bring it\nalong" || td.Pinned {
		t.Fatalf("got %+v %v", td, err)
	}
	got, err := s.EditTodo(t.Context(), td.ID, store.TodoFields{Pinned: ptr(true), DueOn: ptr(""), Weight: ptr(1), WeightSuggested: ptr(false)})
	if err != nil || !got.Pinned || got.DueOn != "" || got.Weight != 1 || got.Title != td.Title || got.Notes != td.Notes {
		t.Fatalf("got %+v %v", got, err)
	}
	for name, bad := range map[string]store.TodoFields{
		"day":    {DueOn: ptr("2031-02-30")},
		"weight": {Weight: ptr(4)},
		"title":  {Title: ptr(" ")},
		"step":   {FirstStep: ptr("a\nb")},
	} {
		var invalid store.Invalid
		_, err := s.EditTodo(t.Context(), td.ID, bad)
		if !errors.As(err, &invalid) && !errors.Is(err, store.ErrBadTitle) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if err := s.DeleteTodo(t.Context(), td.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTodo(t.Context(), td.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
	if list, err := s.Todos(t.Context()); err != nil || len(list) != 0 {
		t.Fatalf("got %v %v", list, err)
	}
}

func TestDoneBetween(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	td, err := s.AddTodo(t.Context(), "Post the parcel")
	if err != nil {
		t.Fatal(err)
	}
	if _, doneErr := s.SetDone(t.Context(), td.ID, true); doneErr != nil {
		t.Fatal(doneErr)
	}
	now := time.Now()
	got, err := s.DoneBetween(t.Context(), now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v %v", got, err)
	}
	got, err = s.DoneBetween(t.Context(), now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestEditAndDeleteHabitsAndLastDone(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	h, err := s.AddHabit(t.Context(), "Stretch", 5)
	if err != nil {
		t.Fatal(err)
	}
	h, err = s.EditHabit(t.Context(), h.ID, ptr("Stretch well"), ptr(3))
	if err != nil || h.Title != "Stretch well" || h.PerWeek != 3 {
		t.Fatalf("got %+v %v", h, err)
	}
	if delErr := s.DeleteHabit(t.Context(), h.ID); delErr != nil {
		t.Fatal(delErr)
	}
	if delErr := s.DeleteHabit(t.Context(), h.ID); !errors.Is(delErr, store.ErrNoHabit) {
		t.Fatalf("got %v", delErr)
	}
	l, err := s.AddLastDone(t.Context(), "Descale the kettle", 60)
	if err != nil {
		t.Fatal(err)
	}
	l, err = s.EditLastDone(t.Context(), l.ID, ptr("Descale"), ptr(30))
	if err != nil || l.UsualDays != 30 || l.Title != "Descale" {
		t.Fatalf("got %+v %v", l, err)
	}
	if err := s.DeleteLastDone(t.Context(), l.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := s.LastDones(t.Context()); err != nil || len(list) != 0 {
		t.Fatalf("got %v %v", list, err)
	}
}

func TestMoods(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	if _, err := s.AddMood(t.Context(), today(), 3.5); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []float64{0.5, 5.5, 3.2} {
		var invalid store.Invalid
		if _, err := s.AddMood(t.Context(), today(), bad); !errors.As(err, &invalid) {
			t.Errorf("%v: %v", bad, err)
		}
	}
	got, err := s.Moods(t.Context(), today(), today())
	if err != nil || len(got) != 1 || got[0].Value != 3.5 {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestGoals(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	g, err := s.AddGoal(t.Context(), store.NewGoal{
		Kind: "yearly", Title: "Bake more bread", Year: 2031,
		Loop: []string{"Try a new loaf", "Bake it again"}, Steps: []string{"Buy flour"},
	})
	if err != nil || len(g.Loop) != 2 || len(g.Steps) != 1 || g.Entries == nil {
		t.Fatalf("got %+v %v", g, err)
	}
	g, err = s.AddEntry(t.Context(), g.ID, "Baked the first loaf", today())
	if err != nil || len(g.Entries) != 1 {
		t.Fatalf("got %+v %v", g, err)
	}
	g, err = s.SetStep(t.Context(), g.ID, g.Steps[0].ID, true)
	if err != nil || g.Steps[0].DoneAt == nil {
		t.Fatalf("got %+v %v", g, err)
	}
	g, err = s.AddStep(t.Context(), g.ID, "Find a tin")
	if err != nil || len(g.Steps) != 2 {
		t.Fatalf("got %+v %v", g, err)
	}
	g, err = s.DeleteStep(t.Context(), g.ID, g.Steps[1].ID)
	if err != nil || len(g.Steps) != 1 {
		t.Fatalf("got %+v %v", g, err)
	}
	g, err = s.DeleteEntry(t.Context(), g.ID, g.Entries[0].ID)
	if err != nil || len(g.Entries) != 0 {
		t.Fatalf("got %+v %v", g, err)
	}
	g, err = s.EditGoal(t.Context(), g.ID, store.GoalFields{Title: ptr("Bread"), Loop: ptr([]string{}), Note: ptr("why")})
	if err != nil || g.Title != "Bread" || len(g.Loop) != 0 || g.Note != "why" {
		t.Fatalf("got %+v %v", g, err)
	}
	for _, bad := range []store.NewGoal{{Kind: "other", Title: "a"}, {Kind: "yearly", Title: "a", Year: 12}} {
		var invalid store.Invalid
		if _, err := s.AddGoal(t.Context(), bad); !errors.As(err, &invalid) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if err := s.DeleteGoal(t.Context(), g.ID); err != nil {
		t.Fatal(err)
	}
	var missing store.Missing
	if _, err := s.AddEntry(t.Context(), g.ID, "x", today()); !errors.As(err, &missing) {
		t.Fatalf("got %v", err)
	}
	if list, err := s.Goals(t.Context()); err != nil || len(list) != 0 {
		t.Fatalf("got %v %v", list, err)
	}
}

func TestSettingsAndCheckins(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	got, err := s.Settings(t.Context())
	if err != nil || got.Appearance != "auto" || got.Accent != "ink" || !got.MoodOnOpen || got.Reminders ||
		len(got.Widgets) == 0 {
		t.Fatalf("defaults: %+v %v", got, err)
	}
	got.Appearance, got.Accent, got.Widgets = "dark", "teal", []string{"today", "pinned"}
	if _, saveErr := s.SaveSettings(t.Context(), got); saveErr != nil {
		t.Fatal(saveErr)
	}
	again, err := s.Settings(t.Context())
	if err != nil || again.Appearance != "dark" || len(again.Widgets) != 2 {
		t.Fatalf("got %+v %v", again, err)
	}
	for name, change := range map[string]func(*store.Settings){
		"appearance": func(v *store.Settings) { v.Appearance = "sepia" },
		"accent":     func(v *store.Settings) { v.Accent = "beige" },
		"quiet":      func(v *store.Settings) { v.QuietFrom = "25:00" },
		"zone":       func(v *store.Settings) { v.Timezone = "Nowhere/Town" },
		"widget":     func(v *store.Settings) { v.Widgets = []string{"today", "today"} },
	} {
		v := again
		change(&v)
		var invalid store.Invalid
		if _, saveErr := s.SaveSettings(t.Context(), v); !errors.As(saveErr, &invalid) {
			t.Errorf("%s: %v", name, saveErr)
		}
	}
	c, err := s.Checkin(t.Context(), "2031-01")
	if err != nil || c.Note != "" || c.SavedAt != nil {
		t.Fatalf("got %+v %v", c, err)
	}
	if _, saveErr := s.SaveCheckin(t.Context(), "2031-01", "A good month"); saveErr != nil {
		t.Fatal(saveErr)
	}
	c, err = s.Checkin(t.Context(), "2031-01")
	if err != nil || c.Note != "A good month" || c.SavedAt == nil {
		t.Fatalf("got %+v %v", c, err)
	}
	var invalid store.Invalid
	if _, err := s.Checkin(t.Context(), "2031-13"); !errors.As(err, &invalid) {
		t.Fatalf("got %v", err)
	}
}
