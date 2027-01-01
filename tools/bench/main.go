// Command bench scores a weighting prompt against the made-up cases in
// bench/weighting/cases.json. It calls the real decision model through Nova, so it
// needs LOGBOOK_MODEL_KEY in the environment or in .env, and it is never part of CI.
// The loop is in docs/BENCH.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	decisions "github.com/AutumnsGrove/nova/decide/openrouter"

	"github.com/AutumnsGrove/logbook/internal/assist"
	"github.com/AutumnsGrove/logbook/internal/config"
	"github.com/AutumnsGrove/logbook/internal/weightbench"
)

type flags struct {
	cases       string
	prompt      string
	printPrompt bool
	split       string
	repeat      int
	concurrency int
	model       string
	envFile     string
	out         string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	var f flags
	fs.StringVar(&f.cases, "cases", filepath.Join("bench", "weighting", "cases.json"), "case file")
	fs.StringVar(&f.prompt, "prompt", "", "candidate prompt JSON; empty uses the production prompt")
	fs.BoolVar(&f.printPrompt, "print-prompt", false, "print the selected prompt JSON and exit")
	fs.StringVar(&f.split, "split", weightbench.SplitAll, "all, dev or holdout")
	fs.IntVar(&f.repeat, "repeat", 3, "how many times to ask each case")
	fs.IntVar(&f.concurrency, "concurrency", 4, "calls in flight at once")
	fs.StringVar(&f.model, "model", "", "decision model id; default is LOGBOOK_DECISION_MODEL or typesafe/jev-1.16")
	fs.StringVar(&f.envFile, "env", ".env", "file to read LOGBOOK_MODEL_* from when the environment is empty")
	fs.StringVar(&f.out, "out", "", "write the full result JSON here")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	getenv := os.Getenv
	if _, err := os.Stat(f.envFile); err == nil {
		getenv, err = config.WithFile(os.Getenv, f.envFile)
		if err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read settings file: %w", err)
	}

	prompt := assist.DefaultPrompt
	if f.prompt != "" {
		var err error
		if prompt, err = loadPrompt(f.prompt); err != nil {
			return err
		}
	}
	if err := prompt.Validate(); err != nil {
		return fmt.Errorf("prompt: %w", err)
	}
	if f.printPrompt {
		data, err := json.MarshalIndent(prompt, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	if cfg.ModelKey == "" {
		return errors.New("LOGBOOK_MODEL_KEY is not set in the environment or " + f.envFile)
	}
	model := f.model
	if model == "" {
		model = cfg.DecisionModel
	}
	if f.repeat < 1 {
		return errors.New("repeat must be at least 1")
	}
	if f.concurrency < 1 {
		return errors.New("concurrency must be at least 1")
	}

	cases, err := weightbench.Load(f.cases)
	if err != nil {
		return err
	}
	decider := decisions.New(decisions.Config{APIKey: cfg.ModelKey, BaseURL: cfg.ModelBaseURL, ZDR: cfg.ModelZDR})
	report, err := weightbench.Run(context.Background(), decider, cases, weightbench.Options{
		Model: model, Prompt: prompt, Split: f.split, Repeat: f.repeat, Concurrency: f.concurrency,
	})
	if err != nil {
		return err
	}
	printReport(report)
	if f.out != "" {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		if dir := filepath.Dir(f.out); dir != "." {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return fmt.Errorf("make result folder: %w", err)
			}
		}
		if err := os.WriteFile(f.out, append(data, '\n'), 0o600); err != nil {
			return fmt.Errorf("write result: %w", err)
		}
		fmt.Printf("saved %s\n", f.out)
	}
	return nil
}

func loadPrompt(path string) (assist.Prompt, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return assist.Prompt{}, fmt.Errorf("read prompt: %w", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var p assist.Prompt
	if err := dec.Decode(&p); err != nil {
		return assist.Prompt{}, fmt.Errorf("parse prompt %s: %w", path, err)
	}
	return p, nil
}

// loadConfig reads the model settings through the app's own config code, so the
// bench enforces the same rules, including refusing a plain http model address
// that would send the key in the clear.
func loadConfig(getenv func(string) string) (config.Config, error) {
	return config.From(func(name string) string {
		if name == "LOGBOOK_DECISION_MODEL" || strings.HasPrefix(name, "LOGBOOK_MODEL_") {
			return getenv(name)
		}
		return ""
	})
}

func printReport(r weightbench.Report) {
	fmt.Printf("prompt %s  model %s", r.Prompt.Name, r.ModelRequested)
	if len(r.ReportedModels) > 0 {
		fmt.Printf(" (answered by %s)", strings.Join(r.ReportedModels, ", "))
	}
	fmt.Printf("  cases %d x %d  cost $%.5f  %.1fs\n",
		len(r.Cases), r.Repeat, r.TotalCostUSD, r.DurationSeconds)
	printSummary("all", r.Summaries.All)
	if r.Summaries.Dev != nil {
		printSummary("dev", *r.Summaries.Dev)
	}
	if r.Summaries.Holdout != nil {
		printSummary("holdout", *r.Summaries.Holdout)
	}
	if r.BestDevCut != nil {
		fmt.Printf("best cut on dev: %.2f -> ask accuracy %.1f%% (precision %.2f, recall %.2f)\n",
			r.BestDevCut.Threshold, r.BestDevCut.Accuracy*100, r.BestDevCut.Precision, r.BestDevCut.Recall)
	}
	printFailures(r)
}

func printSummary(label string, s weightbench.Summary) {
	fmt.Printf("%-7s weight %5.1f%%  MAE %.2f  severe %4.1f%%  ask %5.1f%%  P %.2f  R %.2f  brier %.3f  stable %.0f%%/%.0f%%\n",
		label, s.WeightAccuracy*100, s.WeightMAE, s.WeightSevereRate*100,
		s.NeedsQuestionsAccuracy*100, s.NeedsPrecision, s.NeedsRecall, s.NeedsBrier,
		s.WeightStability*100, s.NeedsStability*100)
}

func printFailures(r weightbench.Report) {
	byCase := make(map[string][]weightbench.Prediction)
	for _, p := range r.Predictions {
		byCase[p.CaseID] = append(byCase[p.CaseID], p)
	}
	var lines []string
	var failed int
	for _, c := range r.Cases {
		preds := byCase[c.ID]
		ok := true
		weights := make([]string, 0, len(preds))
		asks := make([]string, 0, len(preds))
		for _, p := range preds {
			if p.Weight != p.WantWeight || p.NeedsQuestions != p.WantQuestions {
				ok = false
			}
			weights = append(weights, strconv.Itoa(p.Weight))
			asks = append(asks, fmt.Sprintf("%.2f", p.AskProbability))
		}
		if ok {
			continue
		}
		failed++
		lines = append(lines, fmt.Sprintf("  - [%s] %s: want %d/%t, got weight [%s] ask p [%s]  (%s)",
			c.Split, c.Text, c.Weight, c.NeedsQuestions,
			strings.Join(weights, " "), strings.Join(asks, " "), c.Because))
	}
	if failed == 0 {
		fmt.Println("failures: none")
		return
	}
	fmt.Printf("failures (%d of %d cases differ at least once):\n", failed, len(r.Cases))
	for _, line := range lines {
		fmt.Println(line)
	}
}
