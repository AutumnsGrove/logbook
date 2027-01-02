package invariants_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"

	decisions "github.com/AutumnsGrove/nova/decide/openrouter"

	"github.com/AutumnsGrove/logbook/internal/assist"
	"github.com/AutumnsGrove/logbook/internal/store"
)

// The hosted copy builds the weighting request itself (worker/src/assist). This and the Worker's
// test compare both sides with one file, so what the bench measured is what Matt's copy sends.
func TestHostedCopySendsTheSameWeightingRequest(t *testing.T) {
	var sent []byte
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, _ = io.ReadAll(r.Body)
		_, _ = io.WriteString(w, `{"answers":{"needs_questions":{"noul":0},"weight":{"score":0}}}`)
	}))
	defer model.Close()
	client := decisions.New(decisions.Config{APIKey: "test", BaseURL: model.URL + "/api/v1", ZDR: true})
	day := time.Date(2031, 1, 6, 0, 0, 0, 0, time.UTC)
	request := assist.BuildRead("typesafe/jev-1.16", assist.DefaultPrompt, " renew the car registration ", day,
		[]store.WeightExample{{Title: `pay the "rent"`, Weight: 3}, {Title: "buy café beans", Weight: 1}})
	if _, err := client.Decide(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../worker/test/assist/read-request.json")
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if err := json.Unmarshal(sent, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(want, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("the two copies would send different requests:\ngo:     %s\nworker: %s", sent, want)
	}
}
