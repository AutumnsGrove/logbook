package weightbench

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/AutumnsGrove/nova/decide"
	"github.com/AutumnsGrove/nova/provider"

	"github.com/AutumnsGrove/logbook/internal/assist"
)

type fakeDecider struct {
	mu      sync.Mutex
	calls   int
	err     error
	lastReq decide.Request
}

func (f *fakeDecider) Decide(_ context.Context, req decide.Request) (*decide.Response, error) {
	f.mu.Lock()
	f.calls++
	f.lastReq = req
	err := f.err
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	state, _ := req.State.(string)
	score, noul := 0.0, 0.1
	switch {
	case strings.Contains(state, "HEAVY"):
		score, noul = 2, 0.9
	case strings.Contains(state, "MID"):
		score, noul = 1, 0.5
	}
	return &decide.Response{
		Model: "vendor/actual",
		Answers: map[string]decide.Answer{
			"needs_questions": {Kind: decide.KindNoul, Noul: noul},
			"weight":          {Kind: decide.KindScore, Score: score},
		},
		Usage: provider.Usage{CostUSD: 0.001},
	}, nil
}

func testCases() []Case {
	return []Case{
		{ID: "heavy", Split: SplitDev, Today: "2027-01-04", Text: "HEAVY job", Weight: 3, NeedsQuestions: true, Because: "big"},
		{ID: "light", Split: SplitDev, Today: "2027-01-04", Text: "light errand", Weight: 1, NeedsQuestions: false, Because: "quick"},
		{ID: "hold", Split: SplitHoldout, Today: "2027-01-04", Text: "HEAVY holdout", Weight: 3, NeedsQuestions: true, Because: "big"},
	}
}

func TestRunScoresEveryCaseAndKeepsTheOrder(t *testing.T) {
	prompt := assist.Prompt{
		Name: "candidate", Ask: "MY ASK", Weight: "MY WEIGHT",
		Levels: []string{"low", "mid", "high"},
	}
	f := &fakeDecider{}
	report, err := Run(context.Background(), f, testCases(), Options{
		Model: "vendor/model", Prompt: prompt, Repeat: 2, Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if f.calls != 6 || len(report.Predictions) != 6 {
		t.Fatalf("calls %d predictions %d", f.calls, len(report.Predictions))
	}
	wantIDs := []string{"heavy", "heavy", "light", "light", "hold", "hold"}
	for i, p := range report.Predictions {
		if p.CaseID != wantIDs[i] || p.Run != i%2+1 {
			t.Fatalf("prediction %d: %+v", i, p)
		}
	}
	if report.Predictions[0].Weight != 3 || !report.Predictions[0].NeedsQuestions || report.Predictions[0].AskProbability != 0.9 {
		t.Fatalf("heavy: %+v", report.Predictions[0])
	}
	if report.Predictions[2].Weight != 1 || report.Predictions[2].NeedsQuestions {
		t.Fatalf("light: %+v", report.Predictions[2])
	}
	if report.Summaries.All.WeightAccuracy != 1 || report.Summaries.All.NeedsQuestionsAccuracy != 1 {
		t.Fatalf("summary: %+v", report.Summaries.All)
	}
	if report.Summaries.Dev == nil || report.Summaries.Holdout == nil {
		t.Fatalf("splits missing: %+v", report.Summaries)
	}
	if report.Summaries.Dev.Predictions != 4 || report.Summaries.Holdout.Predictions != 2 {
		t.Fatalf("split counts: %+v", report.Summaries)
	}
	if report.TotalCostUSD != 0.006 {
		t.Fatalf("cost %v", report.TotalCostUSD)
	}
	if len(report.ReportedModels) != 1 || report.ReportedModels[0] != "vendor/actual" {
		t.Fatalf("reported models %v", report.ReportedModels)
	}
	if report.BestDevCut == nil || report.Prompt.Name != "candidate" {
		t.Fatalf("report: %+v", report)
	}
	f.mu.Lock()
	last := f.lastReq
	f.mu.Unlock()
	if last.Questions["needs_questions"].Instructions != "MY ASK" ||
		last.Questions["weight"].Instructions != "MY WEIGHT" ||
		strings.Join(last.Questions["weight"].Levels, ",") != "low,mid,high" {
		t.Fatalf("prompt not used: %+v", last.Questions)
	}
}

func TestRunCanScoreOneSplit(t *testing.T) {
	f := &fakeDecider{}
	report, err := Run(context.Background(), f, testCases(), Options{
		Model: "vendor/model", Prompt: assist.DefaultPrompt, Split: SplitDev, Repeat: 1, Concurrency: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if f.calls != 2 || len(report.Predictions) != 2 {
		t.Fatalf("calls %d predictions %d", f.calls, len(report.Predictions))
	}
	if report.Summaries.Dev == nil || report.Summaries.Holdout != nil {
		t.Fatalf("splits: %+v", report.Summaries)
	}
}

func TestRunHoldoutOnlyHasNoDevCut(t *testing.T) {
	f := &fakeDecider{}
	report, err := Run(context.Background(), f, testCases(), Options{
		Model: "vendor/model", Prompt: assist.DefaultPrompt, Split: SplitHoldout, Repeat: 1, Concurrency: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.BestDevCut != nil {
		t.Fatalf("holdout-only run reported a dev cut: %+v", report.BestDevCut)
	}
	if report.Summaries.Holdout == nil || report.Summaries.Dev != nil {
		t.Fatalf("splits: %+v", report.Summaries)
	}
	if f.calls != 1 {
		t.Fatalf("calls %d", f.calls)
	}
}

func TestRunStopsOnABadCall(t *testing.T) {
	cases := testCases()
	f := &fakeDecider{err: errors.New("upstream is down")}
	if _, err := Run(context.Background(), f, cases, Options{
		Model: "vendor/model", Prompt: assist.DefaultPrompt, Repeat: 2, Concurrency: 1,
	}); err == nil || !strings.Contains(err.Error(), "heavy") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunRefusesBadOptions(t *testing.T) {
	good := Options{Model: "vendor/model", Prompt: assist.DefaultPrompt, Repeat: 1, Concurrency: 1}
	all := testCases()
	devOnly := []Case{{ID: "only-dev", Split: SplitDev, Today: "2027-01-04", Text: "x", Weight: 1, Because: "y"}}
	for _, tc := range []struct {
		name  string
		cases []Case
		edit  func(*Options)
	}{
		{"no model", all, func(o *Options) { o.Model = "" }},
		{"bad prompt", all, func(o *Options) { o.Prompt.Levels = nil }},
		{"no repeat", all, func(o *Options) { o.Repeat = 0 }},
		{"no concurrency", all, func(o *Options) { o.Concurrency = 0 }},
		{"bad split", all, func(o *Options) { o.Split = "train" }},
		{"empty split", devOnly, func(o *Options) { o.Split = SplitHoldout }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := good
			tc.edit(&o)
			if _, err := Run(context.Background(), &fakeDecider{}, tc.cases, o); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
