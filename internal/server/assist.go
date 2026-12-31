package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/AutumnsGrove/logbook/internal/assist"
)

// Assistant is the model-backed helper. It only answers: nothing it says is saved (decision 27).
type Assistant interface {
	Status(ctx context.Context) (assist.Status, error)
	Read(ctx context.Context, text, today string) (assist.Reading, error)
	Interview(ctx context.Context, today string, turns []assist.Turn) (assist.Draft, error)
}

// Twelve lines of 500 characters, each of which JSON may escape to twelve bytes.
const maxInterview = 128 << 10

func assistRoutes(mux *http.ServeMux, helper Assistant) {
	if helper == nil {
		// A nil *assist.Assistant answers as an install without a model.
		helper = (*assist.Assistant)(nil)
	}
	mux.HandleFunc("GET /api/assist", func(w http.ResponseWriter, r *http.Request) {
		status, err := helper.Status(r.Context())
		reply(w, http.StatusOK, status, err)
	})
	mux.HandleFunc("POST /api/assist/read", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Text  string `json:"text"`
			Today string `json:"today"`
		}
		if !read(w, r, &in) {
			return
		}
		got, err := helper.Read(r.Context(), in.Text, in.Today)
		assistReply(w, got, err)
	})
	mux.HandleFunc("POST /api/assist/interview", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Today string        `json:"today"`
			Turns []assist.Turn `json:"turns"`
		}
		if !readUpTo(w, r, &in, maxInterview) {
			return
		}
		got, err := helper.Interview(r.Context(), in.Today, in.Turns)
		assistReply(w, got, err)
	})
}

func assistReply(w http.ResponseWriter, body any, err error) {
	switch {
	case errors.Is(err, assist.ErrNotConfigured), errors.Is(err, assist.ErrOff), errors.Is(err, assist.ErrPaused):
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	case errors.Is(err, assist.ErrModel):
		http.Error(w, err.Error(), http.StatusBadGateway)
	default:
		reply(w, http.StatusOK, body, err)
	}
}
