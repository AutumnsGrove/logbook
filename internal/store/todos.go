package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Errors a caller can act on.
var (
	ErrBadTitle = errors.New("a title is one line of 1 to 500 characters")
	ErrNotFound = errors.New("no such to-do")
)

const (
	maxTitle = 500
	maxNotes = 2000
)

// stamp is RFC 3339 in UTC with a fixed width, so that text order is time order.
const stamp = "2006-01-02T15:04:05.000000000Z"

// Todo is one thing to do.
type Todo struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
	// DueOn is a calendar day, YYYY-MM-DD, or empty for no date.
	DueOn string `json:"due_on,omitempty"`
	// Weight is 1 light, 2 medium, 3 heavy, or 0 for none. It is only ever a suggestion (decision 32).
	Weight          int    `json:"weight,omitempty"`
	WeightSuggested bool   `json:"weight_suggested,omitempty"`
	Pinned          bool   `json:"pinned,omitempty"`
	Notes           string `json:"notes,omitempty"`
	FirstStep       string `json:"first_step,omitempty"`
}

// TodoFields are the parts of a to-do a person sets. A nil field is left as it is.
type TodoFields struct {
	Title           *string `json:"title"`
	DueOn           *string `json:"due_on"`
	Weight          *int    `json:"weight"`
	WeightSuggested *bool   `json:"weight_suggested"`
	Pinned          *bool   `json:"pinned"`
	Notes           *string `json:"notes"`
	FirstStep       *string `json:"first_step"`
}

// CleanTitle trims a title and says whether it may be stored.
func CleanTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || !utf8.ValidString(title) || utf8.RuneCountInString(title) > maxTitle ||
		strings.ContainsFunc(title, unicode.IsControl) {
		return "", ErrBadTitle
	}
	return title, nil
}

// cleanText trims free text that may run over several lines. Empty is fine.
func cleanText(text string) (string, error) {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	control := func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > maxNotes || strings.ContainsFunc(text, control) {
		return "", Invalid("Notes can be up to 2000 characters.")
	}
	return text, nil
}

// apply checks the fields and puts them on a to-do.
func (f TodoFields) apply(t *Todo) error {
	var err error
	if f.Title != nil {
		if t.Title, err = CleanTitle(*f.Title); err != nil {
			return err
		}
	}
	if f.DueOn != nil {
		if *f.DueOn != "" {
			if at, parseErr := time.Parse(dayForm, *f.DueOn); parseErr != nil || at.Format(dayForm) != *f.DueOn {
				return Invalid("Pick a real day, or no date.")
			}
		}
		t.DueOn = *f.DueOn
	}
	if f.Weight != nil {
		if *f.Weight < 0 || *f.Weight > 3 {
			return Invalid("A weight is light, medium or heavy.")
		}
		t.Weight = *f.Weight
	}
	if f.WeightSuggested != nil {
		t.WeightSuggested = *f.WeightSuggested
	}
	if f.Pinned != nil {
		t.Pinned = *f.Pinned
	}
	if f.Notes != nil {
		if t.Notes, err = cleanText(*f.Notes); err != nil {
			return err
		}
	}
	if f.FirstStep != nil {
		t.FirstStep = ""
		if strings.TrimSpace(*f.FirstStep) != "" {
			if t.FirstStep, err = CleanTitle(*f.FirstStep); err != nil {
				return err
			}
		}
	}
	return nil
}

// AddTodo stores a new to-do with only a title.
func (s *Store) AddTodo(ctx context.Context, title string) (Todo, error) {
	return s.CreateTodo(ctx, TodoFields{Title: &title})
}

// CreateTodo stores a new to-do.
func (s *Store) CreateTodo(ctx context.Context, f TodoFields) (Todo, error) {
	if f.Title == nil {
		return Todo{}, ErrBadTitle
	}
	var t Todo
	if err := f.apply(&t); err != nil {
		return Todo{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Todo{}, fmt.Errorf("make to-do id: %w", err)
	}
	t.ID, t.CreatedAt = id.String(), time.Now().UTC()
	at := t.CreatedAt.Format(stamp)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO todos (id, title, origin, created_at, updated_at,
			due_on, weight, weight_suggested, pinned, notes, first_step)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Title, s.origin, at, at, t.DueOn, t.Weight, t.WeightSuggested, t.Pinned, t.Notes, t.FirstStep); err != nil {
		return Todo{}, fmt.Errorf("add to-do: %w", err)
	}
	return t, nil
}

const todoColumns = "id, title, created_at, done_at, due_on, weight, weight_suggested, pinned, notes, first_step"

// Todos lists the open ones oldest first, then the 50 most recently finished.
func (s *Store) Todos(ctx context.Context) ([]Todo, error) {
	return s.todos(ctx, `
		SELECT * FROM (
			SELECT `+todoColumns+` FROM todos
			WHERE deleted_at IS NULL AND done_at IS NULL ORDER BY created_at, id)
		UNION ALL
		SELECT * FROM (
			SELECT `+todoColumns+` FROM todos
			WHERE deleted_at IS NULL AND done_at IS NOT NULL ORDER BY done_at DESC LIMIT 50)`)
}

// DoneBetween lists what was finished from since up to until, oldest first.
func (s *Store) DoneBetween(ctx context.Context, since, until time.Time) ([]Todo, error) {
	return s.todos(ctx, `SELECT `+todoColumns+` FROM todos
		WHERE deleted_at IS NULL AND done_at >= ? AND done_at < ? ORDER BY done_at, id`,
		since.UTC().Format(stamp), until.UTC().Format(stamp))
}

func (s *Store) todos(ctx context.Context, query string, args ...any) (out []Todo, err error) {
	rows, err := s.read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list to-dos: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	out = []Todo{}
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list to-dos: %w", err)
	}
	return out, nil
}

// SetDone ticks a to-do off or back on. Ticking one that is already done keeps its first time.
func (s *Store) SetDone(ctx context.Context, id string, done bool) (Todo, error) {
	now := time.Now().UTC().Format(stamp)
	row := s.db.QueryRowContext(ctx, `
		UPDATE todos SET done_at = CASE WHEN ? THEN COALESCE(done_at, ?) END, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL
		RETURNING `+todoColumns, done, now, now, id)
	return oneTodo(row)
}

// EditTodo changes the fields that are set.
func (s *Store) EditTodo(ctx context.Context, id string, f TodoFields) (Todo, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Todo{}, fmt.Errorf("edit to-do: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	t, err := oneTodo(tx.QueryRowContext(ctx,
		"SELECT "+todoColumns+" FROM todos WHERE id = ? AND deleted_at IS NULL", id))
	if err != nil {
		return Todo{}, err
	}
	if err := f.apply(&t); err != nil {
		return Todo{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE todos SET title = ?, due_on = ?, weight = ?, weight_suggested = ?, pinned = ?,
			notes = ?, first_step = ?, updated_at = ?
		WHERE id = ?`, t.Title, t.DueOn, t.Weight, t.WeightSuggested, t.Pinned, t.Notes, t.FirstStep,
		time.Now().UTC().Format(stamp), id); err != nil {
		return Todo{}, fmt.Errorf("edit to-do: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Todo{}, fmt.Errorf("edit to-do: %w", err)
	}
	return t, nil
}

// DeleteTodo removes a to-do from view. The row stays, marked as deleted.
func (s *Store) DeleteTodo(ctx context.Context, id string) error {
	return s.softDelete(ctx, "todos", id, ErrNotFound)
}

// softDelete marks a row deleted. table is always one of this package's own names.
func (s *Store) softDelete(ctx context.Context, table, id string, missing error) error {
	now := time.Now().UTC().Format(stamp)
	res, err := s.db.ExecContext(ctx,
		"UPDATE "+table+" SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL", //nolint:gosec // table is a constant from this package
		now, now, id)
	if err != nil {
		return fmt.Errorf("delete from %s: %w", table, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete from %s: %w", table, err)
	}
	if n == 0 {
		return missing
	}
	return nil
}

func oneTodo(row *sql.Row) (Todo, error) {
	t, err := scanTodo(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrNotFound
	}
	return t, err
}

func scanTodo(row interface{ Scan(...any) error }) (Todo, error) {
	var t Todo
	var created string
	var done sql.NullString
	if err := row.Scan(&t.ID, &t.Title, &created, &done, &t.DueOn, &t.Weight, &t.WeightSuggested,
		&t.Pinned, &t.Notes, &t.FirstStep); err != nil {
		return Todo{}, fmt.Errorf("read to-do: %w", err)
	}
	var err error
	if t.CreatedAt, err = time.Parse(stamp, created); err != nil {
		return Todo{}, fmt.Errorf("read to-do time: %w", err)
	}
	if done.Valid {
		at, err := time.Parse(stamp, done.String)
		if err != nil {
			return Todo{}, fmt.Errorf("read to-do time: %w", err)
		}
		t.DoneAt = &at
	}
	return t, nil
}
