package weightbench

import (
	"math"
	"sort"

	"github.com/AutumnsGrove/logbook/internal/assist"
)

// Prediction is one model answer for one case.
type Prediction struct {
	CaseID         string  `json:"case_id"`
	Split          string  `json:"split"`
	Run            int     `json:"run"`
	WantWeight     int     `json:"want_weight"`
	Weight         int     `json:"weight"`
	WeightScore    float64 `json:"weight_score"`
	WantQuestions  bool    `json:"want_questions"`
	NeedsQuestions bool    `json:"needs_questions"`
	AskProbability float64 `json:"ask_probability"`
	ReportedModel  string  `json:"reported_model,omitempty"`
	CostUSD        float64 `json:"cost_usd"`
}

// Summary is how well one set of predictions did.
type Summary struct {
	Cases                  int       `json:"cases"`
	Runs                   int       `json:"runs"`
	Predictions            int       `json:"predictions"`
	WeightAccuracy         float64   `json:"weight_accuracy"`
	WeightMAE              float64   `json:"weight_mae"`
	WeightSevereRate       float64   `json:"weight_severe_rate"`
	WeightStability        float64   `json:"weight_stability"`
	Confusion              [3][3]int `json:"confusion"`
	NeedsQuestionsAccuracy float64   `json:"needs_questions_accuracy"`
	NeedsPrecision         float64   `json:"needs_precision"`
	NeedsRecall            float64   `json:"needs_recall"`
	NeedsBrier             float64   `json:"needs_brier"`
	NeedsStability         float64   `json:"needs_stability"`
	CostUSD                float64   `json:"cost_usd"`
}

// Summaries holds the overall score and each split that has predictions.
type Summaries struct {
	All     Summary  `json:"all"`
	Dev     *Summary `json:"dev,omitempty"`
	Holdout *Summary `json:"holdout,omitempty"`
}

// Summarize scores predictions. With no predictions it returns zeroes.
func Summarize(preds []Prediction) Summary {
	s := Summary{Predictions: len(preds)}
	if len(preds) == 0 {
		return s
	}
	types := make(map[string]struct{})
	var weightMatches, weightAbs, severe, askMatches int
	var truePos, falsePos, falseNeg int
	var brier float64
	for _, p := range preds {
		types[p.CaseID] = struct{}{}
		diff := p.Weight - p.WantWeight
		if diff < 0 {
			diff = -diff
		}
		if diff == 0 {
			weightMatches++
		}
		if diff == 2 {
			severe++
		}
		weightAbs += diff
		if p.Weight >= 1 && p.Weight <= 3 && p.WantWeight >= 1 && p.WantWeight <= 3 {
			s.Confusion[p.WantWeight-1][p.Weight-1]++
		}
		if p.NeedsQuestions == p.WantQuestions {
			askMatches++
		}
		if p.NeedsQuestions && p.WantQuestions {
			truePos++
		} else if p.NeedsQuestions && !p.WantQuestions {
			falsePos++
		} else if !p.NeedsQuestions && p.WantQuestions {
			falseNeg++
		}
		want := 0.0
		if p.WantQuestions {
			want = 1
		}
		brier += (p.AskProbability - want) * (p.AskProbability - want)
		s.CostUSD += p.CostUSD
	}
	n := float64(len(preds))
	s.Cases = len(types)
	s.Runs = len(preds) / len(types)
	s.WeightAccuracy = float64(weightMatches) / n
	s.WeightMAE = float64(weightAbs) / n
	s.WeightSevereRate = float64(severe) / n
	s.NeedsQuestionsAccuracy = float64(askMatches) / n
	s.NeedsBrier = brier / n
	if truePos+falsePos > 0 {
		s.NeedsPrecision = float64(truePos) / float64(truePos+falsePos)
	}
	if truePos+falseNeg > 0 {
		s.NeedsRecall = float64(truePos) / float64(truePos+falseNeg)
	}
	s.WeightStability, s.NeedsStability = stability(preds)
	return s
}

// stability is the share of cases whose repeats all agreed. A single run always agrees.
func stability(preds []Prediction) (weight, ask float64) {
	type seen struct {
		firstW   int
		firstAsk bool
		weightOK bool
		askOK    bool
	}
	byCase := make(map[string]*seen)
	order := make([]string, 0, len(preds))
	for _, p := range preds {
		st, ok := byCase[p.CaseID]
		if !ok {
			byCase[p.CaseID] = &seen{
				firstW: p.Weight, firstAsk: p.NeedsQuestions,
				weightOK: true, askOK: true,
			}
			order = append(order, p.CaseID)
			continue
		}
		if p.Weight != st.firstW {
			st.weightOK = false
		}
		if p.NeedsQuestions != st.firstAsk {
			st.askOK = false
		}
	}
	if len(order) == 0 {
		return 0, 0
	}
	var wOK, aOK int
	for _, id := range order {
		st := byCase[id]
		if st.weightOK {
			wOK++
		}
		if st.askOK {
			aOK++
		}
	}
	return float64(wOK) / float64(len(order)), float64(aOK) / float64(len(order))
}

// SummarizeSplits scores all predictions, then dev and holdout when present.
func SummarizeSplits(preds []Prediction) Summaries {
	out := Summaries{All: Summarize(preds)}
	selectSplit := func(split string) []Prediction {
		var out []Prediction
		for _, p := range preds {
			if p.Split == split {
				out = append(out, p)
			}
		}
		return out
	}
	dev := selectSplit(SplitDev)
	if len(dev) > 0 {
		s := Summarize(dev)
		out.Dev = &s
	}
	holdout := selectSplit(SplitHoldout)
	if len(holdout) > 0 {
		s := Summarize(holdout)
		out.Holdout = &s
	}
	return out
}

// ThresholdScore is the ask-a-question decision re-cut at one probability.
type ThresholdScore struct {
	Threshold float64 `json:"threshold"`
	Accuracy  float64 `json:"accuracy"`
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
}

// Thresholds sweeps the ask threshold from 0.05 to 0.95 in steps of 0.05, which shows
// whether a prompt got the ordering right even if the cut-off is in the wrong place.
func Thresholds(preds []Prediction) []ThresholdScore {
	out := make([]ThresholdScore, 0, 19)
	if len(preds) == 0 {
		return out
	}
	for i := 5; i <= 95; i += 5 {
		t := float64(i) / 100
		var correct, tp, fp, fn int
		for _, p := range preds {
			asked := p.AskProbability >= t
			if asked == p.WantQuestions {
				correct++
			}
			switch {
			case asked && p.WantQuestions:
				tp++
			case asked && !p.WantQuestions:
				fp++
			case !asked && p.WantQuestions:
				fn++
			}
		}
		score := ThresholdScore{
			Threshold: t,
			Accuracy:  float64(correct) / float64(len(preds)),
		}
		if tp+fp > 0 {
			score.Precision = float64(tp) / float64(tp+fp)
		}
		if tp+fn > 0 {
			score.Recall = float64(tp) / float64(tp+fn)
		}
		out = append(out, score)
	}
	return out
}

// BestThreshold picks the most accurate threshold, breaking ties by closeness to
// production's AskAt so a noisy sweep does not wander for no gain.
func BestThreshold(scores []ThresholdScore) (ThresholdScore, bool) {
	if len(scores) == 0 {
		return ThresholdScore{}, false
	}
	best := scores[0]
	for _, s := range scores[1:] {
		switch {
		case s.Accuracy > best.Accuracy+1e-12:
			best = s
		case math.Abs(s.Accuracy-best.Accuracy) <= 1e-12 &&
			math.Abs(s.Threshold-0.6) < math.Abs(best.Threshold-0.6):
			best = s
		}
	}
	return best, true
}

// Report is the saved result of one benchmark run.
type Report struct {
	Prompt          assist.Prompt    `json:"prompt"`
	ModelRequested  string           `json:"model_requested"`
	ReportedModels  []string         `json:"reported_models,omitempty"`
	Split           string           `json:"split"`
	Repeat          int              `json:"repeat"`
	Summaries       Summaries        `json:"summaries"`
	Thresholds      []ThresholdScore `json:"threshold_sweep"`
	BestDevCut      *ThresholdScore  `json:"best_dev_threshold,omitempty"`
	StartedAt       string           `json:"started_at"`
	DurationSeconds float64          `json:"duration_seconds"`
	TotalCostUSD    float64          `json:"total_cost_usd"`
	Predictions     []Prediction     `json:"predictions"`
	// Cases is copied in so a saved result can be read without the case file.
	Cases []Case `json:"cases"`
}

// SortedModels returns model names in order, for a stable report.
func SortedModels(set map[string]bool) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	sort.Strings(out)
	return out
}
