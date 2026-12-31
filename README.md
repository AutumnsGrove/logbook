# Logbook

<img src="design/icon/logbook.svg" width="96" height="96" alt="Logbook icon: two faded log entries and a tick that takes off as an arrow">

To-dos, habits and when you last did things.

**Status:** early. To-dos work, it installs and updates itself, and it can send Web Push
test notifications. The rest is in [PLAN.md](PLAN.md).

## Start here
| You want to | Read |
|---|---|
| Work on it (or have an agent set you up) | [docs/GETTING-STARTED.md](docs/GETTING-STARTED.md) |
| Run your own copy | [docs/INSTALL.md](docs/INSTALL.md) |
| Know how changes are made | [docs/WORKFLOW.md](docs/WORKFLOW.md) |
| Back it up or restore it | [docs/BACKUP.md](docs/BACKUP.md) |

## Run it
    go run ./tools/task dev      # throwaway data with sample to-dos, habits and last done, hot reload, opens http://localhost:5180
    go run ./tools/task build    # the real binary in bin/, serves http://127.0.0.1:8906

## Settings
| Variable | Default | What |
|---|---|---|
| `LOGBOOK_ADDR` | `127.0.0.1:8906` | loopback only |
| `LOGBOOK_DATA_DIR` | `data` | database and snapshots |
| `LOGBOOK_UPDATE_DIR` | `update-signal` | the update handshake |
| `LOGBOOK_ALLOWED_HOSTS` | none | names accepted besides loopback |
| `LOGBOOK_FRAME_ORIGINS` | none | who may frame it, such as Atrium |
| `LOGBOOK_LOG_FILE` | none (console) | where the log goes when there is no console, as on Windows |
| `LOGBOOK_UPDATE_TAG` | `latest` | updater only: another image tag or release, for testing rollback |
| `LOGBOOK_VAPID_KEY` | none | Web Push private key from `logbook pushkey`; empty turns notifications off |
| `LOGBOOK_BACKUP_REMOTE` | `r2logbook:logbook-backups` | nightly backup target (an rclone remote; its credentials stay in rclone's config) |

`logbook --env-file <path> serve` reads these from a file; a variable already set wins.

Make a notification key for a new install with `go run ./cmd/logbook pushkey` (in the image,
`/logbook pushkey`), and keep the output only in `.env`.

## The icon
Two past entries, faded, and the newest one ticked off and taking off. The art is in
`design/icon/`, and [its notes](design/icon/README.md) say how to render it again. The app ships it
as the tab icon and the Home Screen icon.

## Layout
| Path | What |
|---|---|
| `cmd/`, `internal/` | the Go server |
| `web/` | the SvelteKit app |
| `design/icon/` | the icon masters |
| `mockups/` | screen designs and icon options |
| `deploy/` | install scripts, update watchers and backup units for Linux and Windows, Meridian snippets |
| `tools/task/` | checks, builds and the dev stack, on Linux and Windows |

## Check it
    go run ./tools/task check
Needs Go, Node, pnpm and golangci-lint. MIT licence.
