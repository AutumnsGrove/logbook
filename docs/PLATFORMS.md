# Platforms

## What must work
| | Autumn | Arturo |
|---|---|---|
| Develop | Linux | Windows 11, no WSL assumed |
| Run | Linux board, Docker | Windows 11, Docker Desktop |
| Reach it | Tailscale serve | Tailscale serve |
| Phone | iPhone (Safari, Home Screen app) | Android (Chrome, installed app) |
| Extras | Meridian, watchers | none: assume no Meridian |

## Rules for code and tooling
- Developer chores go in `tools/task` (Go), never a new shell script or Makefile-only target.
- Build paths with `filepath`. Every location is a setting (`README.md`), never a fixed path.
- Windows has no Unix file modes. Do not fail a check there on mode bits.
- Line endings are LF everywhere (`.gitattributes`).
- A test or script that only makes sense on Linux says so and is skipped elsewhere.
- CI runs the checks and a build on Windows as well as Linux.

## Rules for the interface
- Standard web APIs only. Anything one platform lacks needs a fallback that works on both.
- Accessibility matters on both: 44 px targets, focus rings, reduced motion, state never by colour
  alone, labels a screen reader can read (VoiceOver and TalkBack).
- Test browsers in both engines: Chromium for Android, WebKit for iPhone.

## Running on Windows: planned, not built
None of this has been run yet. The Linux compose file is not known to work on Windows.
- **Data** goes in a Docker named volume, not a folder bind mount: SQLite can corrupt over the
  Windows-to-Linux file bridge.
- **Networking** is open: see `OPEN-QUESTIONS.md`.
- **Updates** work like the board: the app writes a request, and a PowerShell script run by Task
  Scheduler pulls by digest, snapshots first, waits for health and rolls back. It ports
  `deploy/watcher/update.sh` with its tests.
- **Start on boot** needs Docker Desktop set to start at sign-in, and the machine to sign in.
- **Backups** go to Arturo's own Cloudflare account.
