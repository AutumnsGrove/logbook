package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
)

// maxBody is well over the longest title, however it is escaped.
const maxBody = 8 << 10

// Todos is what the to-do routes need from the database.
type Todos interface {
	Todos(ctx context.Context) ([]store.Todo, error)
	CreateTodo(ctx context.Context, f store.TodoFields) (store.Todo, error)
	EditTodo(ctx context.Context, id string, f store.TodoFields) (store.Todo, error)
	DeleteTodo(ctx context.Context, id string) error
	DoneBetween(ctx context.Context, since, until time.Time) ([]store.Todo, error)
	SetDone(ctx context.Context, id string, done bool) (store.Todo, error)
}

func todoRoutes(mux *http.ServeMux, todos Todos) {
	mux.HandleFunc("GET /api/todos", func(w http.ResponseWriter, r *http.Request) {
		list, err := todos.Todos(r.Context())
		reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/todos", func(w http.ResponseWriter, r *http.Request) {
		var in store.TodoFields
		if !read(w, r, &in) {
			return
		}
		todo, err := todos.CreateTodo(r.Context(), in)
		reply(w, http.StatusCreated, todo, err)
	})
	mux.HandleFunc("GET /api/todos/done", func(w http.ResponseWriter, r *http.Request) {
		since, errSince := time.Parse(time.RFC3339, r.URL.Query().Get("since"))
		until, errUntil := time.Parse(time.RFC3339, r.URL.Query().Get("until"))
		if errSince != nil || errUntil != nil {
			http.Error(w, "Say from when until when.", http.StatusBadRequest)
			return
		}
		list, err := todos.DoneBetween(r.Context(), since, until)
		reply(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("PATCH /api/todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in store.TodoFields
		if !read(w, r, &in) {
			return
		}
		todo, err := todos.EditTodo(r.Context(), r.PathValue("id"), in)
		reply(w, http.StatusOK, todo, err)
	})
	mux.HandleFunc("DELETE /api/todos/{id}", func(w http.ResponseWriter, r *http.Request) {
		gone(w, todos.DeleteTodo(r.Context(), r.PathValue("id")))
	})
	mux.HandleFunc("POST /api/todos/{id}/done", func(w http.ResponseWriter, r *http.Request) {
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
		todo, err := todos.SetDone(r.Context(), r.PathValue("id"), *in.Done)
		reply(w, http.StatusOK, todo, err)
	})
}

// read decodes a small JSON body. Demanding the JSON type also keeps a plain HTML form from writing.
func read(w http.ResponseWriter, r *http.Request, into any) bool {
	return readUpTo(w, r, into, maxBody)
}

// readUpTo is read with its own limit, for the one body that is allowed to be long.
func readUpTo(w http.ResponseWriter, r *http.Request, into any, limit int64) bool {
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		http.Error(w, "send JSON", http.StatusUnsupportedMediaType)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "that is not the expected JSON", http.StatusBadRequest)
		}
		return false
	}
	return true
}

// reply writes a result, or what the person can do about an error. Anything else stays in the log.
func reply(w http.ResponseWriter, status int, body any, err error) {
	var invalid store.Invalid
	var missing store.Missing
	switch {
	case errors.As(err, &invalid):
		http.Error(w, string(invalid), http.StatusBadRequest)
	case errors.As(err, &missing):
		http.Error(w, string(missing), http.StatusNotFound)
	case errors.Is(err, store.ErrBadTitle):
		http.Error(w, "Give it a title of up to 500 characters, on one line.", http.StatusBadRequest)
	case errors.Is(err, store.ErrNotFound):
		http.Error(w, "That to-do is gone.", http.StatusNotFound)
	case errors.Is(err, store.ErrBadPerWeek):
		http.Error(w, "A habit is done 1 to 7 times a week.", http.StatusBadRequest)
	case errors.Is(err, store.ErrBadUsualGap):
		http.Error(w, "The usual gap is 0 to 3650 days.", http.StatusBadRequest)
	case errors.Is(err, store.ErrBadDay):
		http.Error(w, "Pick a real day that is not in the future.", http.StatusBadRequest)
	case errors.Is(err, store.ErrNoHabit):
		http.Error(w, "That habit is gone.", http.StatusNotFound)
	case errors.Is(err, store.ErrNoLastDone):
		http.Error(w, "That item is gone.", http.StatusNotFound)
	case err != nil:
		slog.Error("api", "err", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
}

// gone answers a delete: nothing to send back when it worked.
func gone(w http.ResponseWriter, err error) {
	if err != nil {
		reply(w, http.StatusOK, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
