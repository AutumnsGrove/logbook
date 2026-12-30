# Decisions

Appended, never edited.

1. 2026-12-28: its own repo and app, not a screen inside the desktop. The desktop frames it.
2. 2026-12-28: the household shape from `homelab/docs/project-start.md`, on port 8906.
3. 2026-12-28: host networking, so the loopback rule is literally true inside the container.
4. 2026-12-28: the mockups in `mockups/` are the UI: four tabs (Today, To-dos, Habits, Last done)
   and one add sheet for all three kinds.
5. 2026-12-28: a habit counts times per week, not a streak, so one missed day resets nothing.
6. 2026-12-28: a "last done" item may have a usual gap, and is marked in words and amber once it is
   past. Phone notifications are still open.
7. 2026-12-28: renamed Tracker to Logbook. The old name was a working name.
8. 2026-12-30 (Autumn): Arturo is a central collaborator. Design, scaffolding, solutions, taste and
   critique come from either of them.
9. 2026-12-30 (Autumn): when they disagree, the agent records both views and asks them; Autumn breaks
   a tie.
10. 2026-12-30 (Autumn): the author's agent merges, once CI is green, the review is answered and the
    person driving has seen it and said yes. Replaces "she merges in the UI".
11. 2026-12-30 (Autumn): two separate installs with separate data, keys and backups. Sharing later
    must stay possible.
12. 2026-12-30 (Autumn): Linux and Windows from the start. Windows development is native; Windows
    running is Docker Desktop with an updater like the board's.
13. 2026-12-30 (Autumn): models come through Nova, each install with its own key.
14. 2026-12-30 (Autumn): the 2026-12-28 mockups are superseded, so decision 4 no longer holds. A
    design session comes first.
15. 2026-12-30: chores moved from Make and bash into `tools/task` (Go) so they run on Windows. The
    Makefile only calls it.
16. 2026-12-30: `AGENTS.md` holds all the rules and `CLAUDE.md` imports it, because Pi and Claude Code
    must read the same thing. The house sheet splits them; this repo does not.
17. 2026-12-30: the name stays "Logbook" until a new one is chosen.
18. 2026-12-30 (Autumn): on Windows the app runs as a native `.exe`, not in Docker Desktop, which
    needs a signed-in user. This replaces the running part of decision 12. The board stays on Docker.
    Both builds are published by GitHub Actions, and both update from inside the app.
19. 2026-12-30 (Autumn): notifications use Web Push for both people, through `@autumnsgrove/shell`.
    No Telegram or other second channel for now. Location reminders are left for later: a web app
    cannot watch location in the background.
20. 2026-12-30 (Autumn): a working version first, today, with basic to-dos, install on both devices
    and updates from inside the app. Iterate from there.
