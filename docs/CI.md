# CI

`ci.yml` on pushes to `main` and pull requests: `go`, `web`, `e2e`, `guard`, `windows`. Each step
calls `tools/task`, except the lint action, staticcheck and installing the test browsers. `docker-publish.yml` on `main`
builds both architectures, scans with Trivy and only then moves `:latest`. `pi-review.yml` reviews
pull requests and needs its API key secret. It reviews any non-bot author's branch in this repo,
not forks or drafts.

`main` is protected: `go`, `web` and `guard` must pass, history is linear, no force-push.

Public repo, public logs: synthetic data only. Actions are pinned by commit SHA.

`e2e` is not yet a required check on `main`.

Not there yet, against the house sheet: `coverage`, `drift`, `codeql`, `deps`.
