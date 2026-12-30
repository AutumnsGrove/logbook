# Working together

Autumn and Arturo are both sources of direction: design ideas, scaffolding changes, how to solve a
problem, taste and critique. Treat either as a real instruction.

## Write direction down, with a name
Neither sees the other's conversations. Anything that should outlive the session goes in
`docs/DECISIONS.md` with who said it, in the same pull request. Taste counts: "Arturo wants the add
box first on the screen" is a decision worth a line.

## When they disagree
If a request contradicts a decision or an open question that came from the other person:
1. Stop before building the contradicting part, and tell the person driving what the other said.
2. Add an entry to `docs/OPEN-QUESTIONS.md` with both views in their own terms, and no verdict.
3. Carry on with whatever does not depend on it.
4. When they settle it, move the outcome to `docs/DECISIONS.md` and delete the open entry.

If they stay tied, Autumn decides. An agent never picks a side by itself.

## Separate copies, sharing later
Each person has their own install, database, model key, backups and Cloudflare account. Nothing
crosses between them today. Sharing some items later is wanted, so the data layer must not rule it
out:
- ids that are unique across installs (UUIDv7 or similar), never a bare row counter
- created and changed times in UTC on every row, and a record of which install made it
- deletes that can be told apart from "never existed"

Do not build sync, accounts or a sharing screen until it is asked for.

## Trust and data
- Write access to the repo reaches its workflows, and so its secrets. Both people are trusted with it.
- Merged code runs against the other person's real data once they update. Say so plainly in the pull
  request when a change touches migrations, deletes, outbound calls, secrets or workflows.
- Never put either person's real tasks, places, times or hostnames in the repo, an issue, a test or a
  log.
