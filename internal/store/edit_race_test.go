package store_test

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func TestEditingOneFieldLeavesTheOthers(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	h, err := s.AddHabit(t.Context(), "Stretch", 7)
	if err != nil {
		t.Fatal(err)
	}
	l, err := s.AddLastDone(t.Context(), "Descale", 30)
	if err != nil {
		t.Fatal(err)
	}
	if h, err = s.EditHabit(t.Context(), h.ID, ptr("Stretch well"), nil); err != nil || h.PerWeek != 7 {
		t.Fatalf("got %+v %v", h, err)
	}
	if h, err = s.EditHabit(t.Context(), h.ID, nil, ptr(3)); err != nil || h.Title != "Stretch well" || h.PerWeek != 3 {
		t.Fatalf("got %+v %v", h, err)
	}
	if l, err = s.EditLastDone(t.Context(), l.ID, nil, ptr(14)); err != nil || l.Title != "Descale" || l.UsualDays != 14 {
		t.Fatalf("got %+v %v", l, err)
	}
	if l, err = s.EditLastDone(t.Context(), l.ID, ptr("Descale the kettle"), nil); err != nil || l.UsualDays != 14 {
		t.Fatalf("got %+v %v", l, err)
	}
}

func TestTwoEditsToAGoalAtOnceBothLand(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "a.db"))
	g, err := s.AddGoal(t.Context(), store.NewGoal{Kind: "yearly", Title: "Bread", Year: 2031})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		title, note := "Bread "+string(rune('a'+i%26)), "why "+string(rune('a'+i%26))
		var both sync.WaitGroup
		for _, f := range []store.GoalFields{{Title: &title}, {Note: &note}} {
			both.Go(func() {
				if _, failed := s.EditGoal(t.Context(), g.ID, f); failed != nil {
					t.Error(failed)
				}
			})
		}
		both.Wait()
		list, err := s.Goals(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if list[0].Title != title || list[0].Note != note {
			t.Fatalf("round %d lost an edit: %q %q", i, list[0].Title, list[0].Note)
		}
	}
}
