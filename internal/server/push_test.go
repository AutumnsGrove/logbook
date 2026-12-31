package server_test

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
	"github.com/AutumnsGrove/shared-shell/webpush"
)

type fakePush struct {
	mu     sync.Mutex
	public string
	sent   []webpush.Message
	to     []webpush.Subscription
	fail   map[string]error
}

func (f *fakePush) PublicKey() string { return f.public }

func (f *fakePush) Send(_ context.Context, sub webpush.Subscription, msg webpush.Message) error {
	f.mu.Lock()
	f.to = append(f.to, sub)
	f.sent = append(f.sent, msg)
	f.mu.Unlock()
	return f.fail[sub.Endpoint]
}

func pushServer(t *testing.T, push server.Pusher) (http.Handler, *store.Store) {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return server.New(server.Config{Web: fstest.MapFS{}, PushStore: db, Push: push}), db
}

// aSubscription is a shape the server accepts: a real P-256 point and a 16 byte secret.
func aSubscription(t *testing.T, endpoint string) webpush.Subscription {
	t.Helper()
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	var sub webpush.Subscription
	sub.Endpoint = endpoint
	sub.Keys.P256dh = base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes())
	sub.Keys.Auth = base64.RawURLEncoding.EncodeToString(secret)
	return sub
}

func body(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPushInfo(t *testing.T) {
	const js = "application/json"
	h, _ := pushServer(t, &fakePush{public: "test-public"})
	w := call(t, h, http.MethodGet, "/api/push", "", "")
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("got %d headers %v", w.Code, w.Header())
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got["enabled"] != true || got["public_key"] != "test-public" {
		t.Fatalf("got %v %v", got, err)
	}

	// An install without a key says so rather than pretending.
	h, _ = pushServer(t, nil)
	w = call(t, h, http.MethodGet, "/api/push", "", "")
	got = nil
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got["enabled"] != false || got["public_key"] != nil {
		t.Fatalf("got %d %v %v", w.Code, got, err)
	}
	for _, path := range []string{"/api/push/subscribe", "/api/push/test"} {
		if got := call(t, h, http.MethodPost, path, "{}", js).Code; got != http.StatusServiceUnavailable {
			t.Errorf("%s without a key: got %d, want 503", path, got)
		}
	}
}

func TestPushSubscribeAndUnsubscribe(t *testing.T) {
	const js = "application/json"
	h, db := pushServer(t, &fakePush{public: "test-public"})
	first := aSubscription(t, "https://push.example/one")

	w := call(t, h, http.MethodPost, "/api/push/subscribe", body(t, first), js)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"subscribed":true`) {
		t.Fatalf("subscribe: %d %q", w.Code, w.Body)
	}
	subs, err := db.Subscriptions(t.Context())
	if err != nil || len(subs) != 1 || subs[0].Endpoint != first.Endpoint || subs[0].P256dh != first.Keys.P256dh {
		t.Fatalf("stored %+v %v", subs, err)
	}

	// The same phone subscribing again replaces its keys instead of adding a row.
	again := first
	again.Keys.Auth = base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	if got := call(t, h, http.MethodPost, "/api/push/subscribe", body(t, again), js); got.Code != http.StatusCreated {
		t.Fatalf("resubscribe: %d %q", got.Code, got.Body)
	}
	if subs, err := db.Subscriptions(t.Context()); err != nil || len(subs) != 1 || subs[0].Auth != again.Keys.Auth {
		t.Fatalf("stored %+v %v", subs, err)
	}

	w = call(t, h, http.MethodPost, "/api/push/unsubscribe", `{"endpoint":"`+first.Endpoint+`"}`, js)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"subscribed":false`) {
		t.Fatalf("unsubscribe: %d %q", w.Code, w.Body)
	}
	if subs, err := db.Subscriptions(t.Context()); err != nil || len(subs) != 0 {
		t.Fatalf("stored %+v %v", subs, err)
	}
	// Forgetting one that is already gone is fine.
	if got := call(t, h, http.MethodPost, "/api/push/unsubscribe", `{"endpoint":"`+first.Endpoint+`"}`, js).Code; got != http.StatusOK {
		t.Fatalf("forget twice: %d", got)
	}
}

func TestPushSubscribeRefuses(t *testing.T) {
	const js = "application/json"
	h, db := pushServer(t, &fakePush{public: "test-public"})
	bad := aSubscription(t, "http://push.example/not-https")
	badKey := aSubscription(t, "https://push.example/two")
	badKey.Keys.P256dh = "AAAA"
	for _, tc := range []struct {
		name, path, body, contentType string
		want                          int
	}{
		{"http endpoint", "/api/push/subscribe", body(t, bad), js, http.StatusBadRequest},
		{"key not a point", "/api/push/subscribe", body(t, badKey), js, http.StatusBadRequest},
		{"empty subscription", "/api/push/subscribe", `{}`, js, http.StatusBadRequest},
		{"unknown field", "/api/push/subscribe", `{"endpoint":"https://push.example/x","extra":1}`, js, http.StatusBadRequest},
		{"not json type", "/api/push/subscribe", `{}`, "text/plain", http.StatusUnsupportedMediaType},
		{"no endpoint", "/api/push/unsubscribe", `{}`, js, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := call(t, h, http.MethodPost, tc.path, tc.body, tc.contentType)
			if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("got %d with Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
			}
		})
	}
	if subs, err := db.Subscriptions(t.Context()); err != nil || len(subs) != 0 {
		t.Fatalf("refusals wrote %+v %v", subs, err)
	}
}

func TestPushTest(t *testing.T) {
	const js = "application/json"
	pusher := &fakePush{public: "test-public", fail: map[string]error{}}
	h, db := pushServer(t, pusher)

	// With no phone subscribed the button still succeeds and says nobody got it.
	w := call(t, h, http.MethodPost, "/api/push/test", "", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"sent":0}` {
		t.Fatalf("empty: %d %q", w.Code, w.Body)
	}

	one, two := aSubscription(t, "https://push.example/one"), aSubscription(t, "https://push.example/two")
	for _, sub := range []webpush.Subscription{one, two} {
		if got := call(t, h, http.MethodPost, "/api/push/subscribe", body(t, sub), js); got.Code != http.StatusCreated {
			t.Fatalf("subscribe: %d %q", got.Code, got.Body)
		}
	}
	w = call(t, h, http.MethodPost, "/api/push/test", "", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"sent":2}` || len(pusher.sent) != 2 {
		t.Fatalf("two: %d %q sent %d", w.Code, w.Body, len(pusher.sent))
	}
	msg := pusher.sent[0]
	if msg.Title != "Logbook" || msg.Body == "" || msg.URL != "/" {
		t.Fatalf("message %+v", msg)
	}

	// A subscription the push service says is gone is forgotten, not retried.
	pusher.sent, pusher.to = nil, nil
	pusher.fail[one.Endpoint] = webpush.ErrGone
	w = call(t, h, http.MethodPost, "/api/push/test", "", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"sent":1}` {
		t.Fatalf("gone: %d %q", w.Code, w.Body)
	}
	subs, err := db.Subscriptions(t.Context())
	if err != nil || len(subs) != 1 || subs[0].Endpoint != two.Endpoint {
		t.Fatalf("stored %+v %v", subs, err)
	}

	// One gone phone beside a failing one is still a failure the person should hear about.
	if got := call(t, h, http.MethodPost, "/api/push/subscribe", body(t, one), js); got.Code != http.StatusCreated {
		t.Fatalf("resubscribe: %d %q", got.Code, got.Body)
	}
	pusher.fail[two.Endpoint] = errors.New("boom")
	w = call(t, h, http.MethodPost, "/api/push/test", "", "")
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "push service") {
		t.Fatalf("gone and failing: %d %q", w.Code, w.Body)
	}
	if subs, err := db.Subscriptions(t.Context()); err != nil || len(subs) != 1 || subs[0].Endpoint != two.Endpoint {
		t.Fatalf("gone row kept: %+v %v", subs, err)
	}

	// With every send failing the person is told too.
	w = call(t, h, http.MethodPost, "/api/push/test", "", "")
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "push service") {
		t.Fatalf("all failed: %d %q", w.Code, w.Body)
	}
}
