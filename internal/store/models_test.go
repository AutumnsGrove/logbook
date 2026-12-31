package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func TestModelSpendAddsUpSinceAMoment(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "logbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	start := time.Now().Add(-time.Minute)
	for _, cost := range []float64{0.25, 0.5} {
		if err := db.RecordModelCall(ctx, store.ModelCall{Purpose: "read", Model: "a/b", CostUSD: cost}); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := db.ModelSpend(ctx, start); err != nil || got != 0.75 {
		t.Fatalf("got %v %v", got, err)
	}
	if got, err := db.ModelSpend(ctx, time.Now().Add(time.Hour)); err != nil || got != 0 {
		t.Fatalf("a later start counts nothing, got %v %v", got, err)
	}
}

func TestWeightExamplesAreOnlyThePersonsOwnChoices(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "logbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	yes, no := true, false
	for _, f := range []store.TodoFields{
		{Title: str("Chosen by hand"), Weight: num(3), WeightSuggested: &no},
		{Title: str("Guessed"), Weight: num(2), WeightSuggested: &yes},
		{Title: str("No weight")},
	} {
		if _, failed := db.CreateTodo(ctx, f); failed != nil {
			t.Fatal(failed)
		}
	}
	got, err := db.WeightExamples(ctx, 8)
	if err != nil || len(got) != 1 || got[0].Title != "Chosen by hand" || got[0].Weight != 3 {
		t.Fatalf("got %+v %v", got, err)
	}
}
