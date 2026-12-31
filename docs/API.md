# API

The shape of every endpoint the app calls. The one typed client is `web/src/lib/api.ts`:
components import from it and never call `fetch` (`internal/invariants` checks this). Only Autumn
edits `api.ts` (decision 49); each endpoint lands in the same pull request as its function there and
its row here.

Rules for all of them:

- Loopback and the tailnet only. The Host and Origin guards apply to everything except `/healthz`.
- Nothing under `/api` or `/healthz` is ever cached (`Cache-Control: no-store`).
- Times are UTC ISO 8601 strings. Ids are unique across installs, never a bare row counter.
- A 400 reply is plain text saying how to fix the request. Today `api.ts` still throws
  `The server answered <status>.` for any failure; the to-dos slice (#15) changes it to show that text.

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
