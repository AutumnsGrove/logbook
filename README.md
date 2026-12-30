# Logbook

To-dos, habits and when you last did things.

**Status:** the skeleton. It serves a page, keeps an empty database, and can update itself. The
features are not built yet: see [PLAN.md](PLAN.md).

## Start here
| You want to | Read |
|---|---|
| Work on it (or have an agent set you up) | [docs/GETTING-STARTED.md](docs/GETTING-STARTED.md) |
| Run your own copy | [docs/INSTALL.md](docs/INSTALL.md) |
| Know how changes are made | [docs/WORKFLOW.md](docs/WORKFLOW.md) |

## Run it
    go run ./tools/task dev      # throwaway data, hot reload, opens http://localhost:5173
    go run ./tools/task build    # the real binary in bin/, serves http://127.0.0.1:8906

## Settings
| Variable | Default | What |
|---|---|---|
| `LOGBOOK_ADDR` | `127.0.0.1:8906` | loopback only |
| `LOGBOOK_DATA_DIR` | `data` | database and snapshots |
| `LOGBOOK_UPDATE_DIR` | `update-signal` | the update handshake |
| `LOGBOOK_ALLOWED_HOSTS` | none | names accepted besides loopback |
| `LOGBOOK_FRAME_ORIGINS` | none | who may frame it, such as Atrium |

## Layout
| Path | What |
|---|---|
| `cmd/`, `internal/` | the Go server |
| `web/` | the SvelteKit app |
| `deploy/` | install script, update watcher, Meridian snippets |
| `tools/task/` | checks, builds and the dev stack, on Linux and Windows |

## Check it
    go run ./tools/task check
Needs Go, Node, pnpm and golangci-lint. MIT licence.
