package weightbench

import (
	"math"
	"testing"
)

func TestSummarizeCountsEveryKindOfMistake(t *testing.T) {
	preds := []Prediction{
		{CaseID: "a", Split: SplitDev, WantWeight: 1, Weight: 1, WantQuestions: true, NeedsQuestions: true, AskProbability: 0.8, CostUSD: 0.001},
		{CaseID: "b", Split: SplitDev, WantWeight: 2, Weight: 3, WantQuestions: false, NeedsQuestions: true, AskProbability: 0.7, CostUSD: 0.001},
		{CaseID: "c", Split: SplitDev, WantWeight: 3, Weight: 3, WantQuestions: true, NeedsQuestions: false, AskProbability: 0.5, CostUSD: 0.001},
		{CaseID: "d", Split: SplitDev, WantWeight: 1, Weight: 3, WantQuestions: false, NeedsQuestions: false, AskProbability: 0.2, CostUSD: 0.001},
	}
	s := Summarize(preds)
	if s.Cases != 4 || s.Predictions != 4 || s.Runs != 1 {
		t.Fatalf("counts: %+v", s)
	}
	if s.WeightAccuracy != 0.5 {
		t.Fatalf("weight accuracy %v", s.WeightAccuracy)
	}
	if s.WeightMAE != 0.75 {
		t.Fatalf("weight MAE %v", s.WeightMAE)
	}
	if s.WeightSevereRate != 0.25 {
		t.Fatalf("severe %v", s.WeightSevereRate)
	}
	wantConfusion := [3][3]int{{1, 0, 1}, {0, 0, 1}, {0, 0, 1}}
	if s.Confusion != wantConfusion {
		t.Fatalf("confusion %v", s.Confusion)
	}
	if s.NeedsQuestionsAccuracy != 0.5 || s.NeedsPrecision != 0.5 || s.NeedsRecall != 0.5 {
		t.Fatalf("ask: %+v", s)
	}
	if math.Abs(s.NeedsBrier-0.205) > 1e-9 {
		t.Fatalf("brier %v", s.NeedsBrier)
	}
	if math.Abs(s.CostUSD-0.004) > 1e-12 {
		t.Fatalf("cost %v", s.CostUSD)
	}
	if s.WeightStability != 1 || s.NeedsStability != 1 {
		t.Fatalf("single run stability: %v %v", s.WeightStability, s.NeedsStability)
	}
}

func TestSummarizeReportsRepeatStabilityAndSplits(t *testing.T) {
	preds := []Prediction{
		{CaseID: "a", Split: SplitDev, Run: 1, WantWeight: 2, Weight: 2, WantQuestions: false, NeedsQuestions: false},
		{CaseID: "a", Split: SplitDev, Run: 2, WantWeight: 2, Weight: 2, WantQuestions: false, NeedsQuestions: false},
		{CaseID: "b", Split: SplitDev, Run: 1, WantWeight: 3, Weight: 3, WantQuestions: true, NeedsQuestions: true},
		{CaseID: "b", Split: SplitDev, Run: 2, WantWeight: 3, Weight: 2, WantQuestions: true, NeedsQuestions: false},
		{CaseID: "c", Split: SplitHoldout, Run: 1, WantWeight: 1, Weight: 1, WantQuestions: false, NeedsQuestions: false},
	}
	all := SummarizeSplits(preds)
	if all.Dev == nil || all.Holdout == nil {
		t.Fatalf("missing splits: %+v", all)
	}
	if all.Dev.Cases != 2 || all.Dev.Runs != 2 || all.Dev.Predictions != 4 {
		t.Fatalf("dev counts: %+v", all.Dev)
	}
	if all.Dev.WeightStability != 0.5 || all.Dev.NeedsStability != 0.5 {
		t.Fatalf("dev stability: %+v", all.Dev)
	}
	if all.Holdout.Cases != 1 || all.Holdout.WeightAccuracy != 1 {
		t.Fatalf("holdout: %+v", all.Holdout)
	}
	if all.All.WeightAccuracy != 0.8 {
		t.Fatalf("all accuracy: %+v", all.All)
	}
}

func TestSummarizeHandlesNoPredictions(t *testing.T) {
	s := Summarize(nil)
	if s.Predictions != 0 || s.WeightAccuracy != 0 || s.NeedsPrecision != 0 {
		t.Fatalf("got %+v", s)
	}
	split := SummarizeSplits(nil)
	if split.All.Predictions != 0 || split.Dev != nil || split.Holdout != nil {
		t.Fatalf("got %+v", split)
	}
}

func TestThresholdSweepFindsTheCutAndKeepsProductionOnATie(t *testing.T) {
	preds := []Prediction{
		{WantQuestions: true, AskProbability: 0.9},
		{WantQuestions: false, AskProbability: 0.3},
		{WantQuestions: true, AskProbability: 0.8},
		{WantQuestions: false, AskProbability: 0.2},
	}
	sweep := Thresholds(preds)
	if len(sweep) != 19 {
		t.Fatalf("sweep length %d", len(sweep))
	}
	best, ok := BestThreshold(sweep)
	if !ok || best.Threshold != 0.6 || best.Accuracy != 1 {
		t.Fatalf("best %+v %v", best, ok)
	}
	if _, ok := BestThreshold(nil); ok {
		t.Fatal("an empty sweep had a best")
	}
	// A threshold above every positive probability loses recall.
	if got := sweep[len(sweep)-1]; got.Recall != 0 || got.Precision != 0 || got.Accuracy != 0.5 {
		t.Fatalf("high cut: %+v", got)
	}
}

func TestThresholdSweepEmptyIsEmpty(t *testing.T) {
	if got := Thresholds(nil); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
