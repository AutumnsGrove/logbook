package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
	"github.com/AutumnsGrove/shared-shell/webpush"
)

// Pusher sends a notification to one subscription. It is absent when the install has no VAPID key.
type Pusher interface {
	PublicKey() string
	Send(ctx context.Context, sub webpush.Subscription, msg webpush.Message) error
}

// PushStore is what the notification routes need from the database.
type PushStore interface {
	AddSubscription(ctx context.Context, sub store.Subscription) error
	Subscriptions(ctx context.Context) ([]store.Subscription, error)
	DeleteSubscription(ctx context.Context, endpoint string) error
}

// pushSendTimeout keeps a stalled push service from outlasting the server's 30 s WriteTimeout,
// so the person still gets an answer instead of a dropped connection.
var pushSendTimeout = 15 * time.Second

// testMessage is what the test notification says.
var testMessage = webpush.Message{
	Title: "Logbook",
	Body:  "Notifications are working.",
	URL:   "/",
	Tag:   "logbook-test",
}

func pushRoutes(mux *http.ServeMux, push Pusher, db PushStore) {
	mux.HandleFunc("GET /api/push", func(w http.ResponseWriter, _ *http.Request) {
		info := map[string]any{"enabled": false}
		if push != nil {
			info = map[string]any{"enabled": true, "public_key": push.PublicKey()}
		}
		reply(w, http.StatusOK, info, nil)
	})

	mux.HandleFunc("POST /api/push/subscribe", func(w http.ResponseWriter, r *http.Request) {
		if push == nil {
			http.Error(w, "Notifications are not set up on this install.", http.StatusServiceUnavailable)
			return
		}
		var in webpush.Subscription
		if !read(w, r, &in) {
			return
		}
		if err := in.Validate(); err != nil {
			http.Error(w, "That is not a notification subscription.", http.StatusBadRequest)
			return
		}
		err := db.AddSubscription(r.Context(), store.Subscription{
			Endpoint: in.Endpoint,
			P256dh:   in.Keys.P256dh,
			Auth:     in.Keys.Auth,
		})
		if err != nil {
			slog.Error("save subscription", "err", err)
			http.Error(w, "something went wrong", http.StatusInternalServerError)
			return
		}
		reply(w, http.StatusCreated, map[string]bool{"subscribed": true}, nil)
	})

	mux.HandleFunc("POST /api/push/unsubscribe", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Endpoint string `json:"endpoint"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Endpoint == "" {
			http.Error(w, "Say which subscription to forget.", http.StatusBadRequest)
			return
		}
		if err := db.DeleteSubscription(r.Context(), in.Endpoint); err != nil {
			slog.Error("forget subscription", "err", err)
			http.Error(w, "something went wrong", http.StatusInternalServerError)
			return
		}
		reply(w, http.StatusOK, map[string]bool{"subscribed": false}, nil)
	})

	mux.HandleFunc("POST /api/push/test", func(w http.ResponseWriter, r *http.Request) {
		if push == nil {
			http.Error(w, "Notifications are not set up on this install.", http.StatusServiceUnavailable)
			return
		}
		subs, err := db.Subscriptions(r.Context())
		if err != nil {
			slog.Error("list subscriptions", "err", err)
			http.Error(w, "something went wrong", http.StatusInternalServerError)
			return
		}
		sent, failed := broadcast(r.Context(), push, db, subs, testMessage)
		// Every attempt failing is a problem the person should hear about. Subscriptions the push
		// service says are gone have been forgotten and do not count as failures.
		if sent == 0 && failed > 0 {
			http.Error(w, "Could not reach the push service.", http.StatusBadGateway)
			return
		}
		reply(w, http.StatusOK, map[string]int{"sent": sent}, nil)
	})
}

// broadcast sends to every phone at once, under one deadline, so one stalled service cannot hold up
// the others. A phone the push service says is gone is forgotten and does not count as a failure.
func broadcast(ctx context.Context, push Pusher, db PushStore, subs []store.Subscription, msg webpush.Message) (sent, failed int) {
	sending, cancel := context.WithTimeout(ctx, pushSendTimeout)
	defer cancel()
	type outcome struct {
		endpoint string
		err      error
	}
	results := make(chan outcome, len(subs))
	for _, saved := range subs {
		endpoint := saved.Endpoint
		sub := webpush.Subscription{Endpoint: endpoint}
		sub.Keys.P256dh, sub.Keys.Auth = saved.P256dh, saved.Auth
		go func() {
			results <- outcome{endpoint, push.Send(sending, sub, msg)}
		}()
	}
	for range subs {
		got := <-results
		switch {
		case got.err == nil:
			sent++
		case errors.Is(got.err, webpush.ErrGone):
			// The phone is gone for good: forget it rather than fail the next send too.
			if delErr := db.DeleteSubscription(ctx, got.endpoint); delErr != nil {
				slog.Error("forget gone subscription", "err", delErr)
			}
		default:
			failed++
			slog.Error("send notification", "err", got.err)
		}
	}
	return sent, failed
}
