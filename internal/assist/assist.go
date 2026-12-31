// Package assist is the model-backed helper behind adding a to-do. It judges how heavy a thing is
// and whether a question would help (decisions 32 and 33), and runs the short interview that
// arranges a person's own words (decision 23).
//
// It only answers. Nothing here writes a to-do (decision 27), and the browser falls back to its own
// rules whenever this returns an error (decision 30).
package assist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/AutumnsGrove/nova/decide"
	decisions "github.com/AutumnsGrove/nova/decide/openrouter"
	"github.com/AutumnsGrove/nova/message"
	"github.com/AutumnsGrove/nova/provider"
	"github.com/AutumnsGrove/nova/provider/openrouter"

	"github.com/AutumnsGrove/logbook/internal/store"
)

var (
	// ErrNotConfigured means this install has no model key.
	ErrNotConfigured = errors.New("no model is set up")
	// ErrOff means the person switched the helper off in settings.
	ErrOff = errors.New("the model is switched off")
	// ErrPaused means this month's cap is spent (decision 29).
	ErrPaused = errors.New("this month's model budget is used up")
	// ErrModel means the model did not answer usefully.
	ErrModel = errors.New("the model did not answer")
)

const (
	maxWords     = 500
	maxTurns     = 12
	maxQuestions = 3
	maxExamples  = 8

	decideTimeout = 6 * time.Second
	// Under the server's write timeout, so a slow model still gets a proper answer.
	chatTimeout = 20 * time.Second

	// Used only when a reply reports tokens and no price, so the cap is never blind.
	unpricedPerToken = 5.0 / 1e6

	// The most one call is expected to cost. It is held against the cap while the call is out, so
	// several at once cannot all slip under it.
	decisionHold = 0.0005
	chatHold     = 0.005
)

// Store is what the helper needs from the database.
type Store interface {
	Settings(ctx context.Context) (store.Settings, error)
	RecordModelCall(ctx context.Context, c store.ModelCall) error
	ModelSpend(ctx context.Context, since time.Time) (float64, error)
	WeightExamples(ctx context.Context, limit int) ([]store.WeightExample, error)
}

// Config is one install's own model access.
type Config struct {
	Key           string
	BaseURL       string
	DecisionModel string
	ChatModel     string
	CapUSD        float64
	// ZDR asks only for providers that keep nothing.
	ZDR   bool
	Store Store
}

// Assistant talks to the models. A nil one is an install without a key.
type Assistant struct {
	cfg     Config
	decider decide.Decider
	chat    provider.Provider

	mu   sync.Mutex
	held float64
}

// New builds the helper.
func New(cfg Config) *Assistant {
	return &Assistant{
		cfg:     cfg,
		decider: decisions.New(decisions.Config{APIKey: cfg.Key, BaseURL: cfg.BaseURL, ZDR: cfg.ZDR}),
		chat: openrouter.New(openrouter.Config{
			APIKey: cfg.Key, BaseURL: cfg.BaseURL, ZDR: cfg.ZDR,
			Referer: "https://github.com/AutumnsGrove/logbook", Title: "Logbook",
		}),
	}
}

// Status is what settings shows about the helper.
type Status struct {
	Configured    bool    `json:"configured"`
	On            bool    `json:"on"`
	Paused        bool    `json:"paused"`
	SpentUSD      float64 `json:"spent_usd"`
	CapUSD        float64 `json:"cap_usd"`
	ChatModel     string  `json:"chat_model,omitempty"`
	DecisionModel string  `json:"decision_model,omitempty"`
}

// Months are counted in UTC, as the provider counts them.
func monthStart(now time.Time) time.Time {
	y, m, _ := now.UTC().Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
}

// Status says whether the helper is set up, on and within its budget.
func (a *Assistant) Status(ctx context.Context) (Status, error) {
	if a == nil {
		return Status{}, nil
	}
	settings, err := a.cfg.Store.Settings(ctx)
	if err != nil {
		return Status{}, err
	}
	spent, err := a.cfg.Store.ModelSpend(ctx, monthStart(time.Now()))
	if err != nil {
		return Status{}, err
	}
	return Status{
		Configured: true, On: settings.UseModel, Paused: spent >= a.cfg.CapUSD,
		SpentUSD: spent, CapUSD: a.cfg.CapUSD,
		ChatModel: a.cfg.ChatModel, DecisionModel: a.cfg.DecisionModel,
	}, nil
}

// reserve refuses before anything is sent, and otherwise holds the call's likely cost against the
// cap until release is called, which is after the real cost has been recorded.
func (a *Assistant) reserve(ctx context.Context, cost float64) (release func(), err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s, err := a.Status(ctx)
	switch {
	case err != nil:
		return nil, err
	case !s.Configured:
		return nil, ErrNotConfigured
	case !s.On:
		return nil, ErrOff
	case s.SpentUSD+a.held >= s.CapUSD:
		return nil, ErrPaused
	}
	a.held += cost
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.held = max(a.held-cost, 0)
	}, nil
}

func (a *Assistant) record(ctx context.Context, purpose, model string, u provider.Usage) {
	cost := u.CostUSD
	if cost == 0 && u.CostSource == "" {
		cost = float64(u.PromptTokens+u.CompletionTokens) * unpricedPerToken
	}
	// The money is spent even if the person has already gone.
	err := a.cfg.Store.RecordModelCall(context.WithoutCancel(ctx), store.ModelCall{
		Purpose: purpose, Model: model, CostUSD: cost,
		PromptTokens: u.PromptTokens, CompletionTokens: u.CompletionTokens,
	})
	if err != nil {
		slog.Error("record model call", "err", err)
	}
}

func checkInput(today, text string) (time.Time, error) {
	day, err := time.Parse("2006-01-02", today)
	if err != nil {
		return time.Time{}, store.Invalid("Say which day it is, as YYYY-MM-DD.")
	}
	if strings.TrimSpace(text) == "" || len([]rune(text)) > maxWords {
		return time.Time{}, store.Invalid("Write up to 500 characters.")
	}
	return day, nil
}

// Reading is what the decision model made of a new to-do.
type Reading struct {
	NeedsQuestions bool `json:"needs_questions"`
	// Weight is 1 light, 2 medium, 3 heavy.
	Weight int `json:"weight"`
}

var levels = []string{
	"light: quick or easy, and nothing happens if it waits",
	"medium: takes some effort, or has a date that matters a little",
	"heavy: urgent, costly to miss, or a big job",
}

// Above this the person is asked. Leaning high keeps plain errands from being nagged about.
const askAt = 0.6

// Read judges one new to-do.
func (a *Assistant) Read(ctx context.Context, text, today string) (Reading, error) {
	if a == nil {
		return Reading{}, ErrNotConfigured
	}
	day, err := checkInput(today, text)
	if err != nil {
		return Reading{}, err
	}
	release, refused := a.reserve(ctx, decisionHold)
	if refused != nil {
		return Reading{}, refused
	}
	defer release()
	examples, err := a.cfg.Store.WeightExamples(ctx, maxExamples)
	if err != nil {
		return Reading{}, err
	}
	state := fmt.Sprintf("Today is %s %s. A person is adding this to their own to-do list:\n%s",
		day.Weekday(), today, strings.TrimSpace(text))
	if len(examples) > 0 {
		state += "\n\nWeights this person chose for earlier to-dos:"
		for _, e := range examples {
			state += fmt.Sprintf("\n- %q: %s", e.Title, strings.SplitN(levels[min(e.Weight, 3)-1], ":", 2)[0])
		}
	}
	ctx, cancel := context.WithTimeout(ctx, decideTimeout)
	defer cancel()
	res, err := a.decider.Decide(ctx, decide.Request{
		Model: a.cfg.DecisionModel,
		State: state,
		Questions: map[string]decide.Question{
			"needs_questions": {
				Kind: decide.KindNoul,
				Instructions: "Is the newest to-do so vague or big that one short follow-up question would help " +
					"before writing it down? A plain, concrete errand needs none.",
			},
			"weight": {
				Kind:         decide.KindScore,
				Instructions: "How heavy is the newest to-do? Follow the person's own choices for similar things.",
				Levels:       levels,
			},
		},
	})
	if res != nil {
		a.record(ctx, "read", a.cfg.DecisionModel, res.Usage)
	}
	if err != nil {
		slog.Warn("decision model", "err", err)
		return Reading{}, ErrModel
	}
	return Reading{
		NeedsQuestions: res.Answers["needs_questions"].Noul >= askAt,
		Weight:         1 + int(res.Answers["weight"].Score+0.5),
	}, nil
}

// Turn is one line of the interview: "you" is the person, "app" is Logbook.
type Turn struct {
	Who  string `json:"who"`
	Text string `json:"text"`
}

// Draft is the to-do as arranged so far, and the next question if there is one.
type Draft struct {
	Question  string `json:"question"`
	Title     string `json:"title"`
	DueOn     string `json:"due_on,omitempty"`
	FirstStep string `json:"first_step,omitempty"`
	Notes     string `json:"notes,omitempty"`
}

const system = `You help one person turn their own words into one to-do. You never do the task and you never add ideas.
Reply with one JSON object and nothing else, with these string fields:
"question": one short, plain follow-up question, or "" when you have enough. Ask about one thing at a time: when it is due, or what has to happen first.
"title": a short title made from the person's own words.
"due_on": the date as YYYY-MM-DD if they gave one, else "".
"first_step": what they said has to happen first, in their words, else "".
"notes": anything else worth keeping, in their words, else "".
Never invent a date, a step or a detail. No em dashes and no emoji.`

var draftSchema = map[string]any{
	"type": "json_schema",
	"json_schema": map[string]any{
		"name":   "draft",
		"strict": true,
		"schema": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"question", "title", "due_on", "first_step", "notes"},
			"properties": map[string]any{
				"question":   map[string]any{"type": "string"},
				"title":      map[string]any{"type": "string"},
				"due_on":     map[string]any{"type": "string"},
				"first_step": map[string]any{"type": "string"},
				"notes":      map[string]any{"type": "string"},
			},
		},
	},
}

// calendar spells out the coming days, because small models are poor at counting them.
func calendar(day time.Time) string {
	var b strings.Builder
	b.WriteString("The coming days, for reading dates:\n")
	for i := 1; i <= 14; i++ {
		d := day.AddDate(0, 0, i)
		fmt.Fprintf(&b, "%s %s\n", d.Weekday(), d.Format("2006-01-02"))
	}
	return b.String()
}

// Interview takes the talk so far and returns the draft and the next question.
func (a *Assistant) Interview(ctx context.Context, today string, turns []Turn) (Draft, error) {
	if a == nil {
		return Draft{}, ErrNotConfigured
	}
	if len(turns) == 0 || len(turns) > maxTurns || turns[0].Who != "you" {
		return Draft{}, store.Invalid("Start with what you want to get done.")
	}
	var talk, own strings.Builder
	var day time.Time
	asked := 0
	for _, t := range turns {
		if t.Who != "you" && t.Who != "app" {
			return Draft{}, store.Invalid("Each line is yours or Logbook's.")
		}
		var err error
		if day, err = checkInput(today, t.Text); err != nil {
			return Draft{}, err
		}
		line := strings.Join(strings.Fields(t.Text), " ")
		if t.Who == "app" {
			asked++
			fmt.Fprintf(&talk, "Logbook: %s\n", line)
			continue
		}
		fmt.Fprintf(&talk, "Person: %s\n", line)
		// One reply to a line, so where each ends is still known.
		own.WriteString(line + "\n")
	}
	release, refused := a.reserve(ctx, chatHold)
	if refused != nil {
		return Draft{}, refused
	}
	defer release()
	prompt := fmt.Sprintf("Today is %s %s.\n%s\n%s", day.Weekday(), today, calendar(day), talk.String())
	if asked >= maxQuestions {
		prompt += "\nYou have asked enough. Leave \"question\" empty."
	}
	ctx, cancel := context.WithTimeout(ctx, chatTimeout)
	defer cancel()
	res, err := a.chat.Stream(ctx, provider.Request{
		Model: a.cfg.ChatModel,
		Messages: []message.Message{
			{Role: message.RoleSystem, Content: system},
			{Role: message.RoleUser, Content: prompt},
		},
		// Room for a model that thinks first: too little and it answers with nothing.
		MaxTokens:       1500,
		ReasoningEffort: "low",
		ProviderOptions: map[string]any{"response_format": draftSchema},
	}, nil)
	if res != nil {
		a.record(ctx, "interview", a.cfg.ChatModel, res.Usage)
	}
	if err != nil {
		slog.Warn("chat model", "err", err)
		return Draft{}, ErrModel
	}
	d, err := parse(res.Message.Content)
	if err != nil {
		slog.Warn("chat model reply", "err", err)
		return Draft{}, ErrModel
	}
	return clean(d, turns[0].Text, own.String(), asked), nil
}

// parse finds the object in a reply, which some models wrap in a code fence.
func parse(reply string) (Draft, error) {
	from, to := strings.Index(reply, "{"), strings.LastIndex(reply, "}")
	if from < 0 || to < from {
		return Draft{}, errors.New("no JSON object")
	}
	var d Draft
	if err := json.Unmarshal([]byte(reply[from:to+1]), &d); err != nil {
		return Draft{}, err
	}
	return d, nil
}

// dated finds words that can name a day. Without one, a date from the model is invented. A bare
// number is not one, and "may" only counts where it reads as the month.
var dated = regexp.MustCompile(`(?im:` +
	`\b(today|tonight|tomorrow|day|days|week|weeks|weekend|fortnight|month|months|year)\b|` +
	`\b(mon|tues|wednes|thurs|fri|satur|sun)day\b|` +
	`\b(january|february|march|april|june|july|august|september|october|november|december)\b|` +
	`\b(jan|feb|mar|apr|jun|jul|aug|sep|sept|oct|nov|dec)\b|` +
	`\b\d{1,2}(st|nd|rd|th)\b|\b\d{4}-\d{2}-\d{2}\b|\b\d{1,2}/\d{1,2}\b|` +
	`\b(in|by|before|until|of|next|due|from|on|early|late|mid)[ -]may\b|` +
	`\bmay (\d{1,2}|\d{4})\b|\b\d{1,2} may\b|` +
	// Capitalized here, so "this may be a mess" is still not a month.
	`\bthis (?-i:May)\b|` +
	// A bare day of the month, only where the phrase ends: "on 2 shelves" is a count.
	`\b(by|on|before|until) (the )?\d{1,2}[ \t]*($|[.,;!?)]))`)

// clean holds a model's draft to the rules, since a prompt is only a request.
func clean(d Draft, first, own string, asked int) Draft {
	line := func(s string, limit int) string {
		r := []rune(strings.Join(strings.Fields(s), " "))
		return strings.TrimSpace(string(r[:min(len(r), limit)]))
	}
	said := words(own)
	ownWords := func(s string) string {
		if !mostlySaid(s, said) {
			return ""
		}
		return s
	}
	d.Question = line(d.Question, 160)
	if asked >= maxQuestions {
		d.Question = ""
	}
	if d.Title = ownWords(line(d.Title, 500)); d.Title == "" {
		d.Title = line(first, 500)
	}
	d.Title = sentence(d.Title)
	d.FirstStep = ownWords(line(d.FirstStep, 500))
	d.Notes = ownWords(line(d.Notes, 2000))
	if _, err := time.Parse("2006-01-02", d.DueOn); err != nil || !dated.MatchString(own) {
		d.DueOn = ""
	}
	return d
}

func sentence(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// mostlySaid reports whether at least two in three of the longer words came from the person. A
// shared start counts, so "tins" matches "tin" and "painting" matches "paint".
func mostlySaid(text string, said []string) bool {
	total, found := 0, 0
	for _, w := range words(text) {
		if len([]rune(w)) < 4 {
			continue
		}
		total++
		for _, s := range said {
			if s == w || (len([]rune(s)) >= 3 && (strings.HasPrefix(w, s) || strings.HasPrefix(s, w))) {
				found++
				break
			}
		}
	}
	return total == 0 || found*3 >= total*2
}
