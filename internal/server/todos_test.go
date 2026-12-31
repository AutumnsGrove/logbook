package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
)

func todoServer(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return server.New(server.Config{Web: fstest.MapFS{}, Todos: db}), db
}

func call(t *testing.T, h http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:8906"
	r.Header.Set("Origin", "http://127.0.0.1:8906")
	r.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestTodoRoutes(t *testing.T) {
	h, _ := todoServer(t)
	const js = "application/json"

	w := call(t, h, http.MethodGet, "/api/todos", "", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("list: %d %q", w.Code, w.Body)
	}
	w = call(t, h, http.MethodPost, "/api/todos", `{"title":"Water the plants"}`, js+"; charset=utf-8")
	var added store.Todo
	if err := json.Unmarshal(w.Body.Bytes(), &added); err != nil || w.Code != http.StatusCreated || added.ID == "" {
		t.Fatalf("add: %d %q %v", w.Code, w.Body, err)
	}
	w = call(t, h, http.MethodPost, "/api/todos/"+added.ID+"/done", `{"done":true}`, js)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"done_at"`) {
		t.Fatalf("done: %d %q", w.Code, w.Body)
	}

	for _, tc := range []struct {
		name, path, body, contentType string
		want                          int
	}{
		{"bad title", "/api/todos", `{"title":" "}`, js, http.StatusBadRequest},
		{"bad json", "/api/todos", `{`, js, http.StatusBadRequest},
		{"bad unknown field", "/api/todos", `{"title":"a","id":"x"}`, js, http.StatusBadRequest},
		{"bad form post", "/api/todos", `{"title":"a"}`, "text/plain", http.StatusUnsupportedMediaType},
		{"bad huge", "/api/todos", `{"title":"` + strings.Repeat("a", 9000) + `"}`, js, http.StatusRequestEntityTooLarge},
		{"sad missing", "/api/todos/nope/done", `{"done":true}`, js, http.StatusNotFound},
		{"sad no value", "/api/todos/" + added.ID + "/done", `{}`, js, http.StatusBadRequest},
	} {
		got := call(t, h, http.MethodPost, tc.path, tc.body, tc.contentType)
		if got.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got.Code, tc.want)
		}
		// Nothing under /api is cacheable, refusals included.
		if cache := got.Header().Get("Cache-Control"); cache != "no-store" {
			t.Errorf("%s: Cache-Control %q, want no-store", tc.name, cache)
		}
	}
}

func TestTodoRoutesSayNothingAboutABrokenDatabase(t *testing.T) {
	h, db := todoServer(t)
	_ = db.Close()
	w := call(t, h, http.MethodGet, "/api/todos", "", "")
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "sql") {
		t.Fatalf("got %d %q", w.Code, w.Body)
	}
}
