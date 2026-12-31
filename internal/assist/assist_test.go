package assist_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/assist"
	"github.com/AutumnsGrove/logbook/internal/store"
)

// fake stands in for OpenRouter: decisions at /systemone, chat at /chat/completions.
type fake struct {
	decision string // the answers object
	chat     string // the assistant's text
	status   int
	sent     []string
	calls    int
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.sent = append(f.sent, string(body))
	f.calls++
	if f.status != 0 {
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, `{"error":{"message":"no"}}`)
		return
	}
	switch r.URL.Path {
	case "/api/v1/systemone":
		_, _ = fmt.Fprintf(w, `{"answers":%s,"usage":{"input_tokens":100,"output_tokens":0,"cost":0.001}}`, f.decision)
	case "/api/v1/chat/completions":
		content, _ := json.Marshal(f.chat)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":%s},\"finish_reason\":\"stop\"}]}\n\n", content)
		_, _ = io.WriteString(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":200,\"completion_tokens\":50,\"total_tokens\":250,\"cost\":0.002}}\n\ndata: [DONE]\n\n")
	default:
		http.NotFound(w, r)
	}
}

func setup(t *testing.T, f http.Handler, capUSD float64) (*assist.Assistant, *store.Store) {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "logbook.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	return assist.New(assist.Config{
		Key: "test-key", BaseURL: server.URL + "/api/v1", DecisionModel: "typesafe/jev-1.16",
		ChatModel: "test/chat", CapUSD: capUSD, Store: db,
	}), db
}

const heavyAndClear = `{"needs_questions":{"type":"noul","noul":0.1},"weight":{"type":"score","score":1.8}}`

func TestReadJudgesWeightAndWhetherToAsk(t *testing.T) {
	f := &fake{decision: heavyAndClear}
	a, _ := setup(t, f, 5)
	got, err := a.Read(context.Background(), "renew the car registration", "2031-01-06")
	if err != nil || got.NeedsQuestions || got.Weight != 3 {
		t.Fatalf("got %+v %v", got, err)
	}
	status, err := a.Status(context.Background())
	if err != nil || !status.Configured || !status.On || status.Paused || status.SpentUSD != 0.001 || status.CapUSD != 5 {
		t.Fatalf("got %+v %v", status, err)
	}
	f.decision = `{"needs_questions":{"type":"noul","noul":0.9},"weight":{"type":"score","score":0}}`
	got, err = a.Read(context.Background(), "sort out the garage", "2031-01-06")
	if err != nil || !got.NeedsQuestions || got.Weight != 1 {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestNothingIsSentWhenItShouldNotBe(t *testing.T) {
	ctx := context.Background()
	f := &fake{decision: heavyAndClear}
	a, db := setup(t, f, 0.001)
	if _, err := a.Read(ctx, "  ", "2031-01-06"); err == nil {
		t.Fatal("blank words")
	}
	if _, err := a.Read(ctx, "x", "tomorrow"); err == nil {
		t.Fatal("a date that is not one")
	}
	if _, err := a.Read(ctx, strings.Repeat("a", 501), "2031-01-06"); err == nil {
		t.Fatal("too long")
	}
	if f.calls != 0 {
		t.Fatalf("sent %d", f.calls)
	}
	if _, err := a.Read(ctx, "ring the bank", "2031-01-06"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Read(ctx, "ring the bank", "2031-01-06"); !errors.Is(err, assist.ErrPaused) || f.calls != 1 {
		t.Fatalf("over the cap: %v after %d calls", err, f.calls)
	}
	if status, _ := a.Status(ctx); !status.Paused {
		t.Fatal("status should say paused")
	}
	off, _ := db.Settings(ctx)
	off.UseModel = false
	if _, err := db.SaveSettings(ctx, off); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Read(ctx, "ring the bank", "2031-01-06"); !errors.Is(err, assist.ErrOff) {
		t.Fatal(err)
	}
}

func TestAnInstallWithoutAKeySaysSo(t *testing.T) {
	var a *assist.Assistant
	status, err := a.Status(context.Background())
	if err != nil || status.Configured {
		t.Fatalf("got %+v %v", status, err)
	}
	if _, err := a.Read(context.Background(), "x", "2031-01-06"); !errors.Is(err, assist.ErrNotConfigured) {
		t.Fatal(err)
	}
}

func TestAFailedModelIsAnError(t *testing.T) {
	a, _ := setup(t, &fake{status: http.StatusInternalServerError}, 5)
	if _, err := a.Read(context.Background(), "ring the bank", "2031-01-06"); !errors.Is(err, assist.ErrModel) {
		t.Fatal(err)
	}
	a, _ = setup(t, &fake{chat: "Sure! Here you go."}, 5)
	turns := []assist.Turn{{Who: "you", Text: "sort out the garage"}}
	if _, err := a.Interview(context.Background(), "2031-01-06", turns); !errors.Is(err, assist.ErrModel) {
		t.Fatalf("a reply that is not JSON: %v", err)
	}
}

func TestInterviewKeepsThePersonsOwnWords(t *testing.T) {
	f := &fake{chat: "```json\n{\"question\":\"When do you need it done by?\",\"title\":\"Sort out the garage\"," +
		"\"due_on\":\"\",\"first_step\":\"\",\"notes\":\"\"}\n```"}
	a, _ := setup(t, f, 5)
	turns := []assist.Turn{{Who: "you", Text: "sort out the garage"}}
	got, err := a.Interview(context.Background(), "2031-01-06", turns)
	if err != nil || got.Question != "When do you need it done by?" || got.Title != "Sort out the garage" {
		t.Fatalf("got %+v %v", got, err)
	}
	if !strings.Contains(f.sent[0], "2031-01-06") || !strings.Contains(f.sent[0], "Monday") {
		t.Fatal("the model needs today's date")
	}
	// Invented words and a date that is not one are dropped (decision 23).
	f.chat = `{"question":"","title":"Declutter and reorganize your workshop space","due_on":"soon",` +
		`"first_step":"Buy shelving units","notes":"the old paint tins"}`
	turns = append(turns, assist.Turn{Who: "app", Text: "Anything first?"}, assist.Turn{Who: "you", Text: "move the old paint tins"})
	got, err = a.Interview(context.Background(), "2031-01-06", turns)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Sort out the garage" || got.DueOn != "" || got.FirstStep != "" || got.Notes != "the old paint tins" {
		t.Fatalf("got %+v", got)
	}
}

func TestInterviewStopsAskingAfterThreeQuestions(t *testing.T) {
	f := &fake{chat: `{"question":"And another thing?","title":"Sort out the garage"}`}
	a, _ := setup(t, f, 5)
	turns := []assist.Turn{{Who: "you", Text: "sort out the garage"}}
	for range 3 {
		turns = append(turns, assist.Turn{Who: "app", Text: "?"}, assist.Turn{Who: "you", Text: "no"})
	}
	got, err := a.Interview(context.Background(), "2031-01-06", turns)
	if err != nil || got.Question != "" {
		t.Fatalf("got %+v %v", got, err)
	}
	for _, bad := range [][]assist.Turn{nil, {{Who: "app", Text: "hi"}}, {{Who: "them", Text: "x"}}, make([]assist.Turn, 20)} {
		if _, err := a.Interview(context.Background(), "2031-01-06", bad); err == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
}

func TestADateTheyNeverGaveIsDropped(t *testing.T) {
	f := &fake{chat: `{"question":"","title":"Sort out the garage","due_on":"2031-01-15"}`}
	a, _ := setup(t, f, 5)
	for words, keep := range map[string]bool{
		"sort out the garage":                 false,
		"sort out the garage, it is a mess":   false,
		"sort out the garage by wednesday":    true,
		"sort out the garage in two weeks":    true,
		"sort out the garage before the 15th": true,
		"sort out the garage in January":      true,
		"sort out the garage tomorrow":        true,
		"buy 2 apples":                        false,
		"clear 3 emails from room 101":        false,
		"may need to sort out the garage":     false,
		"May need to sort out the garage":     false,
		"sort out the garage in May":          true,
		"sort out the garage by may":          true,
		"sort out the garage, May 5":          true,
		"sort out the garage in Aug":          true,
		"sort out the garage on 15/1":         true,
		"sort out the garage 2031-01-15":      true,
		"sort out the garage by the 15":       true,
		"sort out the garage on 15":           true,
		"this may take me 2 days off":         true,
		"this may be a mess":                  false,
		"sort out the garage in Mar":          true,
		"sort out the garage next May":        true,
		"sort out the garage, due May":        true,
		"sort out the garage May 2031":        true,
		"clear the 3 shelves from room 101":   false,
		"put the boxes on 2 shelves":          false,
		"get it lifted by 3 people":           false,
		"sort out the garage by the 15, ok":   true,
		"sort out the garage next may":        true,
		"sort out the garage, due may":        true,
		"sort out the garage early May":       true,
		"sort out the garage late may":        true,
		"sort out the garage mid-May":         true,
	} {
		got, err := a.Interview(context.Background(), "2031-01-06", []assist.Turn{{Who: "you", Text: words}})
		if err != nil || (got.DueOn != "") != keep {
			t.Errorf("%q: got %q %v", words, got.DueOn, err)
		}
	}
}

func TestCallsInFlightCountAgainstTheCap(t *testing.T) {
	arrived, release := make(chan struct{}), make(chan struct{})
	f := &fake{decision: heavyAndClear}
	var seen atomic.Int32
	// Only the first call is held: a second one that gets through must not hang the test.
	held := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen.Add(1) == 1 {
			arrived <- struct{}{}
			<-release
		}
		f.ServeHTTP(w, r)
	})
	// Room for one call's worst case and no more.
	a, _ := setup(t, held, 0.0005)
	first := make(chan error)
	go func() {
		_, err := a.Read(context.Background(), "ring the bank", "2031-01-06")
		first <- err
	}()
	<-arrived
	if _, err := a.Read(context.Background(), "ring the bank", "2031-01-06"); !errors.Is(err, assist.ErrPaused) {
		t.Errorf("a second call while the first is out: %v", err)
	}
	close(release)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
}

func TestADayAtTheEndOfAnEarlierReplyStillCounts(t *testing.T) {
	a, _ := setup(t, &fake{chat: `{"question":"","title":"Sort out the garage","due_on":"2031-01-15"}`}, 5)
	turns := []assist.Turn{
		{Who: "you", Text: "sort out the garage by the 15"},
		{Who: "app", Text: "Anything first?"},
		{Who: "you", Text: "move the tins"},
	}
	got, err := a.Interview(context.Background(), "2031-01-06", turns)
	if err != nil || got.DueOn != "2031-01-15" {
		t.Fatalf("got %+v %v", got, err)
	}
}
