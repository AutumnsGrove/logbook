# Testing

Test first, three routes (happy, bad, sad). No sleeping, no network beyond `httptest`.

| Layer | Where |
|---|---|
| Server, settings, database, update signals | beside the code |
| Update watcher, Linux | `deploy/watcher/test.sh`, with fake `docker` and `curl` |
| Update watcher, Windows | `deploy/windows/test.ps1`, with real binaries and a fake release |
| Frontend logic | Vitest |
| Browser | Playwright with axe in `web/e2e`, against the real binary: `go run ./tools/task e2e`. Chromium at phone and computer size; CI adds WebKit at phone size. The same journeys run against the hosted copy's Worker over local HTTPS: `go run ./tools/task e2e-hosted` (`@board` marks the ones only a copy on a machine has) |
| Hosted Worker | `worker/test`, Vitest inside workerd with a local D1: `go run ./tools/task worker-check` |
| Task runner | `tools/task`, beside the code |
| Weighting benchmark scoring | `internal/weightbench`; the live model run is `tools/bench` and is never part of CI |
| Repo rules | `internal/invariants` |
| Fuzz | every parser and validator, with seeds |

Coverage floors: set with the first package that decides safety.

CI runs the tests on Linux (with `-race`) and Windows. Each update watcher test runs only on its own system.
