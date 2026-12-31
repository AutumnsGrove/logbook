# Backups

Logbook's irreplaceable data is one SQLite file: `data/logbook.db` (to-dos, and everything that joins
it later). Each install backs up to **its own** Cloudflare R2 bucket, before it holds real data (house
standard §8.5). The board's backup is on the Linux host described here; Arturo's Windows copy gets the
same shape in its own bucket (#28).

## What a night does

`deploy/backup/backup.sh` runs as the deploy user (`logbook-backup.service`,
`logbook-backup.timer`) at **03:20 local time with up to 10 minutes of jitter** (`Persistent=true`):

1. **Guard.** `data/logbook.db` must exist. A missing data volume is a lost disk, not an empty list,
   and the script refuses to run over the good copy in R2.
2. **Snapshot.** Through the running container:
   `docker compose exec -T logbook /logbook snapshot -out backups/nightly.db`. That is `VACUUM INTO`,
   then the copy is checked (`PRAGMA integrity_check` and its to-do count, opened read-only). The
   file name is deliberately not the watcher's `pre-update.db`.
3. **Local retention.** The snapshot becomes `data/backups/logbook-YYYY-MM-DD.db`, and the newest 30
   dated snapshots are kept on the box. Pruning happens before anything remote, so an unreachable
   bucket cannot let them pile up.
4. **Upload.** `rclone copyto` to `<remote>/db/logbook-YYYY-MM-DD.db`, then the snapshot is read back
   and its SHA-256 compared: an upload that reported success is not a backup until the bytes match.
5. **Remote retention.** The newest 30 dated snapshots stay in `<remote>/db/`; older ones are deleted
   only after tonight's snapshot verified.
6. **Heartbeat.** `data/backups/heartbeat` (UTC) is written only on success. `logbook doctor` warns
   `none yet` on a fresh box and fails when the heartbeat is older than 48 hours or unreadable.

A failure exits non-zero, explains itself in the journal, uploads no snapshot it could not verify and
leaves the heartbeat alone.

## Bucket, token and rclone

Made with the `cf` CLI on 2026-12-31, the same pattern as Parcel and Glimmer:

- R2 bucket **`logbook-backups`** in Autumn's Cloudflare account.
- An account API token named `logbook-backups`, scoped to `logbook-backups` only, with **Workers R2
  Storage Bucket Item Write** (read and write objects). The token's `id` is the S3 Access Key ID and
  the **SHA-256 hex digest of the token value** is the Secret Access Key.
- **rclone remote `r2logbook`** in the deploy user's `~/.config/rclone/rclone.conf` (mode `0600`):

```ini
[r2logbook]
type = s3
provider = Cloudflare
access_key_id = <token id>
secret_access_key = <sha256 of the token value>
endpoint = https://<account id>.r2.cloudflarestorage.com
acl = private
no_check_bucket = true
```

The credentials live only in the rclone config (not in this repo, the image or `.env`). `.env` names
the target with no secret: `LOGBOOK_BACKUP_REMOTE=r2logbook:logbook-backups` (the same default when
the line is absent). The token is scoped to this bucket, so `rclone lsf r2logbook:` answers 403;
paths always start with the bucket.

For a new install (Windows, or a second board), make your own bucket and token the same way and set
`LOGBOOK_BACKUP_REMOTE` to your remote.

## Run it by hand

```bash
sudo systemctl start logbook-backup.service
journalctl -u logbook-backup.service -n 5
rclone lsf r2logbook:logbook-backups/db/
curl -s http://127.0.0.1:8906/healthz
docker compose exec logbook /logbook doctor      # backup heartbeat line
```

## Restore

### Rehearse into an empty directory (the drill)

```bash
NEWEST=$(rclone lsf r2logbook:logbook-backups/db | grep -E '^logbook-[0-9]{4}-[0-9]{2}-[0-9]{2}\.db$' | sort | tail -n 1)
mkdir -p /tmp/logbook-restore/data
rclone copyto "r2logbook:logbook-backups/db/$NEWEST" /tmp/logbook-restore/data/logbook.db
chmod 600 /tmp/logbook-restore/data/logbook.db
docker run --rm --user "$(id -u):$(id -g)" -v /tmp/logbook-restore/data:/data --entrypoint /logbook \
  ghcr.io/autumnsgrove/logbook:latest snapshot -out backups/checked.db
```

`--user` matters: the image runs as nonroot (uid 65532), while the restored file and folder belong to
you. `snapshot -out` opens the restored file through the app's own store (so it needs write access
beside it for SQLite's `-wal`/`-shm` and any migration), writes a fresh checked copy and prints its
`PRAGMA integrity_check` result and to-do count; compare that with the live app. (Or start the
restored file on another loopback port and look at it in a browser.)

### Restore over `data/` on the box

```bash
sudo systemctl stop logbook-backup.timer                 # keep a restore from racing a backup
cd ~/Logbook
docker compose stop
NEWEST=$(rclone lsf r2logbook:logbook-backups/db | grep -E '^logbook-[0-9]{4}-[0-9]{2}-[0-9]{2}\.db$' | sort | tail -n 1)
mv data "data.broken-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p data && chmod 700 data
rclone copyto "r2logbook:logbook-backups/db/$NEWEST" data/logbook.db
chmod 600 data/logbook.db
docker compose up -d
curl -s http://127.0.0.1:8906/healthz
docker compose exec logbook /logbook doctor              # backup heartbeat warns until the next run
sudo systemctl start logbook-backup.timer
```

The restored copy is a `logbook.db` with no `-wal` or `-shm`; the app migrates it on start if the
build is newer, and refuses to start if the file is from a newer build than the image.

## Restore drill record

- **2026-12-31**: bucket, scoped token and `r2logbook` remote created with `cf`; first nightly-style
  run by hand uploaded `logbook-2026-12-31.db`, read it back with matching SHA-256, and the newest
  snapshot was restored into a throwaway folder and opened with `snapshot -out` (counts matched).
  The heartbeat was then present and `doctor` reported it ok.
