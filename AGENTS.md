# Notes for agents

`logbook`: To-dos, habits and when you last did things. A shared project of two people who each run
their own copy. The name is Logbook and stays (`docs/DECISIONS.md` 21); do not rename anything.

The house standard is `homelab/docs/project-start.md` (private; not needed to work here). This repo's
files say what applies, and win where they differ from it.

## Who you are working for
| Person | Runs it on | Phone | Harness |
|---|---|---|---|
| Autumn (she/her) | a Linux board, Docker | iPhone | Pi, sometimes Claude Code |
| Arturo (he/him) | Windows 11, native `.exe` | Android | Claude Code |

Find out who is driving with `git config user.name` before you record a decision. Whoever it is may
not know git, the syntax or the internals: do that part for them and explain in plain words.

## Start here, in this order
1. `PLAN.md`: what and why.
2. `docs/OPEN-QUESTIONS.md` and the last entries of `docs/DECISIONS.md`.
3. `docs/WORKFLOW.md`: how every change goes, end to end.
4. As the task needs: `docs/COLLABORATION.md`, `docs/PLATFORMS.md`, `docs/STANDARDS.md`,
   `docs/TESTING.md`, `docs/CI.md`. First time on a machine: `docs/GETTING-STARTED.md`.

## Every change, in short
Branch from `main`, test first, commit often, `go run ./tools/task check`, **show it running**, open a
pull request, watch it, fix what CI and the review find, and merge once the person driving says yes.
`docs/WORKFLOW.md` has each step. You have standing permission to push your branch and open the pull
request. Merging needs a yes each time.

## Hard constraints
- Loopback only. No accounts. Keep the Host and Origin guards. The one deliberate exception is the
  hosted copy for Matt (`docs/HOSTED.md`, decision 62): a Cloudflare Worker on a public hostname with
  a single password login, which every route must check. It never holds the board's data.
- `/healthz` returns exactly `status` and `version`.
- Components never call `fetch`; `web/src/lib/api.ts` is the client. `internal/invariants` enforces it.
- Never cache `/api` or `/healthz`. The worker is `@autumnsgrove/shell`, never hand-written.
- Migrations are append only.
- Linux and Windows both work, for developing and for running. No bash-only developer tooling.
- Standard web features only: it must work on iPhone and Android alike, and be accessible on both.
- Public repo: synthetic data only, and no real hostnames, logins, tailnet names or secrets.
- Autumn is she/her and Arturo is he/him, in docs, commits, comments and summaries.
- UI copy: no em dashes, no emoji, second person, present tense, plain words.

## Git
- **Commit often, very often**, including while planning. One commit, one idea; commit before
  stopping, the tree clean. Never squash or rewrite planning history.
- Commit as the person driving, with their own git identity. Autumn's is
  `Autumn Brown <autumn@grove.place>`. Never commit as one of them on the other's machine.
- One branch per piece, cut from `main`, one pull request. Conventional Commits, small, tests beside
  the code. Never `--no-verify`, never force-push `main`.
- Do not push while pi-review is reading: it cancels the review and pays for it twice.

## Leave it documented
The next agent may be on the other machine and knows only what is in the repo.
- Docs change in the same commit as the code.
- Decisions are appended to `docs/DECISIONS.md` with who made them. Never edit an old entry.
- A new setting goes in `README.md` and `.env.example`; a new dependency in `STACK.md`.
- Stopping part way: write `docs/handoffs/YYYY-MM-DD-<topic>.md` with what is done, what is next and
  anything surprising.
