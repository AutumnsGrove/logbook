# Install

Running your own copy. To work on the code instead, see `GETTING-STARTED.md`.

**You can hand this to an agent:** "Install Logbook from https://github.com/AutumnsGrove/logbook by
following docs/INSTALL.md." An agent doing that follows the section for the machine, never prints or
commits a secret, and stops to ask where a step needs the person (sign-ins, `sudo`, settings in an
app). Then it runs the check at the end of the section.

The image package on GHCR must be public, because both machines pull without a login.

## Linux (the board)
    git clone https://github.com/AutumnsGrove/logbook ~/Logbook
    cd ~/Logbook
    cp .env.example .env && chmod 600 .env      # set LOGBOOK_ALLOWED_HOSTS
    # optional model helper: set `LOGBOOK_MODEL_KEY=` to your own OpenRouter key
    # optional notifications: add `LOGBOOK_VAPID_KEY=` from `docker run --rm ghcr.io/autumnsgrove/logbook:latest pushkey`
    sudo deploy/install.sh
    sudo tailscale serve --bg --https=8906 http://127.0.0.1:8906

Check it: `curl -s http://127.0.0.1:8906/healthz` and `docker compose exec logbook /logbook doctor`.

The installer also enables a nightly backup (`logbook-backup.timer`). It needs `rclone` and a
remote named `r2logbook` pointing at your own bucket; see [BACKUP.md](BACKUP.md). Until that is set
up, `doctor` warns that no backup has run and the timer will fail; keep test data only.

Restore: `docker compose stop`, copy a snapshot over `data/logbook.db`, delete the `-wal` and `-shm`
files beside it, `docker compose up -d`.

Uninstall: `docker compose down`, `sudo systemctl disable --now logbook-update.path logbook-tick.timer logbook-backup.timer`,
remove the unit files.

## Windows 11
A native program, not Docker. **New: not yet proved on a real machine.** Use test data only. You need
git, and Tailscale signed in with "Run unattended" on.

    git clone https://github.com/AutumnsGrove/logbook $HOME\Logbook
    cd $HOME\Logbook

Then, in PowerShell opened with **Run as administrator**, in that folder:

    powershell -ExecutionPolicy Bypass -File deploy\windows\install.ps1
    tailscale serve --bg --https=8906 http://127.0.0.1:8906

The first time on a tailnet, `tailscale serve` prints a link that switches Serve on, and waits.

The installer downloads the newest release and checks its checksum. To install a program you built yourself
(`go run ./tools/task build`), add `-FromFile bin\logbook.exe`; Update then replaces it with the
newest release.

| What | Where |
|---|---|
| Program, updater, settings (`.env`) | `C:\Program Files\Logbook` |
| Database, snapshots, logs | `C:\ProgramData\Logbook` |
| Tasks | `Logbook` (LOCAL SERVICE) and `Logbook Updater` (SYSTEM) in Task Scheduler |

Check it: `curl.exe -s http://127.0.0.1:8906/healthz`. A sleeping PC answers nobody.

Stop it: stop `Logbook Updater` first, then `Logbook`, or the updater starts it again.

Restore: stop both, copy a snapshot over `data\logbook.db`, delete the `-wal` and `-shm` files beside
it, start both.

Uninstall: as administrator, `& "C:\Program Files\Logbook\uninstall.ps1"`. Your data stays unless you
add `-RemoveData`.

An update replaces the program, not the two scripts. When they change, pull and run `install.ps1`
again; your settings and data are kept.
