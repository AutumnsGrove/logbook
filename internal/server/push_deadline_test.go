package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
	"github.com/AutumnsGrove/shared-shell/webpush"
)

// slowPusher stands in for a push service that never answers.
type slowPusher struct{}

func (slowPusher) PublicKey() string { return "test-public" }

func (slowPusher) Send(ctx context.Context, _ webpush.Subscription, _ webpush.Message) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestPushTestGivesUpBeforeTheWriteTimeout(t *testing.T) {
	old := pushSendTimeout
	pushSendTimeout = 30 * time.Millisecond
	t.Cleanup(func() { pushSendTimeout = old })

	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, endpoint := range []string{"https://push.example/a", "https://push.example/b"} {
		if err := db.AddSubscription(t.Context(), store.Subscription{Endpoint: endpoint, P256dh: "k", Auth: "a"}); err != nil {
			t.Fatal(err)
		}
	}
	h := New(Config{Web: fstest.MapFS{}, PushStore: db, Push: slowPusher{}})
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/push/test", nil)
	r.Host = "127.0.0.1:8906"
	r.Header.Set("Origin", "http://127.0.0.1:8906")
	w := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(w, r)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("took %v; a stalled push service must not hold the reply", elapsed)
	}
	if w.Code != http.StatusBadGateway {
		t.Fatalf("got %d %q, want 502", w.Code, w.Body)
	}
}
