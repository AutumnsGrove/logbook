package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ModelCall is what one call to a model used and cost.
type ModelCall struct {
	Purpose          string
	Model            string
	CostUSD          float64
	PromptTokens     int
	CompletionTokens int
}

// RecordModelCall keeps a call for the monthly total.
func (s *Store) RecordModelCall(ctx context.Context, c ModelCall) error {
	id, err := newID()
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO model_calls
		(id, purpose, model, cost_usd, prompt_tokens, completion_tokens, origin, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, c.Purpose, c.Model, c.CostUSD, c.PromptTokens, c.CompletionTokens, s.origin,
		time.Now().UTC().Format(stamp)); err != nil {
		return fmt.Errorf("record model call: %w", err)
	}
	return nil
}

// ModelSpend is what the calls since a moment cost, in dollars.
func (s *Store) ModelSpend(ctx context.Context, since time.Time) (float64, error) {
	var total float64
	err := s.read.QueryRowContext(ctx, "SELECT coalesce(sum(cost_usd), 0) FROM model_calls WHERE created_at >= ?",
		since.UTC().Format(stamp)).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("add up model calls: %w", err)
	}
	return total, nil
}

// WeightExample is a weight the person chose themselves.
type WeightExample struct {
	Title  string
	Weight int
}

// WeightExamples are the latest weights set by hand, which tune later guesses (decision 32).
func (s *Store) WeightExamples(ctx context.Context, limit int) ([]WeightExample, error) {
	var out []WeightExample
	err := s.each(ctx, func(row *sql.Rows) error {
		var e WeightExample
		if err := row.Scan(&e.Title, &e.Weight); err != nil {
			return err
		}
		out = append(out, e)
		return nil
	}, `SELECT title, weight FROM todos WHERE weight > 0 AND weight_suggested = 0 AND deleted_at IS NULL
		ORDER BY created_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("read weight examples: %w", err)
	}
	return out, nil
}
