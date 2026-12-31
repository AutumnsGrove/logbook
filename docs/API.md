# API

The shape of every endpoint the app calls. The one typed client is `web/src/lib/api.ts`:
components import from it and never call `fetch` (`internal/invariants` checks this). Only Autumn
edits `api.ts` (decision 49); each endpoint lands in the same pull request as its function there and
its row here.

Rules for all of them:

- Loopback and the tailnet only. The Host and Origin guards apply to everything except `/healthz`.
- Nothing under `/api` or `/healthz` is ever cached (`Cache-Control: no-store`).
- Times are UTC ISO 8601 strings. Ids are unique across installs, never a bare row counter.
- A refused request replies plain text saying how to fix it; the client shows that text as the
  error. The update functions still throw `The server answered <status>.`.
- A write is JSON with `Content-Type: application/json`; anything else is 415. An oversized body
  is 413.

## `GET /healthz`

Outside the guards, so Meridian and the post-boot check always reach it. Exactly two fields:

```json
{ "status": "ok", "version": "<build>" }
```

## `GET /api/update`

```json
{
  "installed": true,
  "pending": false,
  "available": { "update_available": true, "latest": "<version>" },
  "result": { "status": "ok", "detail": "..." }
}
```

`available` and `result` are absent until there is something to say. `result.status` is `ok`,
`failed` or `skipped`.

## `POST /api/update/check`

Asks the watcher to check. Replies 202 with no body.

## `POST /api/update/apply`

Asks the watcher to update. Replies 202 with no body. The watcher answers later; read
`GET /api/update` for the result.

## To-dos

A to-do is:

```json
{ "id": "<uuidv7>", "title": "Water the plants", "created_at": "2026-12-31T09:00:00.000000000Z", "done_at": "2026-12-31T10:00:00.000000000Z" }
```

`done_at` is absent while the to-do is open. Titles are trimmed, one line, 1 to 500 characters.

### `GET /api/todos`

Open to-dos oldest first, then up to 50 finished ones most recently done first. `[]` when there
are none.

### `POST /api/todos`

Body `{"title": "..."}`. Replies 201 with the new to-do. A title that is blank, too long or has
control characters is 400.

### `POST /api/todos/{id}/done`

Body `{"done": true}` or `{"done": false}`. Replies 200 with the to-do. Ticking an already
finished to-do keeps its first `done_at`. A missing `done` is 400; an unknown id is 404.

## Habits

A habit is:

```json
{ "id": "<uuidv7>", "title": "Drink water", "per_week": 7, "created_at": "2026-12-31T09:00:00.000000000Z", "days": ["2026-12-29", "2026-12-30"] }
```

`days` lists every day the habit was done, oldest first, one entry per day (the phone's own calendar
day as `YYYY-MM-DD`). `per_week` is 1 to 7. A day may be today or in the past; one day ahead of UTC
is allowed for time zones already on tomorrow, and a future date is refused.

### `GET /api/habits`

Every habit, oldest first, each with its `days`. `[]` when there are none.

### `POST /api/habits`

Body `{"title": "...", "per_week": 5}`. Replies 201 with the habit. A missing or out-of-range
`per_week`, or a bad title, is 400.

### `POST /api/habits/{id}/check`

Body `{"day": "YYYY-MM-DD", "done": true}` or `false`. Replies 200 with the habit. A day counts once
(ticking twice keeps one entry); `done: false` removes that day. A missing `done` or bad day is 400;
an unknown id is 404.

## Last done

A last-done item is:

```json
{ "id": "<uuidv7>", "title": "Water the plants", "usual_days": 5, "created_at": "2026-12-31T09:00:00.000000000Z", "days": ["2026-12-25"] }
```

`usual_days` is 0 to 3650, where 0 means it has no usual gap. `days` works like a habit's.

### `GET /api/last-done`

Every item, oldest first, each with its `days`. `[]` when there are none.

### `POST /api/last-done`

Body `{"title": "...", "usual_days": 5}` (`usual_days` may be left out, meaning 0). Replies 201 with
the item. A bad title or out-of-range gap is 400.

### `POST /api/last-done/{id}/did`

Body `{"day": "YYYY-MM-DD", "done": true}` or `false`. Replies 200 with the item. One day counts once;
`done: false` takes a mistaken tap back. A missing `done` or bad day is 400; an unknown id is 404.

## Notifications

`LOGBOOK_VAPID_KEY` holds this install's push key. Without it the subscribe and test routes answer
503 and `GET /api/push` says notifications are off.

### `GET /api/push`

```json
{ "enabled": true, "public_key": "<applicationServerKey>" }
```

When no key is set the reply is `{"enabled": false}` with no `public_key`.

### `POST /api/push/subscribe`

Body is the browser's `PushSubscription.toJSON()` without `expirationTime`:

```json
{ "endpoint": "https://...", "keys": { "p256dh": "...", "auth": "..." } }
```

The server validates it before storing; the same endpoint again replaces its keys. Replies 201
`{"subscribed": true}`. An invalid subscription is 400; no key on the install is 503.

### `POST /api/push/unsubscribe`

Body `{"endpoint": "..."}`. Replies 200 `{"subscribed": false}`. Forgetting an endpoint that is
not there is fine; a missing endpoint is 400.

### `POST /api/push/test`

Sends the test notification to every stored phone and forgets any the push service says are
gone. All phones are sent to at once and the whole send waits at most 15 seconds. Replies 200 with
`{"sent": n}`. If no send succeeded and at least one failed it is 502 plain text; no key on the
install is 503.
