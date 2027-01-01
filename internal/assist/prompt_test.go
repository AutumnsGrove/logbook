package assist_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AutumnsGrove/nova/decide"

	"github.com/AutumnsGrove/logbook/internal/assist"
	"github.com/AutumnsGrove/logbook/internal/store"
)

func TestDefaultPromptIsUsable(t *testing.T) {
	if err := assist.DefaultPrompt.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(assist.DefaultPrompt.Levels) != 3 {
		t.Fatalf("levels: %d", len(assist.DefaultPrompt.Levels))
	}
}

// The promoted prompt is also a file in the benchmark, so the same wording can be
// copied and changed as the next candidate.
func TestDefaultPromptMatchesItsBenchmarkFile(t *testing.T) {
	path := filepath.Join("..", "..", "bench", "weighting", "prompts", assist.DefaultPrompt.Name+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var fromFile assist.Prompt
	if err := json.Unmarshal(data, &fromFile); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromFile, assist.DefaultPrompt) {
		t.Fatalf("DefaultPrompt and %s differ:\nfile: %+v\ncode: %+v", path, fromFile, assist.DefaultPrompt)
	}
}

func TestPromptValidateRefusesBadShape(t *testing.T) {
	good := assist.DefaultPrompt
	cases := []struct {
		name string
		edit func(*assist.Prompt)
	}{
		{"no name", func(p *assist.Prompt) { p.Name = "  " }},
		{"no ask", func(p *assist.Prompt) { p.Ask = "" }},
		{"no weight", func(p *assist.Prompt) { p.Weight = "" }},
		{"two levels", func(p *assist.Prompt) { p.Levels = p.Levels[:2] }},
		{"empty level", func(p *assist.Prompt) { p.Levels[1] = " " }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := good
			p.Levels = append([]string(nil), good.Levels...)
			tc.edit(&p)
			if err := p.Validate(); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestBuildReadUsesThePromptAndExamples(t *testing.T) {
	p := assist.Prompt{
		Name: "candidate", Ask: "ASK WORDS", Weight: "WEIGHT WORDS",
		Levels: []string{"l1", "l2", "l3"},
	}
	day := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	req := assist.BuildRead("vendor/model", p, "  water the plants  ", day, []store.WeightExample{
		{Title: "pay the rent", Weight: 3}, {Title: "buy milk", Weight: 1},
	})
	state, _ := req.State.(string)
	for _, want := range []string{
		"Today is Monday 2027-01-04.", "water the plants",
		`"pay the rent": heavy`, `"buy milk": light`,
	} {
		if !strings.Contains(state, want) {
			t.Fatalf("state missing %q:\n%s", want, state)
		}
	}
	if strings.Contains(state, "  water") {
		t.Fatalf("text was not trimmed: %q", state)
	}
	if req.Model != "vendor/model" || len(req.Questions) != 2 {
		t.Fatalf("request: %+v", req)
	}
	ask := req.Questions["needs_questions"]
	if ask.Instructions != "ASK WORDS" {
		t.Fatalf("ask: %+v", ask)
	}
	weight := req.Questions["weight"]
	if weight.Instructions != "WEIGHT WORDS" || strings.Join(weight.Levels, ",") != "l1,l2,l3" {
		t.Fatalf("weight: %+v", weight)
	}
	weight.Levels[0] = "changed"
	if p.Levels[0] != "l1" {
		t.Fatal("the request shares the prompt's level slice")
	}
}

func TestParseReadingRoundsTheSameWayAsBefore(t *testing.T) {
	for _, tc := range []struct {
		score float64
		noul  float64
		want  assist.Reading
	}{
		{0, 0.59, assist.Reading{Weight: 1, NeedsQuestions: false}},
		{0.49, 0.6, assist.Reading{Weight: 1, NeedsQuestions: true}},
		{0.5, 0, assist.Reading{Weight: 2, NeedsQuestions: false}},
		{1.49, 0, assist.Reading{Weight: 2, NeedsQuestions: false}},
		{1.5, 1, assist.Reading{Weight: 3, NeedsQuestions: true}},
		{2, 0, assist.Reading{Weight: 3, NeedsQuestions: false}},
	} {
		res := decide.Response{Answers: map[string]decide.Answer{
			"weight":          {Kind: decide.KindScore, Score: tc.score},
			"needs_questions": {Kind: decide.KindNoul, Noul: tc.noul},
		}}
		got := assist.ParseReading(&res)
		if got != tc.want {
			t.Fatalf("score %v noul %v: got %+v want %+v", tc.score, tc.noul, got, tc.want)
		}
	}
}
