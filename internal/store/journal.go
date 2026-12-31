package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"
	_ "time/tzdata" // the box's image has no zone files, and reminders need the phone's zone
)

// Mood is one optional check-in, 1 to 5 in half steps.
type Mood struct {
	ID        string    `json:"id"`
	Day       string    `json:"day"`
	Value     float64   `json:"value"`
	CreatedAt time.Time `json:"created_at"`
}

// AddMood records how the person felt.
func (s *Store) AddMood(ctx context.Context, day string, value float64) (Mood, error) {
	day, err := CleanDay(day, time.Now())
	if err != nil {
		return Mood{}, err
	}
	halves := value * 2
	if halves != math.Trunc(halves) || halves < 2 || halves > 10 {
		return Mood{}, Invalid("A mood is 1 to 5, in half steps.")
	}
	id, err := newID()
	if err != nil {
		return Mood{}, err
	}
	m := Mood{ID: id, Day: day, Value: value, CreatedAt: time.Now().UTC()}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO moods (id, day, halves, origin, created_at) VALUES (?, ?, ?, ?, ?)",
		m.ID, m.Day, int(halves), s.origin, m.CreatedAt.Format(stamp)); err != nil {
		return Mood{}, fmt.Errorf("add mood: %w", err)
	}
	return m, nil
}

// Moods lists the check-ins from one day to another, both included, oldest first.
func (s *Store) Moods(ctx context.Context, from, to string) ([]Mood, error) {
	for _, day := range []string{from, to} {
		if _, err := time.Parse(dayForm, day); err != nil {
			return nil, Invalid("Say which days, as YYYY-MM-DD.")
		}
	}
	out := []Mood{}
	err := s.each(ctx, func(row *sql.Rows) error {
		var m Mood
		var halves int
		var created string
		if err := row.Scan(&m.ID, &m.Day, &halves, &created); err != nil {
			return err
		}
		at, err := time.Parse(stamp, created)
		if err != nil {
			return err
		}
		m.Value, m.CreatedAt = float64(halves)/2, at
		out = append(out, m)
		return nil
	}, "SELECT id, day, halves, created_at FROM moods WHERE day BETWEEN ? AND ? ORDER BY created_at, id", from, to)
	if err != nil {
		return nil, fmt.Errorf("list moods: %w", err)
	}
	return out, nil
}

// Checkin is the line a person kept about a month.
type Checkin struct {
	Month   string     `json:"month"`
	Note    string     `json:"note"`
	SavedAt *time.Time `json:"saved_at,omitempty"`
}

func cleanMonth(month string) error {
	if at, err := time.Parse("2006-01", month); err != nil || at.Format("2006-01") != month {
		return Invalid("Say which month, as YYYY-MM.")
	}
	return nil
}

// Checkin reads a month's line. A month with none is not an error.
func (s *Store) Checkin(ctx context.Context, month string) (Checkin, error) {
	if err := cleanMonth(month); err != nil {
		return Checkin{}, err
	}
	c := Checkin{Month: month}
	var saved string
	err := s.read.QueryRowContext(ctx, "SELECT note, updated_at FROM checkins WHERE month = ?", month).Scan(&c.Note, &saved)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return Checkin{}, fmt.Errorf("read check-in: %w", err)
	}
	at, err := time.Parse(stamp, saved)
	if err != nil {
		return Checkin{}, fmt.Errorf("read check-in time: %w", err)
	}
	c.SavedAt = &at
	return c, nil
}

// SaveCheckin keeps a month's line, replacing an earlier one.
func (s *Store) SaveCheckin(ctx context.Context, month, note string) (Checkin, error) {
	if err := cleanMonth(month); err != nil {
		return Checkin{}, err
	}
	note, err := cleanText(note)
	if err != nil {
		return Checkin{}, err
	}
	now := time.Now().UTC().Format(stamp)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO checkins (month, note, origin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT (month) DO UPDATE SET note = excluded.note, updated_at = excluded.updated_at`,
		month, note, s.origin, now, now); err != nil {
		return Checkin{}, fmt.Errorf("save check-in: %w", err)
	}
	return s.Checkin(ctx, month)
}

// Settings are one install's choices, shared by every device that opens it.
type Settings struct {
	Appearance     string   `json:"appearance"`
	Accent         string   `json:"accent"`
	SuggestWeights bool     `json:"suggest_weights"`
	MoodOnOpen     bool     `json:"mood_on_open"`
	Reminders      bool     `json:"reminders"`
	QuietFrom      string   `json:"quiet_from"`
	QuietTo        string   `json:"quiet_to"`
	Timezone       string   `json:"timezone"`
	Widgets        []string `json:"widgets"`
	// UseModel lets a configured model help. Off means the rules on the device only.
	UseModel bool `json:"use_model"`
}

var (
	appearances = []string{"light", "dark", "auto"}
	accents     = []string{"ink", "indigo", "violet", "teal", "coral", "amber"}
	// widgetNames are the dashboard's parts, in their first order (mockups dashboard.html).
	widgetNames = []string{"pinned", "week", "first", "today", "again", "suggestion", "goal", "checkin", "mood"}
)

func defaultSettings() Settings {
	return Settings{
		Appearance: "auto", Accent: "ink", SuggestWeights: true, MoodOnOpen: true, UseModel: true,
		QuietFrom: "22:00", QuietTo: "08:00", Timezone: "UTC",
		Widgets: []string{"pinned", "week", "first", "today", "again", "suggestion", "goal", "checkin"},
	}
}

func (v Settings) check() error {
	if !slices.Contains(appearances, v.Appearance) {
		return Invalid("Appearance is light, dark or auto.")
	}
	if !slices.Contains(accents, v.Accent) {
		return Invalid("Pick one of the accent colors.")
	}
	for _, clock := range []string{v.QuietFrom, v.QuietTo} {
		if at, err := time.Parse("15:04", clock); err != nil || at.Format("15:04") != clock {
			return Invalid("Quiet hours are times such as 22:00.")
		}
	}
	// "Local" means the server's zone, which says nothing about the phone.
	if _, err := time.LoadLocation(v.Timezone); err != nil || v.Timezone == "" || v.Timezone == "Local" {
		return Invalid("That time zone is not known.")
	}
	seen := map[string]bool{}
	for _, w := range v.Widgets {
		if !slices.Contains(widgetNames, w) || seen[w] {
			return Invalid("Each widget can be on the dashboard once.")
		}
		seen[w] = true
	}
	return nil
}

// Settings reads the choices, with the defaults for anything never set.
func (s *Store) Settings(ctx context.Context) (Settings, error) {
	v := defaultSettings()
	var raw string
	err := s.read.QueryRowContext(ctx, "SELECT value FROM meta WHERE key = 'settings'").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	return v, nil
}

// SaveSettings replaces the choices.
func (s *Store) SaveSettings(ctx context.Context, v Settings) (Settings, error) {
	if v.Widgets == nil {
		v.Widgets = []string{}
	}
	if err := v.check(); err != nil {
		return Settings{}, err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return Settings{}, fmt.Errorf("write settings: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO meta (key, value) VALUES ('settings', ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, string(raw)); err != nil {
		return Settings{}, fmt.Errorf("save settings: %w", err)
	}
	return v, nil
}

// LastNudge is the day the last daily notification went out, or empty.
func (s *Store) LastNudge(ctx context.Context) (string, error) {
	var day string
	err := s.read.QueryRowContext(ctx, "SELECT value FROM meta WHERE key = 'nudged_day'").Scan(&day)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("read the last notification day: %w", err)
	}
	return day, nil
}

// MarkNudge records that a day has had its notification.
func (s *Store) MarkNudge(ctx context.Context, day string) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO meta (key, value) VALUES ('nudged_day', ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, day); err != nil {
		return fmt.Errorf("mark the notification day: %w", err)
	}
	return nil
}

// DoneSince counts what got done: to-dos finished since an instant, and habit days, last-done days
// and goal entries from a calendar day on.
func (s *Store) DoneSince(ctx context.Context, since time.Time, day string) (int, error) {
	var n int
	err := s.read.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM todos WHERE deleted_at IS NULL AND done_at >= ?) +
		(SELECT count(*) FROM habit_checks c JOIN habits h ON h.id = c.habit_id
			WHERE h.deleted_at IS NULL AND c.day >= ?) +
		(SELECT count(*) FROM last_done_events e JOIN last_dones l ON l.id = e.item_id
			WHERE l.deleted_at IS NULL AND e.done_on >= ?) +
		(SELECT count(*) FROM goal_entries e JOIN goals g ON g.id = e.goal_id
			WHERE g.deleted_at IS NULL AND e.deleted_at IS NULL AND e.day >= ?)`,
		since.UTC().Format(stamp), day, day, day).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count what got done: %w", err)
	}
	return n, nil
}
