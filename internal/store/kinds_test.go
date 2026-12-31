package store_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func day(offset int) string { return time.Now().UTC().AddDate(0, 0, offset).Format("2006-01-02") }

func TestHabits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s := open(t, path)
	if got, err := s.Habits(t.Context()); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("want an empty list: %v %v", got, err)
	}
	h, err := s.AddHabit(t.Context(), "  Drink water  ", 7)
	if err != nil {
		t.Fatal(err)
	}
	if h.Title != "Drink water" || h.PerWeek != 7 || h.Days == nil || len(h.Days) != 0 || h.CreatedAt.IsZero() {
		t.Fatalf("got %+v", h)
	}
	// Two days ticked, newest last; ticking the same day twice counts once.
	for _, d := range []string{day(-2), day(-1), day(-1)} {
		if h, err = s.SetHabitDay(t.Context(), h.ID, d, true); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{day(-2), day(-1)}
	if len(h.Days) != 2 || h.Days[0] != want[0] || h.Days[1] != want[1] {
		t.Fatalf("days %+v, want %v", h.Days, want)
	}
	if h, err = s.SetHabitDay(t.Context(), h.ID, day(-1), false); err != nil || len(h.Days) != 1 || h.Days[0] != day(-2) {
		t.Fatalf("untick: %+v %v", h, err)
	}
	// Listing carries the days, and they survive a restart.
	got, err := s.Habits(t.Context())
	if err != nil || len(got) != 1 || len(got[0].Days) != 1 {
		t.Fatalf("list %+v %v", got, err)
	}
	_ = s.Close()
	if got, err := open(t, path).Habits(t.Context()); err != nil || len(got) != 1 || got[0].Days[0] != day(-2) {
		t.Fatalf("restart %+v %v", got, err)
	}
}

func TestHabitsRefuse(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	for name, perWeek := range map[string]int{"zero": 0, "eight": 8, "negative": -1} {
		if _, err := s.AddHabit(t.Context(), "Stretch", perWeek); !errors.Is(err, store.ErrBadPerWeek) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	for name, title := range map[string]string{"empty": "", "newline": "a\nb", "long": strings.Repeat("é", 501)} {
		if _, err := s.AddHabit(t.Context(), title, 3); !errors.Is(err, store.ErrBadTitle) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	h, err := s.AddHabit(t.Context(), "Stretch", 5)
	if err != nil {
		t.Fatal(err)
	}
	for name, d := range map[string]string{"nonsense": "today", "shape": "2026-1-2", "bad day": "2026-02-30", "future": day(2)} {
		if _, err := s.SetHabitDay(t.Context(), h.ID, d, true); !errors.Is(err, store.ErrBadDay) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if _, err := s.SetHabitDay(t.Context(), "nope", day(0), true); !errors.Is(err, store.ErrNoHabit) {
		t.Errorf("unknown habit: got %v", err)
	}
	// Today and one day either side are all fine.
	for _, off := range []int{-1, 0, 1} {
		if _, err := s.SetHabitDay(t.Context(), h.ID, day(off), true); err != nil {
			t.Errorf("offset %d: %v", off, err)
		}
	}
}

func TestLastDones(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s := open(t, path)
	if got, err := s.LastDones(t.Context()); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("want an empty list: %v %v", got, err)
	}
	one, err := s.AddLastDone(t.Context(), " Water the plants ", 5)
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.AddLastDone(t.Context(), "Sort the photo box", 0)
	if err != nil {
		t.Fatal(err)
	}
	if one.Title != "Water the plants" || one.UsualDays != 5 || two.UsualDays != 0 || one.Days == nil {
		t.Fatalf("got %+v %+v", one, two)
	}
	for _, d := range []string{day(-6), day(-6)} {
		if one, err = s.SetLastDoneDay(t.Context(), one.ID, d, true); err != nil {
			t.Fatal(err)
		}
	}
	if len(one.Days) != 1 || one.Days[0] != day(-6) {
		t.Fatalf("days %+v", one.Days)
	}
	if one, err = s.SetLastDoneDay(t.Context(), one.ID, day(-6), false); err != nil || len(one.Days) != 0 {
		t.Fatalf("undo: %+v %v", one, err)
	}
	if one, err = s.SetLastDoneDay(t.Context(), one.ID, day(0), true); err != nil || len(one.Days) != 1 {
		t.Fatalf("today: %+v %v", one, err)
	}
	got, err := s.LastDones(t.Context())
	if err != nil || len(got) != 2 || len(got[0].Days) != 1 || len(got[1].Days) != 0 {
		t.Fatalf("list %+v %v", got, err)
	}
	_ = s.Close()
	if got, err := open(t, path).LastDones(t.Context()); err != nil || len(got) != 2 || got[0].Days[0] != day(0) {
		t.Fatalf("restart %+v %v", got, err)
	}
}

func TestLastDonesRefuse(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	for name, gap := range map[string]int{"negative": -1, "huge": 3651} {
		if _, err := s.AddLastDone(t.Context(), "Water the plants", gap); !errors.Is(err, store.ErrBadUsualGap) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	for name, gap := range map[string]int{"none": 0, "one": 1, "max": 3650} {
		if _, err := s.AddLastDone(t.Context(), fmt.Sprintf("Item %s", name), gap); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	it, err := s.AddLastDone(t.Context(), "Descale the kettle", 60)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetLastDoneDay(t.Context(), it.ID, "someday", true); !errors.Is(err, store.ErrBadDay) {
		t.Errorf("bad day: got %v", err)
	}
	if _, err := s.SetLastDoneDay(t.Context(), "nope", day(0), true); !errors.Is(err, store.ErrNoLastDone) {
		t.Errorf("unknown item: got %v", err)
	}
}
