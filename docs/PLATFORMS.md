# Platforms

## What must work
| | Autumn | Arturo |
|---|---|---|
| Develop | Linux | Windows 11, no WSL assumed |
| Run | Linux board, Docker | Windows 11, native `.exe`, no Docker |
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

## Running on Windows: built, not yet proved
The same Go code as the board, packaged a second way (`INSTALL.md`). CI tests the updater; the
release, the scheduled tasks and the phone have not been tried yet.

- **Why not Docker:** Docker Desktop runs only while a Windows user is signed in, its host
  networking is opt-in and had a reported restart bug, and SQLite on a Windows folder mount can
  corrupt.
- **Publishing:** GitHub Actions builds the `.exe` and its checksum on every merge to `main`, in the
  same run that publishes the image, with the same version string, as a GitHub release.
- **Running:** a Task Scheduler task starts it at boot as LOCAL SERVICE, with nobody signed in. It listens on `127.0.0.1` like the board, so no rule needs an exception.
- **Updating:** from inside the app, the same buttons and signal files as the board. A PowerShell
  script run by Task Scheduler downloads the release, checks its checksum, snapshots the database,
  stops the app, swaps the file, waits for health and rolls back if that fails. It ports
  `deploy/watcher/update.sh` with its tests. It runs as SYSTEM, so the program and scripts live where
  only an administrator can write; the app can only ask it for "latest".
- **Reaching it:** Tailscale with "Run unattended" on, and `tailscale serve --bg`.
- **Testing:** the Windows CI job runs the real binary and the updater script.
- **Backups** go to Arturo's own Cloudflare account.
