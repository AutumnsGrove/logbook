# Updates

The app writes a file in `update-signal/`; a systemd unit on the box does the work
(`deploy/watcher/update.sh`, copied from Warbler). It only ever pulls
`ghcr.io/autumnsgrove/logbook` by digest, snapshots the database first, waits for health, and on
failure puts back both the old image and the snapshot.

By hand: `sudo systemctl start logbook-update.service`, then `cat update-signal/result` and
`journalctl -u logbook-update.service`.

## Windows
The same buttons and signal files. `deploy/windows/update.ps1` runs as the `Logbook Updater` task and
looks for a signal every 2 seconds. It only downloads from this repository's GitHub releases, checks
the SHA-256, snapshots the database, swaps the program, waits for `/healthz` to report the new
version, and on failure puts back both the old program and the snapshot.

By hand, as administrator: `& "C:\Program Files\Logbook\update.ps1"`, then read
`C:\ProgramData\Logbook\update-signal\result`.
