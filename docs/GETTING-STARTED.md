# Getting started

To work on the app on a new machine. To only run it, see `INSTALL.md`.

**You do not need to type any of this.** Open Claude Code in an empty folder and say:

> Clone https://github.com/AutumnsGrove/logbook and set it up by following docs/GETTING-STARTED.md.
> Ask me when you need me.

## Before that
Accept the invitation to the repository on GitHub. Autumn sends it.

## For the agent
1. Install what is missing. Check first, and tell the person what you are installing.

   | Tool | Windows | Linux |
   |---|---|---|
   | git | `winget install Git.Git` | distro package |
   | Go | `winget install GoLang.Go` | go.dev/dl |
   | Node 26 | `winget install OpenJS.NodeJS` | nodejs.org |
   | pnpm | `npm install -g pnpm@10.32.1` | same |
   | GitHub CLI | `winget install GitHub.cli` | cli.github.com |
   | golangci-lint | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` | same |

   Open a new terminal afterwards, and make sure the Go bin folder (`go env GOPATH`, then `bin`) is on
   `PATH`. Go fetches the exact toolchain `go.mod` names.
2. `gh auth login`: the person finishes the sign-in in their browser.
3. Set their git identity in this clone if it is not set. Ask for the name. The repo is public, so
   suggest GitHub's private address (GitHub, Settings, Emails): `git config user.email <that>`.
4. `go run ./tools/task setup`
5. `go run ./tools/task check`
6. `go run ./tools/task dev`, and show them the page.

Without a C compiler on Windows the tests run without the race detector; CI still runs it. Docker is
not needed to develop.

## Then
Tell the agent what you want in your own words. `WORKFLOW.md` is what it does from there.
