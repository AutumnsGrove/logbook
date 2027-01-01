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
- Backup: Autumn's board backs up nightly to its own R2 bucket `logbook-backups` since 2026-12-31
  (`docs/BACKUP.md`). Arturo's Windows copy still needs its own bucket in his own Cloudflare account
  (#28); keep to test data until it lands.
- Exposure: loopback + tailscale serve
- Identity lock: Host + Origin. Revisit before real data
- Outbound calls: Web Push to the phone's push service, only when notifications are on (a test,
  or one a day about what got done). With a model key: what is typed when adding, and weights chosen
  before, go to OpenRouter
- Secrets: the Web Push key and each install's own model key, both optional, in `.env`
- Models/providers: Nova (`github.com/AutumnsGrove/nova`) to OpenRouter, capped at $5 a month
- Irreversible actions in the UI: deleting anything confirms first
- Limits: request timeouts 30 s (set); `mem_limit` 128m / `memswap_limit` 192m (a guess, measure on
  the box). Size limits: with the features
- Mockups: the 2026-12-30 set in `mockups/2026-12-30/`, in light and dark
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes (manifest, icons, shell worker)
- Post-boot check: check_docker_health + check_http http://localhost:8906/healthz
- Cloudflare Worker: no
- Licence: MIT

## What it is
One place for three kinds of thing: a to-do, a habit you want to keep, and a "last done" item such
as watering the plants. It may take over from the older ProjectReminder project, which is on hold.

## Direction (2026-12-30, designed; interface and model helper built 2026-12-31)
An intuitive dashboard where a light assistant helps behind the scenes, one that suggests and never
acts on its own (`docs/DECISIONS.md` 27). You say what you want to get done in your own words and,
in an interview, it asks a few questions and arranges your words into the item. Nova's Go packages
supply the models: text generation, embeddings and decision models. Arturo's direction: yearly
goals, movable widgets with pinned items, a monthly check-in and motivation (decisions 22 to 26).
The design session is done: `mockups/2026-12-30/` draws the add gesture, the dashboard, a yearly
goal, the monthly check-in, settings and the extra states, in light and dark.

## Slices
| Slice | State |
|---|---|
| 0 to 2 Skeleton, a way in, update handshake, image publishing | written, not yet run on the board |
| Working together: two people, Windows, dev stack | done |
| Web Push in `@autumnsgrove/shell` | merged, not yet tried on a phone |
| Design session 2026-12-30: add gesture, dashboard, goals, check-in, settings | done, mockups drawn |
| The interface from the mockups, with its backend (decision 51) | built; not tried on a real phone |
| The model helper (decisions 55 to 58) | built; weighting prompt v4 scored 90.6% dev and 79.3% holdout on the bench (`docs/BENCH.md`); needs each install's key |

## First working version (2026-12-30)
Tonight's agenda: `docs/handoffs/2026-12-30-tonight.md`.
In this order. Each is its own pull request, and each ends with something a person can try. Plain
screens for now; the 2026-12-30 mockups are the reference for the build after. **Test data only**
until backups exist.

| Step | Done when |
|---|---|
| A. To-dos | add one, see the list, tick it off, on a phone |
| B. Install on the board | on Autumn's iPhone, and a later change arrives through the Update button |
| C. Windows release, install and updater | the same on Arturo's machine and Android phone |
| D. Notification test | a button sends a notification to each phone |

After that: backups, then the rest of the product built from the 2026-12-30 mockups.

## Open
See `docs/OPEN-QUESTIONS.md`.
