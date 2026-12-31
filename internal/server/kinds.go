package server

import (
	"context"
	"net/http"

	"github.com/AutumnsGrove/logbook/internal/store"
)

// Habits is what the habit routes need from the database.
type Habits interface {
	Habits(ctx context.Context) ([]store.Habit, error)
	AddHabit(ctx context.Context, title string, perWeek int) (store.Habit, error)
	SetHabitDay(ctx context.Context, id, day string, done bool) (store.Habit, error)
	EditHabit(ctx context.Context, id string, title *string, perWeek *int) (store.Habit, error)
	DeleteHabit(ctx context.Context, id string) error
}

// LastDones is what the last-done routes need from the database.
type LastDones interface {
	LastDones(ctx context.Context) ([]store.LastDone, error)
	AddLastDone(ctx context.Context, title string, usualDays int) (store.LastDone, error)
	SetLastDoneDay(ctx context.Context, id, day string, done bool) (store.LastDone, error)
	EditLastDone(ctx context.Context, id string, title *string, usualDays *int) (store.LastDone, error)
	DeleteLastDone(ctx context.Context, id string) error
}

func habitRoutes(mux *http.ServeMux, habits Habits) {
	mux.HandleFunc("PATCH /api/habits/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title   *string `json:"title"`
			PerWeek *int    `json:"per_week"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Title == nil && in.PerWeek == nil {
			http.Error(w, "Nothing to change.", http.StatusBadRequest)
			return
		}
		habit, err := habits.EditHabit(r.Context(), r.PathValue("id"), in.Title, in.PerWeek)
		reply(w, http.StatusOK, habit, err)
	})
	mux.HandleFunc("DELETE /api/habits/{id}", func(w http.ResponseWriter, r *http.Request) {
		gone(w, habits.DeleteHabit(r.Context(), r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/habits", func(w http.ResponseWriter, r *http.Request) {
		list, err := habits.Habits(r.Context())
		reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/habits", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title   string `json:"title"`
			PerWeek *int   `json:"per_week"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.PerWeek == nil {
			http.Error(w, "Say how many times a week, 1 to 7.", http.StatusBadRequest)
			return
		}
		habit, err := habits.AddHabit(r.Context(), in.Title, *in.PerWeek)
		reply(w, http.StatusCreated, habit, err)
	})
	mux.HandleFunc("POST /api/habits/{id}/check", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Day  string `json:"day"`
			Done *bool  `json:"done"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Done == nil {
			http.Error(w, "Say whether it is done.", http.StatusBadRequest)
			return
		}
		habit, err := habits.SetHabitDay(r.Context(), r.PathValue("id"), in.Day, *in.Done)
		reply(w, http.StatusOK, habit, err)
	})
}

func lastDoneRoutes(mux *http.ServeMux, items LastDones) {
	mux.HandleFunc("PATCH /api/last-done/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title     *string `json:"title"`
			UsualDays *int    `json:"usual_days"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Title == nil && in.UsualDays == nil {
			http.Error(w, "Nothing to change.", http.StatusBadRequest)
			return
		}
		item, err := items.EditLastDone(r.Context(), r.PathValue("id"), in.Title, in.UsualDays)
		reply(w, http.StatusOK, item, err)
	})
	mux.HandleFunc("DELETE /api/last-done/{id}", func(w http.ResponseWriter, r *http.Request) {
		gone(w, items.DeleteLastDone(r.Context(), r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/last-done", func(w http.ResponseWriter, r *http.Request) {
		list, err := items.LastDones(r.Context())
		reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/last-done", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title     string `json:"title"`
			UsualDays *int   `json:"usual_days"`
		}
		if !read(w, r, &in) {
			return
		}
		usual := 0
		if in.UsualDays != nil {
			usual = *in.UsualDays
		}
		item, err := items.AddLastDone(r.Context(), in.Title, usual)
		reply(w, http.StatusCreated, item, err)
	})
	mux.HandleFunc("POST /api/last-done/{id}/did", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Day  string `json:"day"`
			Done *bool  `json:"done"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Done == nil {
			http.Error(w, "Say whether it is done.", http.StatusBadRequest)
			return
		}
		item, err := items.SetLastDoneDay(r.Context(), r.PathValue("id"), in.Day, *in.Done)
		reply(w, http.StatusOK, item, err)
	})
}
