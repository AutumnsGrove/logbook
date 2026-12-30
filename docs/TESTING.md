# Testing

Test first, three routes (happy, bad, sad). No sleeping, no network beyond `httptest`.

| Layer | Where |
|---|---|
| Server, settings, database, update signals | beside the code |
| Update watcher | `deploy/watcher/test.sh`, with fake `docker` and `curl` |
| Frontend logic | Vitest |
| Browser | Playwright with axe, in Chromium and WebKit: arrives with the first real screen |
| Task runner | `tools/task`, beside the code |
| Repo rules | `internal/invariants` |
| Fuzz | every parser and validator, with seeds |

Coverage floors: set with the first package that decides safety.

CI runs the tests on Linux (with `-race`) and Windows. The update watcher test is Linux only.
