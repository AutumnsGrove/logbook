// Package weightbench scores a weighting prompt against a fixed set of made-up to-dos.
// It is the bench behind docs/BENCH.md: deterministic scoring, with the live model call
// supplied by the caller so the tests never touch the network.
package weightbench

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AutumnsGrove/logbook/internal/store"
)

// Splits. Holdout is scored the same way as dev but only trusted at the end, so a prompt
// is not tuned into fitting the cases it was edited against.
const (
	SplitDev     = "dev"
	SplitHoldout = "holdout"
	SplitAll     = "all"
)

// Example is one weight a person chose by hand for an earlier to-do.
type Example struct {
	Title  string `json:"title"`
	Weight int    `json:"weight"`
}

// Case is one made-up to-do with the answer a careful person would give.
type Case struct {
	ID             string    `json:"id"`
	Split          string    `json:"split"`
	Today          string    `json:"today"`
	Text           string    `json:"text"`
	Weight         int       `json:"weight"`
	NeedsQuestions bool      `json:"needs_questions"`
	Because        string    `json:"because"`
	Examples       []Example `json:"examples,omitempty"`
}

// Load reads and validates a case file.
func Load(path string) ([]Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read cases: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var cases []Case
	if err := dec.Decode(&cases); err != nil {
		return nil, fmt.Errorf("parse cases: %w", err)
	}
	if len(cases) == 0 {
		return nil, errors.New("the case file is empty")
	}
	seen := make(map[string]bool, len(cases))
	for i := range cases {
		c := &cases[i]
		if err := c.Validate(); err != nil {
			return nil, fmt.Errorf("case %d (%s): %w", i+1, c.ID, err)
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("case id %q is used twice", c.ID)
		}
		seen[c.ID] = true
	}
	return cases, nil
}

// Validate checks one case before it can be scored.
func (c Case) Validate() error {
	if strings.TrimSpace(c.ID) == "" {
		return errors.New("needs an id")
	}
	if c.Split != SplitDev && c.Split != SplitHoldout {
		return fmt.Errorf("split must be %q or %q, got %q", SplitDev, SplitHoldout, c.Split)
	}
	day, err := time.Parse("2006-01-02", c.Today)
	if err != nil || day.Format("2006-01-02") != c.Today {
		return fmt.Errorf("today %q is not a YYYY-MM-DD day", c.Today)
	}
	if strings.TrimSpace(c.Text) == "" || !utf8.ValidString(c.Text) || utf8.RuneCountInString(c.Text) > 500 {
		return errors.New("text must be 1 to 500 characters")
	}
	if c.Weight < 1 || c.Weight > 3 {
		return fmt.Errorf("weight must be 1, 2 or 3, got %d", c.Weight)
	}
	if strings.TrimSpace(c.Because) == "" {
		return errors.New("needs a reason, so the label can be argued with")
	}
	for i, e := range c.Examples {
		if strings.TrimSpace(e.Title) == "" {
			return fmt.Errorf("example %d has no title", i+1)
		}
		if e.Weight < 1 || e.Weight > 3 {
			return fmt.Errorf("example %d has weight %d outside 1 to 3", i+1, e.Weight)
		}
	}
	return nil
}

// Day is the case's calendar day.
func (c Case) Day() time.Time {
	day, _ := time.Parse("2006-01-02", c.Today)
	return day
}

// WeightExamples maps the case's examples to what the store returns.
func (c Case) WeightExamples() []store.WeightExample {
	if len(c.Examples) == 0 {
		return nil
	}
	out := make([]store.WeightExample, len(c.Examples))
	for i, e := range c.Examples {
		out[i] = store.WeightExample{Title: e.Title, Weight: e.Weight}
	}
	return out
}

// Select keeps the cases for one split: dev, holdout, or all.
func Select(cases []Case, split string) ([]Case, error) {
	if split == "" || split == SplitAll {
		return cases, nil
	}
	if split != SplitDev && split != SplitHoldout {
		return nil, fmt.Errorf("split must be %q, %q or %q, got %q", SplitAll, SplitDev, SplitHoldout, split)
	}
	var out []Case
	for _, c := range cases {
		if c.Split == split {
			out = append(out, c)
		}
	}
	return out, nil
}
