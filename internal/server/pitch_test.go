package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
)

func fullServer(t *testing.T, backup func() (time.Time, bool, error)) http.Handler {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return server.New(server.Config{
		Web: fstest.MapFS{}, Todos: db, Habits: db, LastDones: db, Goals: db, Journal: db, Backup: backup,
	})
}

// send makes a JSON call, checks the status and returns the body's id when it has one.
func send(t *testing.T, h http.Handler, method, path, body string, want int) (string, string) {
	t.Helper()
	kind := ""
	if body != "" {
		kind = "application/json"
	}
	w := call(t, h, method, path, body, kind)
	if w.Code != want {
		t.Fatalf("%s %s: got %d %q, want %d", method, path, w.Code, w.Body, want)
	}
	if cache := w.Header().Get("Cache-Control"); cache != "no-store" {
		t.Fatalf("%s %s: Cache-Control %q", method, path, cache)
	}
	var got struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	return w.Body.String(), got.ID
}

func TestPitchRoutes(t *testing.T) {
	h := fullServer(t, nil)
	day := time.Now().UTC().Format("2006-01-02")

	_, todo := send(t, h, http.MethodPost, "/api/todos", `{"title":"Post the parcel","weight":3,"pinned":true}`, 201)
	body, _ := send(t, h, http.MethodPatch, "/api/todos/"+todo, `{"due_on":"2031-01-15"}`, 200)
	if !strings.Contains(body, `"due_on":"2031-01-15"`) || !strings.Contains(body, `"pinned":true`) {
		t.Fatalf("got %s", body)
	}
	send(t, h, http.MethodPatch, "/api/todos/"+todo, `{"weight":9}`, 400)
	send(t, h, http.MethodPatch, "/api/todos/nope", `{"weight":1}`, 404)
	send(t, h, http.MethodPost, "/api/todos/"+todo+"/done", `{"done":true}`, 200)
	since := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	until := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	body, _ = send(t, h, http.MethodGet, "/api/todos/done?since="+since+"&until="+until, "", 200)
	if !strings.Contains(body, todo) {
		t.Fatalf("got %s", body)
	}
	send(t, h, http.MethodGet, "/api/todos/done?since=yesterday", "", 400)
	send(t, h, http.MethodDelete, "/api/todos/"+todo, "", 204)
	send(t, h, http.MethodDelete, "/api/todos/"+todo, "", 404)

	_, habit := send(t, h, http.MethodPost, "/api/habits", `{"title":"Stretch","per_week":5}`, 201)
	send(t, h, http.MethodPatch, "/api/habits/"+habit, `{"title":"Stretch","per_week":3}`, 200)
	// Only what changed is sent, and nothing at all is a mistake.
	send(t, h, http.MethodPatch, "/api/habits/"+habit, `{"title":"Stretch"}`, 200)
	send(t, h, http.MethodPatch, "/api/habits/"+habit, `{}`, 400)
	send(t, h, http.MethodDelete, "/api/habits/"+habit, "", 204)
	send(t, h, http.MethodPatch, "/api/habits/"+habit, `{"title":"Stretch","per_week":3}`, 404)

	_, item := send(t, h, http.MethodPost, "/api/last-done", `{"title":"Descale the kettle"}`, 201)
	send(t, h, http.MethodPatch, "/api/last-done/"+item, `{"title":"Descale","usual_days":30}`, 200)
	send(t, h, http.MethodPatch, "/api/last-done/"+item, `{"usual_days":14}`, 200)
	send(t, h, http.MethodPatch, "/api/last-done/"+item, `{}`, 400)
	send(t, h, http.MethodDelete, "/api/last-done/"+item, "", 204)

	send(t, h, http.MethodPost, "/api/moods", `{"day":"`+day+`","value":4.5}`, 201)
	send(t, h, http.MethodPost, "/api/moods", `{"day":"`+day+`","value":9}`, 400)
	send(t, h, http.MethodPost, "/api/moods", `{"day":"`+day+`"}`, 400)
	body, _ = send(t, h, http.MethodGet, "/api/moods?from="+day+"&to="+day, "", 200)
	if !strings.Contains(body, `"value":4.5`) {
		t.Fatalf("got %s", body)
	}

	_, goal := send(t, h, http.MethodPost, "/api/goals",
		`{"kind":"yearly","title":"Bake more bread","year":2031,"loop":["Try a loaf"],"steps":["Buy flour"]}`, 201)
	send(t, h, http.MethodPatch, "/api/goals/"+goal, `{"note":"why"}`, 200)
	body, _ = send(t, h, http.MethodPost, "/api/goals/"+goal+"/entries", `{"title":"Baked","day":"`+day+`"}`, 201)
	var g store.Goal
	if err := json.Unmarshal([]byte(body), &g); err != nil || len(g.Entries) != 1 || len(g.Steps) != 1 {
		t.Fatalf("got %s %v", body, err)
	}
	send(t, h, http.MethodPost, "/api/goals/"+goal+"/steps", `{"title":"Find a tin"}`, 201)
	send(t, h, http.MethodPost, "/api/goals/"+goal+"/steps/"+g.Steps[0].ID, `{"done":true}`, 200)
	send(t, h, http.MethodPost, "/api/goals/"+goal+"/steps/"+g.Steps[0].ID, `{}`, 400)
	send(t, h, http.MethodDelete, "/api/goals/"+goal+"/steps/"+g.Steps[0].ID, "", 200)
	send(t, h, http.MethodDelete, "/api/goals/"+goal+"/entries/"+g.Entries[0].ID, "", 200)
	send(t, h, http.MethodDelete, "/api/goals/"+goal+"/entries/nope", "", 404)
	send(t, h, http.MethodGet, "/api/goals", "", 200)
	send(t, h, http.MethodDelete, "/api/goals/"+goal, "", 204)

	send(t, h, http.MethodPut, "/api/checkins/2031-01", `{"note":"A good month"}`, 200)
	body, _ = send(t, h, http.MethodGet, "/api/checkins/2031-01", "", 200)
	if !strings.Contains(body, "A good month") {
		t.Fatalf("got %s", body)
	}
	send(t, h, http.MethodGet, "/api/checkins/soon", "", 400)

	body, _ = send(t, h, http.MethodGet, "/api/settings", "", 200)
	send(t, h, http.MethodPut, "/api/settings", strings.Replace(body, `"auto"`, `"dark"`, 1), 200)
	send(t, h, http.MethodPut, "/api/settings", strings.Replace(body, `"ink"`, `"mud"`, 1), 400)

	if body, _ = send(t, h, http.MethodGet, "/api/backup", "", 200); strings.TrimSpace(body) != "{}" {
		t.Fatalf("got %s", body)
	}
}

func TestBackupTime(t *testing.T) {
	at := time.Date(2031, 1, 2, 3, 4, 5, 0, time.UTC)
	h := fullServer(t, func() (time.Time, bool, error) { return at, true, nil })
	if body, _ := send(t, h, http.MethodGet, "/api/backup", "", 200); !strings.Contains(body, "2031-01-02T03:04:05Z") {
		t.Fatalf("got %s", body)
	}
}

func TestDeleteNeedsTheSameOrigin(t *testing.T) {
	h := fullServer(t, nil)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/api/todos/x", nil)
	r.Host = "127.0.0.1:8906"
	r.Header.Set("Origin", "http://elsewhere.example")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("got %d", w.Code)
	}
}
