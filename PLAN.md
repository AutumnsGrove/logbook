# Plan

## Intake
- Name: Logbook
- One sentence: To-dos, habits and when you last did things.
- Homelab doc: homelab/docs/logbook.md
- Port: 8906 (reserved 2026-12-28)
- People: Autumn and Arturo, each with their own install and data (`docs/COLLABORATION.md`)
- Platforms: Linux and Windows 11; iPhone and Android (`docs/PLATFORMS.md`)
- Backend: Go
- Frontend: SvelteKit
- Data: tasks and their history in SQLite: irreplaceable
- Backup: none yet, because there is nothing to lose. Before the first real data, each person gets a
  bucket of their own in their own Cloudflare account (house sheet 8.5)
- Exposure: loopback + tailscale serve
- Identity lock: Host + Origin. Revisit before real data
- Outbound calls: none today. Planned: model calls, so task text leaves the machine; maybe push
- Secrets: none yet. Planned: each install's own model key, in `.env`
- Models/providers: none yet. Planned: Nova (`github.com/AutumnsGrove/nova`), OpenRouter
- Irreversible actions in the UI: deleting anything confirms first
- Limits: request timeouts 30 s (set); `mem_limit` 128m / `memswap_limit` 192m (a guess, measure on
  the box). Size limits: with the features
- Mockups: superseded 2026-12-30; a design session comes first
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes (manifest, icons, shell worker)
- Post-boot check: check_docker_health + check_http http://localhost:8906/healthz
- Cloudflare Worker: no
- Licence: MIT

## What it is
One place for three kinds of thing: a to-do, a habit you want to keep, and a "last done" item such
as watering the plants. It may take over from the older ProjectReminder project, which is on hold.

## Direction (2026-12-30, not yet designed)
An intuitive dashboard where agents act behind the scenes. You describe a task in your own words,
with its time, place and so on, and the rest flows from that in one gesture. Nova's Go packages
supply the models: text generation, embeddings and decision models. What the agents may do on their
own, and what needs a tap, is for the design session.

## Slices
| Slice | State |
|---|---|
| 0 Skeleton and rules | done |
| 1 A way in | written, not yet run on the box |
| 2 Update handshake and image publishing | written, not yet run on the box |
| 3 Data layer | empty database, snapshot and doctor |
| 4 Meridian and homelab | snippets and doc written, not installed |
| 5 Backups | before real data |
| Working together: two people, Windows, dev stack | this change |
| Design session with both people, new mockups | next |
| Windows release, install and in-app updater | next, before the design work adds features |
| 6 The product | after the design |

## Open
See `docs/OPEN-QUESTIONS.md`.
