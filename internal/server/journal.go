package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
)

// Journal is what the mood, check-in and settings routes need from the database.
type Journal interface {
	Moods(ctx context.Context, from, to string) ([]store.Mood, error)
	AddMood(ctx context.Context, day string, value float64) (store.Mood, error)
	Checkin(ctx context.Context, month string) (store.Checkin, error)
	SaveCheckin(ctx context.Context, month, note string) (store.Checkin, error)
	Settings(ctx context.Context) (store.Settings, error)
	SaveSettings(ctx context.Context, v store.Settings) (store.Settings, error)
}

func journalRoutes(mux *http.ServeMux, journal Journal) {
	mux.HandleFunc("GET /api/moods", func(w http.ResponseWriter, r *http.Request) {
		list, err := journal.Moods(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/moods", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Day   string   `json:"day"`
			Value *float64 `json:"value"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Value == nil {
			http.Error(w, "Pick a mood first.", http.StatusBadRequest)
			return
		}
		mood, err := journal.AddMood(r.Context(), in.Day, *in.Value)
		reply(w, http.StatusCreated, mood, err)
	})
	mux.HandleFunc("GET /api/checkins/{month}", func(w http.ResponseWriter, r *http.Request) {
		c, err := journal.Checkin(r.Context(), r.PathValue("month"))
		reply(w, http.StatusOK, c, err)
	})
	mux.HandleFunc("PUT /api/checkins/{month}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Note string `json:"note"`
		}
		if !read(w, r, &in) {
			return
		}
		c, err := journal.SaveCheckin(r.Context(), r.PathValue("month"), in.Note)
		reply(w, http.StatusOK, c, err)
	})
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		v, err := journal.Settings(r.Context())
		reply(w, http.StatusOK, v, err)
	})
	mux.HandleFunc("PUT /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var in store.Settings
		if !read(w, r, &in) {
			return
		}
		v, err := journal.SaveSettings(r.Context(), in)
		reply(w, http.StatusOK, v, err)
	})
}

// backupState says when the last backup worked, or nothing when there has been none.
func backupState(last func() (time.Time, bool, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		var out struct {
			Last *time.Time `json:"last,omitempty"`
		}
		if last != nil {
			at, ok, err := last()
			if err != nil {
				slog.Warn("read backup heartbeat", "err", err)
			} else if ok {
				out.Last = &at
			}
		}
		reply(w, http.StatusOK, out, nil)
	}
}
