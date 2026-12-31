package server

import (
	"context"
	"net/http"

	"github.com/AutumnsGrove/logbook/internal/store"
)

// Goals is what the goal routes need from the database.
type Goals interface {
	Goals(ctx context.Context) ([]store.Goal, error)
	AddGoal(ctx context.Context, in store.NewGoal) (store.Goal, error)
	EditGoal(ctx context.Context, id string, f store.GoalFields) (store.Goal, error)
	DeleteGoal(ctx context.Context, id string) error
	AddEntry(ctx context.Context, goal, title, day string) (store.Goal, error)
	DeleteEntry(ctx context.Context, goal, entry string) (store.Goal, error)
	AddStep(ctx context.Context, goal, title string) (store.Goal, error)
	SetStep(ctx context.Context, goal, step string, done bool) (store.Goal, error)
	DeleteStep(ctx context.Context, goal, step string) (store.Goal, error)
}

func goalRoutes(mux *http.ServeMux, goals Goals) {
	mux.HandleFunc("GET /api/goals", func(w http.ResponseWriter, r *http.Request) {
		list, err := goals.Goals(r.Context())
		reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/goals", func(w http.ResponseWriter, r *http.Request) {
		var in store.NewGoal
		if !read(w, r, &in) {
			return
		}
		goal, err := goals.AddGoal(r.Context(), in)
		reply(w, http.StatusCreated, goal, err)
	})
	mux.HandleFunc("PATCH /api/goals/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in store.GoalFields
		if !read(w, r, &in) {
			return
		}
		goal, err := goals.EditGoal(r.Context(), r.PathValue("id"), in)
		reply(w, http.StatusOK, goal, err)
	})
	mux.HandleFunc("DELETE /api/goals/{id}", func(w http.ResponseWriter, r *http.Request) {
		gone(w, goals.DeleteGoal(r.Context(), r.PathValue("id")))
	})
	mux.HandleFunc("POST /api/goals/{id}/entries", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
			Day   string `json:"day"`
		}
		if !read(w, r, &in) {
			return
		}
		goal, err := goals.AddEntry(r.Context(), r.PathValue("id"), in.Title, in.Day)
		reply(w, http.StatusCreated, goal, err)
	})
	mux.HandleFunc("DELETE /api/goals/{id}/entries/{entry}", func(w http.ResponseWriter, r *http.Request) {
		goal, err := goals.DeleteEntry(r.Context(), r.PathValue("id"), r.PathValue("entry"))
		reply(w, http.StatusOK, goal, err)
	})
	mux.HandleFunc("POST /api/goals/{id}/steps", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
		}
		if !read(w, r, &in) {
			return
		}
		goal, err := goals.AddStep(r.Context(), r.PathValue("id"), in.Title)
		reply(w, http.StatusCreated, goal, err)
	})
	mux.HandleFunc("POST /api/goals/{id}/steps/{step}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Done *bool `json:"done"`
		}
		if !read(w, r, &in) {
			return
		}
		if in.Done == nil {
			http.Error(w, "Say whether it is done.", http.StatusBadRequest)
			return
		}
		goal, err := goals.SetStep(r.Context(), r.PathValue("id"), r.PathValue("step"), *in.Done)
		reply(w, http.StatusOK, goal, err)
	})
	mux.HandleFunc("DELETE /api/goals/{id}/steps/{step}", func(w http.ResponseWriter, r *http.Request) {
		goal, err := goals.DeleteStep(r.Context(), r.PathValue("id"), r.PathValue("step"))
		reply(w, http.StatusOK, goal, err)
	})
}
