package server_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
)

func kindsServer(t *testing.T) http.Handler {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return server.New(server.Config{Web: fstest.MapFS{}, Habits: db, LastDones: db})
}

func today() string { return time.Now().UTC().Format("2006-01-02") }

func TestHabitRoutes(t *testing.T) {
	const js = "application/json"
	h := kindsServer(t)
	w := call(t, h, http.MethodGet, "/api/habits", "", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("list: %d %q", w.Code, w.Body)
	}
	w = call(t, h, http.MethodPost, "/api/habits", `{"title":"Drink water","per_week":7}`, js)
	var added store.Habit
	if err := json.Unmarshal(w.Body.Bytes(), &added); err != nil || w.Code != http.StatusCreated || added.ID == "" || added.PerWeek != 7 {
		t.Fatalf("add: %d %q %v", w.Code, w.Body, err)
	}
	if !strings.Contains(w.Body.String(), `"days":[]`) {
		t.Fatalf("days must be an empty list, got %q", w.Body)
	}
	// Tick today twice: one day counts once.
	for range 2 {
		w = call(t, h, http.MethodPost, "/api/habits/"+added.ID+"/check", `{"day":"`+today()+`","done":true}`, js)
		if w.Code != http.StatusOK {
			t.Fatalf("check: %d %q", w.Code, w.Body)
		}
	}
	var ticked store.Habit
	if err := json.Unmarshal(w.Body.Bytes(), &ticked); err != nil || len(ticked.Days) != 1 || ticked.Days[0] != today() {
		t.Fatalf("after tick: %d %q %v", w.Code, w.Body, err)
	}
	w = call(t, h, http.MethodPost, "/api/habits/"+added.ID+"/check", `{"day":"`+today()+`","done":false}`, js)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"days":[]`) {
		t.Fatalf("untick: %d %q", w.Code, w.Body)
	}
	w = call(t, h, http.MethodGet, "/api/habits", "", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"title":"Drink water"`) {
		t.Fatalf("list after: %d %q", w.Code, w.Body)
	}

	for _, tc := range []struct {
		name, path, body, contentType string
		want                          int
	}{
		{"missing per_week", "/api/habits", `{"title":"Stretch"}`, js, http.StatusBadRequest},
		{"per_week zero", "/api/habits", `{"title":"Stretch","per_week":0}`, js, http.StatusBadRequest},
		{"per_week eight", "/api/habits", `{"title":"Stretch","per_week":8}`, js, http.StatusBadRequest},
		{"blank title", "/api/habits", `{"title":" ","per_week":5}`, js, http.StatusBadRequest},
		{"unknown field", "/api/habits", `{"title":"Stretch","per_week":5,"id":"x"}`, js, http.StatusBadRequest},
		{"not json type", "/api/habits", `{}`, "text/plain", http.StatusUnsupportedMediaType},
		{"missing done", "/api/habits/" + added.ID + "/check", `{"day":"` + today() + `"}`, js, http.StatusBadRequest},
		{"bad day", "/api/habits/" + added.ID + "/check", `{"day":"yesterday","done":true}`, js, http.StatusBadRequest},
		{"future day", "/api/habits/" + added.ID + "/check", `{"day":"` + time.Now().UTC().AddDate(0, 0, 3).Format("2006-01-02") + `","done":true}`, js, http.StatusBadRequest},
		{"unknown habit", "/api/habits/nope/check", `{"day":"` + today() + `","done":true}`, js, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, h, http.MethodPost, tc.path, tc.body, tc.contentType)
			if got.Code != tc.want || got.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("got %d with Cache-Control %q, want %d", got.Code, got.Header().Get("Cache-Control"), tc.want)
			}
		})
	}
}

func TestLastDoneRoutes(t *testing.T) {
	const js = "application/json"
	h := kindsServer(t)
	w := call(t, h, http.MethodGet, "/api/last-done", "", "")
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("list: %d %q", w.Code, w.Body)
	}
	w = call(t, h, http.MethodPost, "/api/last-done", `{"title":"Water the plants","usual_days":5}`, js)
	var added store.LastDone
	if err := json.Unmarshal(w.Body.Bytes(), &added); err != nil || w.Code != http.StatusCreated || added.ID == "" || added.UsualDays != 5 {
		t.Fatalf("add: %d %q %v", w.Code, w.Body, err)
	}
	if !strings.Contains(w.Body.String(), `"days":[]`) {
		t.Fatalf("days must be an empty list, got %q", w.Body)
	}
	// usual_days may be left out, meaning no usual gap.
	w = call(t, h, http.MethodPost, "/api/last-done", `{"title":"Sort the photo box"}`, js)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"usual_days":0`) {
		t.Fatalf("no usual gap: %d %q", w.Code, w.Body)
	}
	for range 2 {
		w = call(t, h, http.MethodPost, "/api/last-done/"+added.ID+"/did", `{"day":"`+today()+`","done":true}`, js)
		if w.Code != http.StatusOK {
			t.Fatalf("did: %d %q", w.Code, w.Body)
		}
	}
	var did store.LastDone
	if err := json.Unmarshal(w.Body.Bytes(), &did); err != nil || len(did.Days) != 1 || did.Days[0] != today() {
		t.Fatalf("after did: %d %q %v", w.Code, w.Body, err)
	}
	w = call(t, h, http.MethodPost, "/api/last-done/"+added.ID+"/did", `{"day":"`+today()+`","done":false}`, js)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"days":[]`) {
		t.Fatalf("undo: %d %q", w.Code, w.Body)
	}

	for _, tc := range []struct {
		name, path, body, contentType string
		want                          int
	}{
		{"negative gap", "/api/last-done", `{"title":"Descale","usual_days":-1}`, js, http.StatusBadRequest},
		{"huge gap", "/api/last-done", `{"title":"Descale","usual_days":3651}`, js, http.StatusBadRequest},
		{"blank title", "/api/last-done", `{"title":"","usual_days":5}`, js, http.StatusBadRequest},
		{"unknown field", "/api/last-done", `{"title":"Descale","extra":1}`, js, http.StatusBadRequest},
		{"not json type", "/api/last-done", `{}`, "text/plain", http.StatusUnsupportedMediaType},
		{"missing done", "/api/last-done/" + added.ID + "/did", `{"day":"` + today() + `"}`, js, http.StatusBadRequest},
		{"bad day", "/api/last-done/" + added.ID + "/did", `{"day":"soon","done":true}`, js, http.StatusBadRequest},
		{"unknown item", "/api/last-done/nope/did", `{"day":"` + today() + `","done":true}`, js, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, h, http.MethodPost, tc.path, tc.body, tc.contentType)
			if got.Code != tc.want || got.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("got %d with Cache-Control %q, want %d", got.Code, got.Header().Get("Cache-Control"), tc.want)
			}
		})
	}
}
