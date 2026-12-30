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
    sudo deploy/install.sh
    sudo tailscale serve --bg --https=8906 http://127.0.0.1:8906

Check it: `curl -s http://127.0.0.1:8906/healthz` and `docker compose exec logbook /logbook doctor`.

Restore: `docker compose stop`, copy a snapshot over `data/logbook.db`, delete the `-wal` and `-shm`
files beside it, `docker compose up -d`.

Uninstall: `docker compose down`, `sudo systemctl disable --now logbook-update.path logbook-tick.timer`,
remove the unit files.

## Windows 11
**Not supported yet.** It will be a native program, not Docker: `PLATFORMS.md` has the plan. Do not
adapt the Linux steps.
The app has no features yet, so there is nothing to lose by waiting. To see it on Windows today, use
the dev stack in `GETTING-STARTED.md`.
