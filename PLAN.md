# Plan

## Intake
- Name: Tracker
- One sentence: To-dos, habits and when you last did things.
- Homelab doc: homelab/docs/tracker.md
- Port: 8906 (reserved 2026-12-28)
- Backend: Go
- Frontend: SvelteKit
- Data: tasks and their history in SQLite: irreplaceable
- Backup: none yet, because there is nothing to lose. A bucket of its own before the first real data
  (house sheet 8.5)
- Exposure: loopback + tailscale serve
- Identity lock: Host + Origin. Revisit before real data
- Outbound calls: none
- Secrets: none yet
- Models/providers: none
- Irreversible actions in the UI: deleting anything confirms first
- Limits: request timeouts 30 s (set); `mem_limit` 128m / `memswap_limit` 192m (a guess, measure on
  the box). Size limits: with the features
- Mockups: none yet. They come before the first screen
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes (manifest, icons, shell worker)
- Post-boot check: check_docker_health + check_http http://localhost:8906/healthz
- Cloudflare Worker: no
- Licence: MIT

## What it is
One place for three kinds of thing: a to-do, a habit you want to keep, and a "last done" item such
as watering the plants. It may take over from the older ProjectReminder project, which is on hold.

## Slices
| Slice | State |
|---|---|
| 0 Skeleton and rules | done |
| 1 A way in | written, not yet run on the box |
| 2 Update handshake and image publishing | written, not yet run on the box |
| 3 Data layer | empty database, snapshot and doctor |
| 4 Meridian and homelab | snippets and doc written, not installed |
| 5 Backups | before real data |
| Mockups | next |
| 6 The product | |

## Open
- A better name, if one turns up.
- Reminders: whether the phone should be notified, and how.
