package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Subscription is one phone's Web Push details, as its browser gave them. The server checks them
// before handing them here.
type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// AddSubscription stores a phone's subscription, or refreshes its keys if the endpoint is known.
func (s *Store) AddSubscription(ctx context.Context, sub Subscription) error {
	now := time.Now().UTC().Format(stamp)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO push_subscriptions (endpoint, p256dh, auth, origin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(endpoint) DO UPDATE SET
			p256dh = excluded.p256dh, auth = excluded.auth, updated_at = excluded.updated_at`,
		sub.Endpoint, sub.P256dh, sub.Auth, s.origin, now, now); err != nil {
		return fmt.Errorf("save subscription: %w", err)
	}
	return nil
}

// Subscriptions lists every phone that turned notifications on, oldest first.
func (s *Store) Subscriptions(ctx context.Context) (out []Subscription, err error) {
	rows, err := s.read.QueryContext(ctx,
		"SELECT endpoint, p256dh, auth FROM push_subscriptions ORDER BY created_at, endpoint")
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	out = []Subscription{}
	for rows.Next() {
		var sub Subscription
		if err := rows.Scan(&sub.Endpoint, &sub.P256dh, &sub.Auth); err != nil {
			return nil, fmt.Errorf("read subscription: %w", err)
		}
		out = append(out, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	return out, nil
}

// DeleteSubscription forgets one phone. Deleting an unknown endpoint is not an error.
func (s *Store) DeleteSubscription(ctx context.Context, endpoint string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM push_subscriptions WHERE endpoint = ?", endpoint); err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	return nil
}
