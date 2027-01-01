package assist

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/AutumnsGrove/nova/decide"

	"github.com/AutumnsGrove/logbook/internal/store"
)

// Prompt is the wording sent to the decision model when reading a new to-do. It is data, so a
// benchmark can score candidate wordings against the same cases (docs/BENCH.md).
type Prompt struct {
	Name   string `json:"name"`
	Ask    string `json:"ask"`
	Weight string `json:"weight"`
	// Levels is light, medium and heavy, in that order: the scale the model scores on.
	Levels []string `json:"levels"`
}

// DefaultPrompt is the wording production uses. Its name matches its file in
// bench/weighting/prompts/, and a test keeps the two in step.
var DefaultPrompt = Prompt{
	Name: "v4",
	Ask: "Would one short follow-up question help before this is written down? Answer true when the task " +
		"is vague about what to do or where to start (for example \"renew the passport\" or \"get fit\"), or " +
		"when it is a big multi-step job that needs a plan (a wedding, a house move, clearing out a loft) even " +
		"if the wording sounds concrete. Answer false for a clear, single task or errand, even if it is " +
		"important or takes some effort.",
	Weight: "How heavy is the newest to-do? Pick the level that fits best. If the state lists weights this " +
		"person chose for earlier to-dos, copy the level they used for similar tasks; that overrides your " +
		"first instinct. Light is for quick or easy things: a small errand, a quick message, a five-minute " +
		"chore. Medium takes real effort (cleaning, fixing, writing), or has a date that matters a little, " +
		"but nothing costly rides on it. Heavy is urgent, costly to miss, or a big multi-step job, even when " +
		"it is a single concrete task. A vague task is not heavy just because it is vague.",
	Levels: []string{
		"light: quick or easy, like a small errand, a quick message or a five-minute chore, and nothing happens if it waits",
		"medium: takes real effort like cleaning, fixing or writing, or has a date that matters a little, but is not urgent or costly to miss",
		"heavy: urgent, costly to miss, or a big multi-step job, even when it is one concrete task",
	},
}

// Validate refuses a prompt the decision API cannot use.
func (p Prompt) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("a prompt needs a name")
	}
	if strings.TrimSpace(p.Ask) == "" {
		return errors.New("a prompt needs ask instructions")
	}
	if strings.TrimSpace(p.Weight) == "" {
		return errors.New("a prompt needs weight instructions")
	}
	if len(p.Levels) != 3 {
		return fmt.Errorf("a prompt needs three weight levels, got %d", len(p.Levels))
	}
	for i, level := range p.Levels {
		if strings.TrimSpace(level) == "" {
			return fmt.Errorf("weight level %d is empty", i+1)
		}
	}
	return nil
}

// AskAt is the probability above which the person is asked. Leaning high keeps plain errands
// from being nagged about.
const AskAt = 0.6

var weightNames = []string{"light", "medium", "heavy"}

// BuildRead makes the decision request for one new to-do under a prompt.
func BuildRead(model string, p Prompt, text string, day time.Time, examples []store.WeightExample) decide.Request {
	state := fmt.Sprintf("Today is %s %s. A person is adding this to their own to-do list:\n%s",
		day.Weekday(), day.Format("2006-01-02"), strings.TrimSpace(text))
	if len(examples) > 0 {
		state += "\n\nWeights this person chose for earlier to-dos:"
		for _, e := range examples {
			state += fmt.Sprintf("\n- %q: %s", e.Title, weightNames[min(max(e.Weight, 1), 3)-1])
		}
	}
	return decide.Request{
		Model: model,
		State: state,
		Questions: map[string]decide.Question{
			"needs_questions": {Kind: decide.KindNoul, Instructions: p.Ask},
			"weight": {
				Kind:         decide.KindScore,
				Instructions: p.Weight,
				Levels:       slices.Clone(p.Levels),
			},
		},
	}
}

// ParseReading turns the model's answers into the app's reading.
func ParseReading(res *decide.Response) Reading {
	return Reading{
		NeedsQuestions: res.Answers["needs_questions"].Noul >= AskAt,
		Weight:         1 + int(res.Answers["weight"].Score+0.5),
	}
}
