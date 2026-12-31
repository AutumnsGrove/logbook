package server

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
	"github.com/AutumnsGrove/shared-shell/webpush"
)

// The reminder goes out from this hour of the phone's day.
const nudgeHour = 17

// Nudges is what the daily notification needs from the database.
type Nudges interface {
	Settings(ctx context.Context) (store.Settings, error)
	LastNudge(ctx context.Context) (string, error)
	MarkNudge(ctx context.Context, day string) error
	DoneSince(ctx context.Context, since time.Time, day string) (int, error)
}

// quiet says whether a clock time falls in the quiet hours, which may run past midnight.
func quiet(clock, from, to string) bool {
	if from <= to {
		return clock >= from && clock < to
	}
	return clock >= from || clock < to
}

// Nudge sends at most one notification a day, and only good news: what got done this week
// (decision 38). It says how many phones got it.
func Nudge(ctx context.Context, now time.Time, push Pusher, subs PushStore, data Nudges) (int, error) {
	v, err := data.Settings(ctx)
	if err != nil || !v.Reminders {
		return 0, err
	}
	zone, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return 0, fmt.Errorf("time zone: %w", err)
	}
	local := now.In(zone)
	day := local.Format("2006-01-02")
	if local.Hour() < nudgeHour || quiet(local.Format("15:04"), v.QuietFrom, v.QuietTo) {
		return 0, nil
	}
	last, err := data.LastNudge(ctx)
	if err != nil || last == day {
		return 0, err
	}
	phones, err := subs.Subscriptions(ctx)
	if err != nil || len(phones) == 0 {
		return 0, err
	}
	monday := time.Date(local.Year(), local.Month(), local.Day()-(int(local.Weekday())+6)%7, 0, 0, 0, 0, zone)
	done, err := data.DoneSince(ctx, monday, monday.Format("2006-01-02"))
	if err != nil || done == 0 {
		return 0, err
	}
	// Marked first: a send that fails is not tried again all evening.
	if err := data.MarkNudge(ctx, day); err != nil {
		return 0, err
	}
	things := "things"
	if done == 1 {
		things = "thing"
	}
	sent, _ := broadcast(ctx, push, subs, phones, webpush.Message{
		Title: fmt.Sprintf("You did %d %s this week.", done, things),
		Body:  "Nice. Nothing else you need to do.",
		URL:   "/check-in",
		Tag:   "logbook-week",
	})
	return sent, nil
}

// RunNudges looks once a minute until ctx ends.
func RunNudges(ctx context.Context, push Pusher, subs PushStore, data Nudges) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			if _, err := Nudge(ctx, now, push, subs, data); err != nil && ctx.Err() == nil {
				slog.Error("daily notification", "err", err)
			}
		}
	}
}
