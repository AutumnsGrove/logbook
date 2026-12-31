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

const maxTitle = 500

// stamp is RFC 3339 in UTC with a fixed width, so that text order is time order.
const stamp = "2006-01-02T15:04:05.000000000Z"

// Todo is one thing to do.
type Todo struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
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

// AddTodo stores a new to-do.
func (s *Store) AddTodo(ctx context.Context, title string) (Todo, error) {
	title, err := CleanTitle(title)
	if err != nil {
		return Todo{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Todo{}, fmt.Errorf("make to-do id: %w", err)
	}
	t := Todo{ID: id.String(), Title: title, CreatedAt: time.Now().UTC()}
	at := t.CreatedAt.Format(stamp)
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO todos (id, title, origin, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		t.ID, t.Title, s.origin, at, at); err != nil {
		return Todo{}, fmt.Errorf("add to-do: %w", err)
	}
	return t, nil
}

// Todos lists the open ones oldest first, then the 50 most recently finished.
func (s *Store) Todos(ctx context.Context) (out []Todo, err error) {
	rows, err := s.read.QueryContext(ctx, `
		SELECT * FROM (
			SELECT id, title, created_at, done_at FROM todos
			WHERE deleted_at IS NULL AND done_at IS NULL ORDER BY created_at, id)
		UNION ALL
		SELECT * FROM (
			SELECT id, title, created_at, done_at FROM todos
			WHERE deleted_at IS NULL AND done_at IS NOT NULL ORDER BY done_at DESC LIMIT 50)`)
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
		RETURNING id, title, created_at, done_at`, done, now, now, id)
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
	if err := row.Scan(&t.ID, &t.Title, &created, &done); err != nil {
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
