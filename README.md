# Tracker

To-dos, habits and when you last did things.

**Status:** the skeleton. It serves a page, keeps an empty database, and can update itself. The
features are not built yet: see [PLAN.md](PLAN.md).

## Run it
    make build
    ./bin/tracker            # http://127.0.0.1:8906

## Settings
| Variable | Default | What |
|---|---|---|
| `TRACKER_ADDR` | `127.0.0.1:8906` | loopback only |
| `TRACKER_DATA_DIR` | `data` | database and snapshots |
| `TRACKER_UPDATE_DIR` | `update-signal` | the update handshake |
| `TRACKER_ALLOWED_HOSTS` | none | names accepted besides loopback |
| `TRACKER_FRAME_ORIGINS` | none | who may frame it, such as the desktop |

## Layout
| Path | What |
|---|---|
| `cmd/`, `internal/` | the Go server |
| `web/` | the SvelteKit app |
| `deploy/` | install script, update watcher, Meridian snippets |

## Check it
    make check
Needs Go, Node, pnpm and golangci-lint. MIT licence.
