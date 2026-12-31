package store_test

import (
	"path/filepath"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/store"
)

func TestSubscriptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	s := open(t, path)
	if got, err := s.Subscriptions(t.Context()); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("want an empty list, not null: %v %v", got, err)
	}
	first := store.Subscription{Endpoint: "https://push.example/one", P256dh: "key-one", Auth: "auth-one"}
	second := store.Subscription{Endpoint: "https://push.example/two", P256dh: "key-two", Auth: "auth-two"}
	for _, sub := range []store.Subscription{first, second} {
		if err := s.AddSubscription(t.Context(), sub); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Subscriptions(t.Context())
	if err != nil || len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("got %+v %v", got, err)
	}

	// The same endpoint again keeps one row and updates its keys.
	refreshed := store.Subscription{Endpoint: first.Endpoint, P256dh: "key-new", Auth: "auth-new"}
	if addErr := s.AddSubscription(t.Context(), refreshed); addErr != nil {
		t.Fatal(addErr)
	}
	got, err = s.Subscriptions(t.Context())
	if err != nil || len(got) != 2 || got[0] != refreshed {
		t.Fatalf("got %+v %v", got, err)
	}

	// Deleting one is fine, deleting it again is fine too.
	for range 2 {
		if delErr := s.DeleteSubscription(t.Context(), second.Endpoint); delErr != nil {
			t.Fatal(delErr)
		}
	}
	// What is left survives a restart.
	_ = s.Close()
	got, err = open(t, path).Subscriptions(t.Context())
	if err != nil || len(got) != 1 || got[0] != refreshed {
		t.Fatalf("got %+v %v", got, err)
	}
}
