package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	maxLoop  = 12
	maxSteps = 100

	errNoGoal = Missing("That goal is gone.")
)

// Goal is a yearly goal or a project board. There is no progress score (decision 35): Entries say
// what actually happened.
type Goal struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Year  int    `json:"year,omitempty"`
	Note  string `json:"note,omitempty"`
	// Loop is activities that lead one into the next and back to the start (decision 31).
	Loop      []string  `json:"loop"`
	Steps     []Step    `json:"steps"`
	Entries   []Entry   `json:"entries"`
	CreatedAt time.Time `json:"created_at"`
}

// Step is one optional thing on the way to a goal.
type Step struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	DoneAt *time.Time `json:"done_at,omitempty"`
}

// Entry is "I did a thing" on a day.
type Entry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Day   string `json:"day"`
}

// NewGoal is what a person gives to start one.
type NewGoal struct {
	Kind  string   `json:"kind"`
	Title string   `json:"title"`
	Year  int      `json:"year"`
	Note  string   `json:"note"`
	Loop  []string `json:"loop"`
	Steps []string `json:"steps"`
}

// GoalFields are the parts of a goal that can change. A nil field is left as it is.
type GoalFields struct {
	Title *string   `json:"title"`
	Note  *string   `json:"note"`
	Loop  *[]string `json:"loop"`
}

func cleanTitles(titles []string, limit int) ([]string, error) {
	if len(titles) > limit {
		return nil, Invalid(fmt.Sprintf("That is more than %d. Trim the list.", limit))
	}
	out := []string{}
	for _, title := range titles {
		clean, err := CleanTitle(title)
		if err != nil {
			return nil, err
		}
		out = append(out, clean)
	}
	return out, nil
}

func newID() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("make id: %w", err)
	}
	return id.String(), nil
}

// AddGoal stores a new goal with its loop and steps.
func (s *Store) AddGoal(ctx context.Context, in NewGoal) (Goal, error) {
	if in.Kind != "yearly" && in.Kind != "project" {
		return Goal{}, Invalid("A goal is yearly or a project.")
	}
	if in.Kind == "project" {
		in.Year = 0
	} else if in.Year < 2000 || in.Year > 2200 {
		return Goal{}, Invalid("Pick the year for this goal.")
	}
	title, err := CleanTitle(in.Title)
	if err != nil {
		return Goal{}, err
	}
	note, err := cleanText(in.Note)
	if err != nil {
		return Goal{}, err
	}
	loop, err := cleanTitles(in.Loop, maxLoop)
	if err != nil {
		return Goal{}, err
	}
	steps, err := cleanTitles(in.Steps, maxSteps)
	if err != nil {
		return Goal{}, err
	}
	encoded, err := json.Marshal(loop)
	if err != nil {
		return Goal{}, fmt.Errorf("write loop: %w", err)
	}
	id, err := newID()
	if err != nil {
		return Goal{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Goal{}, fmt.Errorf("add goal: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	at := time.Now().UTC().Format(stamp)
	if _, err := tx.ExecContext(ctx, `INSERT INTO goals
		(id, kind, title, year, note, loop, origin, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, in.Kind, title, in.Year, note, string(encoded), s.origin, at, at); err != nil {
		return Goal{}, fmt.Errorf("add goal: %w", err)
	}
	for _, step := range steps {
		if err := s.insertStep(ctx, tx, id, step); err != nil {
			return Goal{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Goal{}, fmt.Errorf("add goal: %w", err)
	}
	return s.goal(ctx, id)
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (s *Store) insertStep(ctx context.Context, db execer, goal, title string) error {
	id, err := newID()
	if err != nil {
		return err
	}
	at := time.Now().UTC().Format(stamp)
	if _, err := db.ExecContext(ctx,
		"INSERT INTO goal_steps (id, goal_id, title, origin, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, goal, title, s.origin, at, at); err != nil {
		return fmt.Errorf("add step: %w", err)
	}
	return nil
}

// Goals lists every goal, oldest first, with its steps and its entries newest first.
func (s *Store) Goals(ctx context.Context) ([]Goal, error) { return s.goals(ctx, "") }

func (s *Store) goal(ctx context.Context, id string) (Goal, error) {
	list, err := s.goals(ctx, id)
	if err != nil {
		return Goal{}, err
	}
	if len(list) == 0 {
		return Goal{}, errNoGoal
	}
	return list[0], nil
}

// goals reads every goal, or one when id is set.
func (s *Store) goals(ctx context.Context, id string) ([]Goal, error) {
	out := []Goal{}
	index := map[string]int{}
	err := s.each(ctx, func(row *sql.Rows) error {
		g := Goal{Loop: []string{}, Steps: []Step{}, Entries: []Entry{}}
		var loop, created string
		if err := row.Scan(&g.ID, &g.Kind, &g.Title, &g.Year, &g.Note, &loop, &created); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(loop), &g.Loop); err != nil {
			return fmt.Errorf("read loop: %w", err)
		}
		at, err := time.Parse(stamp, created)
		if err != nil {
			return err
		}
		g.CreatedAt = at
		index[g.ID] = len(out)
		out = append(out, g)
		return nil
	}, `SELECT id, kind, title, year, note, loop, created_at FROM goals
		WHERE deleted_at IS NULL AND (? = '' OR id = ?) ORDER BY created_at, id`, id, id)
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}
	err = s.each(ctx, func(row *sql.Rows) error {
		var goal string
		var step Step
		var done sql.NullString
		if scanErr := row.Scan(&goal, &step.ID, &step.Title, &done); scanErr != nil {
			return scanErr
		}
		if done.Valid {
			at, parseErr := time.Parse(stamp, done.String)
			if parseErr != nil {
				return parseErr
			}
			step.DoneAt = &at
		}
		if i, ok := index[goal]; ok {
			out[i].Steps = append(out[i].Steps, step)
		}
		return nil
	}, `SELECT goal_id, id, title, done_at FROM goal_steps
		WHERE deleted_at IS NULL AND (? = '' OR goal_id = ?) ORDER BY created_at, id`, id, id)
	if err != nil {
		return nil, fmt.Errorf("list steps: %w", err)
	}
	err = s.each(ctx, func(row *sql.Rows) error {
		var goal string
		var e Entry
		if scanErr := row.Scan(&goal, &e.ID, &e.Title, &e.Day); scanErr != nil {
			return scanErr
		}
		if i, ok := index[goal]; ok {
			out[i].Entries = append(out[i].Entries, e)
		}
		return nil
	}, `SELECT goal_id, id, title, day FROM goal_entries
		WHERE deleted_at IS NULL AND (? = '' OR goal_id = ?) ORDER BY day DESC, created_at DESC, id DESC`, id, id)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	return out, nil
}

// each runs a read and hands over every row.
func (s *Store) each(ctx context.Context, row func(*sql.Rows) error, query string, args ...any) (err error) {
	rows, err := s.read.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		if err := row(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// exists says whether a goal is there to hang something on.
func (s *Store) exists(ctx context.Context, id string) error {
	var found string
	err := s.db.QueryRowContext(ctx, "SELECT id FROM goals WHERE id = ? AND deleted_at IS NULL", id).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return errNoGoal
	}
	if err != nil {
		return fmt.Errorf("find goal: %w", err)
	}
	return nil
}

// EditGoal changes the fields that are set.
func (s *Store) EditGoal(ctx context.Context, id string, f GoalFields) (Goal, error) {
	// Read and write in one immediate transaction, so two edits at once both land.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Goal{}, fmt.Errorf("edit goal: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var g Goal
	var loop string
	err = tx.QueryRowContext(ctx, "SELECT title, note, loop FROM goals WHERE id = ? AND deleted_at IS NULL", id).
		Scan(&g.Title, &g.Note, &loop)
	if errors.Is(err, sql.ErrNoRows) {
		return Goal{}, errNoGoal
	}
	if err != nil {
		return Goal{}, fmt.Errorf("edit goal: %w", err)
	}
	if err = json.Unmarshal([]byte(loop), &g.Loop); err != nil {
		return Goal{}, fmt.Errorf("read loop: %w", err)
	}
	if f.Title != nil {
		if g.Title, err = CleanTitle(*f.Title); err != nil {
			return Goal{}, err
		}
	}
	if f.Note != nil {
		if g.Note, err = cleanText(*f.Note); err != nil {
			return Goal{}, err
		}
	}
	if f.Loop != nil {
		if g.Loop, err = cleanTitles(*f.Loop, maxLoop); err != nil {
			return Goal{}, err
		}
	}
	encoded, err := json.Marshal(g.Loop)
	if err != nil {
		return Goal{}, fmt.Errorf("write loop: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE goals SET title = ?, note = ?, loop = ?, updated_at = ? WHERE id = ?",
		g.Title, g.Note, string(encoded), time.Now().UTC().Format(stamp), id); err != nil {
		return Goal{}, fmt.Errorf("edit goal: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Goal{}, fmt.Errorf("edit goal: %w", err)
	}
	return s.goal(ctx, id)
}

// DeleteGoal removes a goal from view, along with its steps and entries.
func (s *Store) DeleteGoal(ctx context.Context, id string) error {
	return s.softDelete(ctx, "goals", id, errNoGoal)
}

// AddEntry records "I did a thing" on a goal.
func (s *Store) AddEntry(ctx context.Context, goal, title, day string) (Goal, error) {
	title, err := CleanTitle(title)
	if err != nil {
		return Goal{}, err
	}
	if day, err = CleanDay(day, time.Now()); err != nil {
		return Goal{}, err
	}
	if found := s.exists(ctx, goal); found != nil {
		return Goal{}, found
	}
	id, err := newID()
	if err != nil {
		return Goal{}, err
	}
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO goal_entries (id, goal_id, title, day, origin, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, goal, title, day, s.origin, time.Now().UTC().Format(stamp)); err != nil {
		return Goal{}, fmt.Errorf("add entry: %w", err)
	}
	return s.goal(ctx, goal)
}

// DeleteEntry takes back a mistaken entry.
func (s *Store) DeleteEntry(ctx context.Context, goal, entry string) (Goal, error) {
	return s.change(ctx, goal, Missing("That entry is gone."),
		"UPDATE goal_entries SET deleted_at = ? WHERE id = ? AND goal_id = ? AND deleted_at IS NULL",
		time.Now().UTC().Format(stamp), entry, goal)
}

// AddStep adds an optional step.
func (s *Store) AddStep(ctx context.Context, goal, title string) (Goal, error) {
	title, err := CleanTitle(title)
	if err != nil {
		return Goal{}, err
	}
	g, err := s.goal(ctx, goal)
	if err != nil {
		return Goal{}, err
	}
	if len(g.Steps) >= maxSteps {
		return Goal{}, Invalid("This goal has all the steps it can hold.")
	}
	if err := s.insertStep(ctx, s.db, goal, title); err != nil {
		return Goal{}, err
	}
	return s.goal(ctx, goal)
}

// SetStep ticks a step off or back on.
func (s *Store) SetStep(ctx context.Context, goal, step string, done bool) (Goal, error) {
	now := time.Now().UTC().Format(stamp)
	return s.change(ctx, goal, Missing("That step is gone."), `UPDATE goal_steps
		SET done_at = CASE WHEN ? THEN COALESCE(done_at, ?) END, updated_at = ?
		WHERE id = ? AND goal_id = ? AND deleted_at IS NULL`, done, now, now, step, goal)
}

// DeleteStep removes a step.
func (s *Store) DeleteStep(ctx context.Context, goal, step string) (Goal, error) {
	now := time.Now().UTC().Format(stamp)
	return s.change(ctx, goal, Missing("That step is gone."),
		"UPDATE goal_steps SET deleted_at = ?, updated_at = ? WHERE id = ? AND goal_id = ? AND deleted_at IS NULL",
		now, now, step, goal)
}

// change runs one update on a part of a goal and returns the goal as it now is.
func (s *Store) change(ctx context.Context, goal string, missing error, query string, args ...any) (Goal, error) {
	if found := s.exists(ctx, goal); found != nil {
		return Goal{}, found
	}
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return Goal{}, fmt.Errorf("change goal: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return Goal{}, fmt.Errorf("change goal: %w", err)
	} else if n == 0 {
		return Goal{}, missing
	}
	return s.goal(ctx, goal)
}
