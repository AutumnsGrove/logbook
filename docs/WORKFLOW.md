# Workflow

Every change goes the same way, whoever asks and whichever harness runs it. The person driving
describes what they want; the agent does the rest and asks only for decisions that are theirs.

## 0. Pick the work
Issues in this repository are the shared task list, and the Logbook project board is the kanban
view of them (decision 50).

- Every piece is one issue: what it is, why, what done means, who owns it (the assignee) and its
  area (`backend`, `frontend`, `infra` or `docs`).
- Take the issue, say so in a comment, and move it to In progress on the board. If it waits on
  another issue, the issue says `Blocked by #<n>` and stays in Backlog.
- One issue, one branch, one pull request, and the pull request body says `Closes #<n>`.
- Merging closes the issue; move the board card to Done if GitHub did not.
- Issues are public: synthetic examples only, never real tasks, places, times, hostnames or
  tailnet names.

## 1. Start
    git fetch origin
    git switch -c <type>/<short-topic> origin/main

Read what `AGENTS.md` lists. Check `docs/OPEN-QUESTIONS.md` and `docs/DECISIONS.md` for anything the
request contradicts (`docs/COLLABORATION.md` says what to do then). Ask your questions now, with
your harness's question tool, before building.

## 2. Build
Test first: watch it fail for the right reason. Happy, bad and sad routes. Commit each green step.

    go run ./tools/task check        # everything CI requires

## 3. Show it
After any change a person can see, **do not stop at a passing test**. Start the dev stack in the
background and put it in front of them:

    go run ./tools/task dev          # opens http://localhost:5173

- It uses throwaway data in `data-dev/`. For real data, ask first, then pass a snapshot:
  `go run ./tools/task dev --from <snapshot.db>`. It is copied, never opened in place.
- On their own machine the browser opens by itself. In a cloud session it cannot: take screenshots
  with Playwright at phone and desktop widths and send those.
- Say what changed and where to look, then ask for comments. Loop until they are happy.
- Simulated data: the change that adds a table also adds synthetic rows for the dev stack.

## 4. Open a pull request
    git push -u origin HEAD
    gh pr create --base main --title "<type>: <what>" --body-file <file>

Fill in `.github/pull_request_template.md`.

## 5. Watch it
CI (`go`, `web`, `guard`, `windows`) and pi-review run on every push. Watch with the best thing your
harness has:

| Harness | How |
|---|---|
| Claude Code on the web | `subscribe_pr_activity`, then end your turn |
| Pi | its pull request subscribe tool |
| Claude Code desktop or terminal | a background command: `gh pr checks <n> --watch --interval 30` |

With the background command, when it finishes also read what was written:

    gh api repos/AutumnsGrove/logbook/pulls/<n>/reviews
    gh api repos/AutumnsGrove/logbook/pulls/<n>/comments
    gh api repos/AutumnsGrove/logbook/issues/<n>/comments

pi-review runs for any non-bot author on a branch in this repository. It does not review forks or
drafts. Comment `@pi` on the pull request to ask it again.

## 6. Answer the review
Wait for the review to finish, then fix every finding or reply saying why not. Push once. Repeat
until CI is green and the review raises nothing new. Its findings are advice: check them.

## 7. Merge
All of these, then merge:
- CI is green and every review finding is fixed or answered.
- The person driving has seen it running, or the change has nothing to see.
- They said yes to merging, after you told them what goes in.
- No open question in `docs/OPEN-QUESTIONS.md` blocks it.

    gh api -X PUT repos/AutumnsGrove/logbook/pulls/<n>/merge -f merge_method=rebase

`main` keeps a linear history, so always rebase. Then check the publish run:
`gh run list --workflow docker-publish.yml --limit 1`. Each person updates their own copy
(`docs/UPDATE.md`).
