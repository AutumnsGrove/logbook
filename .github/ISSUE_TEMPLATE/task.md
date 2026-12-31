---
name: Task
about: One piece of work, one branch, one pull request.
---

## What
A sentence on the change.

## Why
Who asked and why it matters. Note anything the other person should weigh in on.

## Done when
- [ ] The change is in and `go run ./tools/task check` is green.
- [ ] Anything a person can see has been seen running by whoever asked.
- [ ] Docs changed in the same pull request.

## Owner and area
Assignee is the owner. Add one area label: `backend`, `frontend`, `infra` or `docs`.

## Blocked by
Nothing, or `#<n>`.

## Watch out
Delete what does not apply: migrations, deletes, outbound calls, secrets, workflows, none of these.
Synthetic examples only: never real tasks, places, times, hostnames or tailnet names.
