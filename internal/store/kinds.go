package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Errors a caller can act on for habits and last-done items.
var (
	ErrBadPerWeek  = errors.New("a habit is done 1 to 7 times a week")
	ErrBadUsualGap = errors.New("the usual gap is 0 to 3650 days")
	ErrBadDay      = errors.New("a day is YYYY-MM-DD, not in the future")
	ErrNoHabit     = errors.New("no such habit")
	ErrNoLastDone  = errors.New("no such last-done item")
)

const dayForm = "2006-01-02"

// CleanDay checks a local calendar day from the phone: a real date, today or in the past. One day
// ahead of UTC is allowed because some time zones are already on tomorrow; days just record history,
// so a future date is refused.
func CleanDay(day string, now time.Time) (string, error) {
	at, err := time.Parse(dayForm, day)
	if err != nil || at.Format(dayForm) != day {
		return "", ErrBadDay
	}
	today := now.UTC().Truncate(24 * time.Hour)
	if at.UTC().Sub(today) > 24*time.Hour {
		return "", ErrBadDay
	}
	return day, nil
}

// Habit is a thing to do so many times a week. Days lists every day it was done, oldest first.
type Habit struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	PerWeek   int       `json:"per_week"`
	CreatedAt time.Time `json:"created_at"`
	Days      []string  `json:"days"`
}

// AddHabit stores a new habit.
func (s *Store) AddHabit(ctx context.Context, title string, perWeek int) (Habit, error) {
	title, err := CleanTitle(title)
	if err != nil {
		return Habit{}, err
	}
	if perWeek < 1 || perWeek > 7 {
		return Habit{}, ErrBadPerWeek
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Habit{}, fmt.Errorf("make habit id: %w", err)
	}
	h := Habit{ID: id.String(), Title: title, PerWeek: perWeek, CreatedAt: time.Now().UTC(), Days: []string{}}
	at := h.CreatedAt.Format(stamp)
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO habits (id, title, per_week, origin, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		h.ID, h.Title, h.PerWeek, s.origin, at, at); err != nil {
		return Habit{}, fmt.Errorf("add habit: %w", err)
	}
	return h, nil
}

// Habits lists every habit, oldest first, each with its days.
func (s *Store) Habits(ctx context.Context) ([]Habit, error) {
	rows, err := s.read.QueryContext(ctx,
		"SELECT id, title, per_week, created_at FROM habits WHERE deleted_at IS NULL ORDER BY created_at, id")
	if err != nil {
		return nil, fmt.Errorf("list habits: %w", err)
	}
	out := []Habit{}
	for rows.Next() {
		h, readErr := scanHabit(rows)
		if readErr != nil {
			_ = rows.Close()
			return nil, readErr
		}
		out = append(out, h)
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return nil, fmt.Errorf("list habits: %w", err)
	}
	days, err := s.habitDays(ctx, "")
	if err != nil {
		return nil, err
	}
	for i := range out {
		if d := days[out[i].ID]; d != nil {
			out[i].Days = d
		}
	}
	return out, nil
}

// SetHabitDay ticks a habit off for a day or takes it back. One day counts once.
func (s *Store) SetHabitDay(ctx context.Context, id, day string, done bool) (Habit, error) {
	day, err := CleanDay(day, time.Now())
	if err != nil {
		return Habit{}, err
	}
	var exists string
	if err := s.db.QueryRowContext(ctx,
		"SELECT id FROM habits WHERE id = ? AND deleted_at IS NULL", id).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Habit{}, ErrNoHabit
		}
		return Habit{}, fmt.Errorf("find habit: %w", err)
	}
	now := time.Now().UTC().Format(stamp)
	if done {
		if _, err := s.db.ExecContext(ctx,
			"INSERT INTO habit_checks (habit_id, day, origin, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
			id, day, s.origin, now); err != nil {
			return Habit{}, fmt.Errorf("check habit: %w", err)
		}
	} else {
		if _, err := s.db.ExecContext(ctx,
			"DELETE FROM habit_checks WHERE habit_id = ? AND day = ?", id, day); err != nil {
			return Habit{}, fmt.Errorf("uncheck habit: %w", err)
		}
	}
	return s.habit(ctx, id)
}

func (s *Store) habit(ctx context.Context, id string) (Habit, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT id, title, per_week, created_at FROM habits WHERE id = ? AND deleted_at IS NULL", id)
	h, err := scanHabit(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Habit{}, ErrNoHabit
	}
	if err != nil {
		return Habit{}, err
	}
	days, err := s.habitDays(ctx, id)
	if err != nil {
		return Habit{}, err
	}
	if d := days[id]; d != nil {
		h.Days = d
	}
	return h, nil
}

// habitDays maps habit id -> sorted check days. An empty id reads every habit's days.
func (s *Store) habitDays(ctx context.Context, id string) (map[string][]string, error) {
	query := "SELECT habit_id, day FROM habit_checks"
	args := []any{}
	if id != "" {
		query += " WHERE habit_id = ?"
		args = append(args, id)
	}
	query += " ORDER BY habit_id, day"
	rows, err := s.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list habit days: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]string{}
	for rows.Next() {
		var habitID, day string
		if err := rows.Scan(&habitID, &day); err != nil {
			return nil, fmt.Errorf("read habit day: %w", err)
		}
		out[habitID] = append(out[habitID], day)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list habit days: %w", err)
	}
	return out, nil
}

func scanHabit(row interface{ Scan(...any) error }) (Habit, error) {
	var h Habit
	var created string
	if err := row.Scan(&h.ID, &h.Title, &h.PerWeek, &created); err != nil {
		return Habit{}, err
	}
	at, err := time.Parse(stamp, created)
	if err != nil {
		return Habit{}, fmt.Errorf("read habit time: %w", err)
	}
	h.CreatedAt = at
	h.Days = []string{}
	return h, nil
}

// LastDone is something done again and again. Days lists every day it was done, oldest first.
type LastDone struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	UsualDays int       `json:"usual_days"`
	CreatedAt time.Time `json:"created_at"`
	Days      []string  `json:"days"`
}

// AddLastDone stores a new last-done item. A usual gap of zero means it has no usual gap.
func (s *Store) AddLastDone(ctx context.Context, title string, usualDays int) (LastDone, error) {
	title, err := CleanTitle(title)
	if err != nil {
		return LastDone{}, err
	}
	if usualDays < 0 || usualDays > 3650 {
		return LastDone{}, ErrBadUsualGap
	}
	id, err := uuid.NewV7()
	if err != nil {
		return LastDone{}, fmt.Errorf("make last-done id: %w", err)
	}
	it := LastDone{ID: id.String(), Title: title, UsualDays: usualDays, CreatedAt: time.Now().UTC(), Days: []string{}}
	at := it.CreatedAt.Format(stamp)
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO last_dones (id, title, usual_days, origin, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		it.ID, it.Title, it.UsualDays, s.origin, at, at); err != nil {
		return LastDone{}, fmt.Errorf("add last-done item: %w", err)
	}
	return it, nil
}

// LastDones lists every last-done item, oldest first, each with its days.
func (s *Store) LastDones(ctx context.Context) ([]LastDone, error) {
	rows, err := s.read.QueryContext(ctx,
		"SELECT id, title, usual_days, created_at FROM last_dones WHERE deleted_at IS NULL ORDER BY created_at, id")
	if err != nil {
		return nil, fmt.Errorf("list last-done items: %w", err)
	}
	out := []LastDone{}
	for rows.Next() {
		it, readErr := scanLastDone(rows)
		if readErr != nil {
			_ = rows.Close()
			return nil, readErr
		}
		out = append(out, it)
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return nil, fmt.Errorf("list last-done items: %w", err)
	}
	days, err := s.lastDoneDays(ctx, "")
	if err != nil {
		return nil, err
	}
	for i := range out {
		if d := days[out[i].ID]; d != nil {
			out[i].Days = d
		}
	}
	return out, nil
}

// SetLastDoneDay records that an item was done on a day, or takes it back. One day counts once.
func (s *Store) SetLastDoneDay(ctx context.Context, id, day string, done bool) (LastDone, error) {
	day, err := CleanDay(day, time.Now())
	if err != nil {
		return LastDone{}, err
	}
	var exists string
	if err := s.db.QueryRowContext(ctx,
		"SELECT id FROM last_dones WHERE id = ? AND deleted_at IS NULL", id).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LastDone{}, ErrNoLastDone
		}
		return LastDone{}, fmt.Errorf("find last-done item: %w", err)
	}
	now := time.Now().UTC().Format(stamp)
	if done {
		event, err := uuid.NewV7()
		if err != nil {
			return LastDone{}, fmt.Errorf("make event id: %w", err)
		}
		if _, err := s.db.ExecContext(ctx,
			"INSERT INTO last_done_events (id, item_id, done_on, origin, created_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT DO NOTHING",
			event.String(), id, day, s.origin, now); err != nil {
			return LastDone{}, fmt.Errorf("mark last done: %w", err)
		}
	} else {
		if _, err := s.db.ExecContext(ctx,
			"DELETE FROM last_done_events WHERE item_id = ? AND done_on = ?", id, day); err != nil {
			return LastDone{}, fmt.Errorf("unmark last done: %w", err)
		}
	}
	return s.lastDone(ctx, id)
}

func (s *Store) lastDone(ctx context.Context, id string) (LastDone, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT id, title, usual_days, created_at FROM last_dones WHERE id = ? AND deleted_at IS NULL", id)
	it, err := scanLastDone(row)
	if errors.Is(err, sql.ErrNoRows) {
		return LastDone{}, ErrNoLastDone
	}
	if err != nil {
		return LastDone{}, err
	}
	days, err := s.lastDoneDays(ctx, id)
	if err != nil {
		return LastDone{}, err
	}
	if d := days[id]; d != nil {
		it.Days = d
	}
	return it, nil
}

func (s *Store) lastDoneDays(ctx context.Context, id string) (map[string][]string, error) {
	query := "SELECT item_id, done_on FROM last_done_events"
	args := []any{}
	if id != "" {
		query += " WHERE item_id = ?"
		args = append(args, id)
	}
	query += " ORDER BY item_id, done_on"
	rows, err := s.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list last-done days: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]string{}
	for rows.Next() {
		var itemID, day string
		if err := rows.Scan(&itemID, &day); err != nil {
			return nil, fmt.Errorf("read last-done day: %w", err)
		}
		out[itemID] = append(out[itemID], day)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list last-done days: %w", err)
	}
	return out, nil
}

func scanLastDone(row interface{ Scan(...any) error }) (LastDone, error) {
	var it LastDone
	var created string
	if err := row.Scan(&it.ID, &it.Title, &it.UsualDays, &created); err != nil {
		return LastDone{}, err
	}
	at, err := time.Parse(stamp, created)
	if err != nil {
		return LastDone{}, fmt.Errorf("read last-done time: %w", err)
	}
	it.CreatedAt = at
	it.Days = []string{}
	return it, nil
}

// EditHabit changes what is given. One statement, so two edits at once both land.
func (s *Store) EditHabit(ctx context.Context, id string, title *string, perWeek *int) (Habit, error) {
	if title != nil {
		clean, err := CleanTitle(*title)
		if err != nil {
			return Habit{}, err
		}
		title = &clean
	}
	if perWeek != nil && (*perWeek < 1 || *perWeek > 7) {
		return Habit{}, ErrBadPerWeek
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE habits SET title = coalesce(?, title),
		per_week = coalesce(?, per_week), updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		title, perWeek, time.Now().UTC().Format(stamp), id); err != nil {
		return Habit{}, fmt.Errorf("edit habit: %w", err)
	}
	return s.habit(ctx, id)
}

// DeleteHabit removes a habit from view.
func (s *Store) DeleteHabit(ctx context.Context, id string) error {
	return s.softDelete(ctx, "habits", id, ErrNoHabit)
}

// EditLastDone changes what is given. One statement, so two edits at once both land.
func (s *Store) EditLastDone(ctx context.Context, id string, title *string, usualDays *int) (LastDone, error) {
	if title != nil {
		clean, err := CleanTitle(*title)
		if err != nil {
			return LastDone{}, err
		}
		title = &clean
	}
	if usualDays != nil && (*usualDays < 0 || *usualDays > 3650) {
		return LastDone{}, ErrBadUsualGap
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE last_dones SET title = coalesce(?, title),
		usual_days = coalesce(?, usual_days), updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		title, usualDays, time.Now().UTC().Format(stamp), id); err != nil {
		return LastDone{}, fmt.Errorf("edit last-done item: %w", err)
	}
	return s.lastDone(ctx, id)
}

// DeleteLastDone removes an item from view.
func (s *Store) DeleteLastDone(ctx context.Context, id string) error {
	return s.softDelete(ctx, "last_dones", id, ErrNoLastDone)
}
