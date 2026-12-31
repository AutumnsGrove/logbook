package server_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
	"github.com/AutumnsGrove/shared-shell/webpush"
)

func TestNudge(t *testing.T) {
	_, db := pushServer(t, &fakePush{})
	push := &fakePush{}
	// An evening in the phone's zone, which is the next day in UTC.
	evening := time.Date(2031, 1, 8, 18, 0, 0, 0, time.FixedZone("", -5*3600)).UTC()
	send := func(now time.Time) int {
		t.Helper()
		sent, err := server.Nudge(t.Context(), now, push, db, db)
		if err != nil {
			t.Fatal(err)
		}
		return sent
	}
	settings, err := db.Settings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings.Reminders, settings.Timezone = true, "America/New_York"
	save := func() {
		t.Helper()
		if _, saveErr := db.SaveSettings(t.Context(), settings); saveErr != nil {
			t.Fatal(saveErr)
		}
	}
	save()
	sub := aSubscription(t, "https://push.example/a")
	if subErr := db.AddSubscription(t.Context(), store.Subscription{Endpoint: sub.Endpoint, P256dh: sub.Keys.P256dh, Auth: sub.Keys.Auth}); subErr != nil {
		t.Fatal(subErr)
	}
	if send(evening) != 0 {
		t.Fatal("nothing done this week, so nothing to say")
	}
	habit, err := db.AddHabit(t.Context(), "Stretch", 5)
	if err != nil {
		t.Fatal(err)
	}
	// A day already in the past, since a future day is refused.
	day := time.Now().UTC().Format("2006-01-02")
	if _, err := db.SetHabitDay(t.Context(), habit.ID, day, true); err != nil {
		t.Fatal(err)
	}
	at := func(hour int) time.Time {
		zone, zoneErr := time.LoadLocation(settings.Timezone)
		if zoneErr != nil {
			t.Fatal(zoneErr)
		}
		y, m, d := mustDay(t, day).Date()
		return time.Date(y, m, d, hour, 0, 0, 0, zone)
	}
	if send(at(9)) != 0 {
		t.Fatal("too early")
	}
	settings.QuietFrom, settings.QuietTo = "17:30", "08:00"
	save()
	if send(at(18)) != 0 {
		t.Fatal("quiet hours")
	}
	settings.QuietFrom = "22:00"
	save()
	if send(at(18)) != 1 || !strings.Contains(push.sent[0].Title, "1 thing this week") {
		t.Fatalf("got %+v", push.sent)
	}
	if send(at(19)) != 0 {
		t.Fatal("one a day")
	}
	settings.Reminders = false
	save()
	if send(at(18).AddDate(0, 0, 1)) != 0 {
		t.Fatal("off means off")
	}
}

func mustDay(t *testing.T, day string) time.Time {
	t.Helper()
	at, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func TestNudgeForgetsAGonePhone(t *testing.T) {
	_, db := pushServer(t, &fakePush{})
	settings, err := db.Settings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings.Reminders = true
	if _, saveErr := db.SaveSettings(t.Context(), settings); saveErr != nil {
		t.Fatal(saveErr)
	}
	sub := aSubscription(t, "https://push.example/gone")
	if subErr := db.AddSubscription(t.Context(), store.Subscription{Endpoint: sub.Endpoint, P256dh: sub.Keys.P256dh, Auth: sub.Keys.Auth}); subErr != nil {
		t.Fatal(subErr)
	}
	todo, err := db.AddTodo(t.Context(), "Post the parcel")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetDone(t.Context(), todo.ID, true); err != nil {
		t.Fatal(err)
	}
	day := time.Now().UTC()
	evening := time.Date(day.Year(), day.Month(), day.Day(), 18, 0, 0, 0, time.UTC)
	push := &fakePush{fail: map[string]error{sub.Endpoint: errors.Join(webpush.ErrGone)}}
	if sent, err := server.Nudge(t.Context(), evening, push, db, db); err != nil || sent != 0 {
		t.Fatalf("got %d %v", sent, err)
	}
	if left, err := db.Subscriptions(t.Context()); err != nil || len(left) != 0 {
		t.Fatalf("got %v %v", left, err)
	}
}
