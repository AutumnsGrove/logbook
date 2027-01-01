package weightbench

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/AutumnsGrove/nova/decide"

	"github.com/AutumnsGrove/logbook/internal/assist"
)

// CallTimeout is how long one decision call may take.
const CallTimeout = 15 * time.Second

// Options are the knobs of one benchmark run.
type Options struct {
	Model       string
	Prompt      assist.Prompt
	Split       string
	Repeat      int
	Concurrency int
}

type job struct {
	slot int
	c    Case
	run  int
}

// Run asks the decision model every selected case, Repeat times, and scores the answers.
// It stops at the first failed call rather than scoring a shorter set.
func Run(ctx context.Context, decider decide.Decider, cases []Case, opt Options) (Report, error) {
	if opt.Model == "" {
		return Report{}, errors.New("a model is required")
	}
	if err := opt.Prompt.Validate(); err != nil {
		return Report{}, fmt.Errorf("prompt: %w", err)
	}
	if opt.Repeat < 1 {
		return Report{}, errors.New("repeat must be at least 1")
	}
	if opt.Concurrency < 1 {
		return Report{}, errors.New("concurrency must be at least 1")
	}
	split := opt.Split
	if split == "" {
		split = SplitAll
	}
	selected, err := Select(cases, split)
	if err != nil {
		return Report{}, err
	}
	if len(selected) == 0 {
		return Report{}, fmt.Errorf("no cases in split %q", split)
	}

	started := time.Now().UTC()
	preds := make([]Prediction, len(selected)*opt.Repeat)
	jobs := make(chan job)
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg       sync.WaitGroup
		errMu    sync.Mutex
		firstErr error
	)
	fail := func(err error) {
		errMu.Lock()
		if firstErr == nil {
			firstErr = err
		}
		errMu.Unlock()
		cancel()
	}

	workers := min(opt.Concurrency, len(preds))
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				p, err := ask(runCtx, decider, opt.Model, opt.Prompt, j)
				if err != nil {
					fail(err)
					return
				}
				preds[j.slot] = p
			}
		}()
	}

	var sendErr bool
	for i, c := range selected {
		for r := 1; r <= opt.Repeat; r++ {
			select {
			case jobs <- job{slot: i*opt.Repeat + (r - 1), c: c, run: r}:
			case <-runCtx.Done():
				sendErr = true
			}
			if sendErr {
				break
			}
		}
		if sendErr {
			break
		}
	}
	close(jobs)
	wg.Wait()
	if firstErr != nil {
		return Report{}, firstErr
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}

	reported := make(map[string]bool)
	var totalCost float64
	for _, p := range preds {
		totalCost += p.CostUSD
		if p.ReportedModel != "" {
			reported[p.ReportedModel] = true
		}
	}
	report := Report{
		Prompt:          opt.Prompt,
		ModelRequested:  opt.Model,
		ReportedModels:  SortedModels(reported),
		Split:           split,
		Repeat:          opt.Repeat,
		Summaries:       SummarizeSplits(preds),
		Thresholds:      Thresholds(preds),
		StartedAt:       started.Format(time.RFC3339),
		DurationSeconds: time.Since(started).Seconds(),
		TotalCostUSD:    totalCost,
		Predictions:     preds,
		Cases:           selected,
	}
	// Only a run with dev cases may suggest a dev calibration cut. A holdout-only
	// run must not leak its sweep into a field named for dev.
	if devPreds := filterSplit(preds, SplitDev); len(devPreds) > 0 {
		if best, ok := BestThreshold(Thresholds(devPreds)); ok {
			report.BestDevCut = &best
		}
	}
	return report, nil
}

func ask(ctx context.Context, decider decide.Decider, model string, prompt assist.Prompt, j job) (Prediction, error) {
	callCtx, cancel := context.WithTimeout(ctx, CallTimeout)
	defer cancel()
	req := assist.BuildRead(model, prompt, j.c.Text, j.c.Day(), j.c.WeightExamples())
	res, err := decider.Decide(callCtx, req)
	if err != nil {
		return Prediction{}, fmt.Errorf("case %s run %d: %w", j.c.ID, j.run, err)
	}
	if res == nil {
		return Prediction{}, fmt.Errorf("case %s run %d: no response", j.c.ID, j.run)
	}
	askAnswer, okAsk := res.Answers["needs_questions"]
	weightAnswer, okWeight := res.Answers["weight"]
	if !okAsk || !okWeight {
		return Prediction{}, fmt.Errorf("case %s run %d: response is missing an answer", j.c.ID, j.run)
	}
	reading := assist.ParseReading(res)
	return Prediction{
		CaseID:         j.c.ID,
		Split:          j.c.Split,
		Run:            j.run,
		WantWeight:     j.c.Weight,
		Weight:         reading.Weight,
		WeightScore:    weightAnswer.Score,
		WantQuestions:  j.c.NeedsQuestions,
		NeedsQuestions: reading.NeedsQuestions,
		AskProbability: askAnswer.Noul,
		ReportedModel:  res.Model,
		CostUSD:        res.Usage.CostUSD,
	}, nil
}

func filterSplit(preds []Prediction, split string) []Prediction {
	var out []Prediction
	for _, p := range preds {
		if p.Split == split {
			out = append(out, p)
		}
	}
	return out
}
