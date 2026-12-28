# Install

First time, on the box:

    git clone https://github.com/AutumnsGrove/logbook ~/Logbook
    cd ~/Logbook
    cp .env.example .env && chmod 600 .env      # set LOGBOOK_ALLOWED_HOSTS
    sudo deploy/install.sh
    sudo tailscale serve --bg --https=8906 http://127.0.0.1:8906

The image package on GHCR must be public, because the box and the watcher pull without a login.

Check it: `curl -s http://127.0.0.1:8906/healthz` and `docker compose exec logbook /logbook doctor`.

Restore: `docker compose stop`, copy a snapshot over `data/logbook.db`, delete the `-wal` and `-shm`
files beside it, `docker compose up -d`.

Uninstall: `docker compose down`, `sudo systemctl disable --now logbook-update.path logbook-tick.timer`,
remove the unit files.
