#!/usr/bin/env bash
# Logbook nightly backup: a consistent database snapshot to Logbook's own R2 bucket through rclone.
# Writes data/backups/heartbeat only after a run succeeds; doctor reads that file.
#
#   bash deploy/backup/backup.sh
#
# What it does, in order:
#
#   1. Guard: data/logbook.db must exist. A missing data volume is a lost disk, not an empty list,
#      and must never be backed up over the good copy in R2.
#   2. A fresh snapshot through the running container's own `logbook snapshot -out backups/nightly.db`
#      (VACUUM INTO, then opened again and integrity-checked inside the snapshot command). The file
#      name is deliberately not the watcher's pre-update.db.
#   3. Copy the snapshot to data/backups/logbook-<date>.db and prune the local dated snapshots to
#      $KEEP, before anything remote so an unreachable bucket cannot let them pile up.
#   4. Upload to <remote>/db/logbook-<date>.db, then read it back and compare SHA-256: an upload
#      that reported success is not a backup until the object is the same bytes.
#   5. Remote snapshot retention: keep the newest $KEEP, only after tonight's snapshot verified.
#   6. Write data/backups/heartbeat (UTC) and print one summary line.
#
# Exits non-zero on any failure. The restore runbook and drill are in docs/BACKUP.md.
set -euo pipefail

DIR="${LOGBOOK_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
DATA="${LOGBOOK_DATA_DIR:-$DIR/data}"
KEEP="${LOGBOOK_BACKUP_KEEP:-30}"
SERVICE="${LOGBOOK_SERVICE:-logbook}"
LOCAL_DIR="$DATA/backups"

# The remote comes from LOGBOOK_BACKUP_REMOTE in .env; it names no secret (the credentials live in
# rclone's own config, never in this repo, the container or .env). The default is our own bucket.
REMOTE="${LOGBOOK_BACKUP_REMOTE:-}"
if [ -z "$REMOTE" ] && [ -f "$DIR/.env" ]; then
	REMOTE="$(sed -n 's/^LOGBOOK_BACKUP_REMOTE=//p' "$DIR/.env" | tail -n 1)"
fi
REMOTE="${REMOTE:-r2logbook:logbook-backups}"
REMOTE="${REMOTE%/}"

cd "$DIR"

fail() {
	echo "backup: $*" >&2
	exit 1
}

command -v rclone >/dev/null || fail "rclone is not installed on this host; the nightly job needs it (docs/BACKUP.md)"
command -v sha256sum >/dev/null || command -v shasum >/dev/null || fail "neither sha256sum nor shasum is installed on this host"

remote_name="${REMOTE%%:*}"
if ! rclone listremotes 2>/dev/null | grep -qx "${remote_name}:"; then
	fail "rclone remote ${remote_name}: is not configured; see docs/BACKUP.md"
fi

remote_path() { # <name> -> remote/name (no double slash when the remote has no path)
	case "$REMOTE" in
	*:) printf '%s%s' "$REMOTE" "$1" ;;
	*) printf '%s/%s' "$REMOTE" "$1" ;;
	esac
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{print $1}'
	else
		shasum -a 256 "$1" | awk '{print $1}'
	fi
}

# 1. The data volume must be there before anything else.
[ -s "$DATA/logbook.db" ] || fail "no database at $DATA/logbook.db; refusing to back up a missing data directory"
mkdir -p "$LOCAL_DIR"

snap="$LOCAL_DIR/nightly.db"
readback=""
cleanup() {
	[ -n "$readback" ] && rm -rf "$readback"
}
trap cleanup EXIT

# 2. A fresh snapshot through the running container, checked by the app's own snapshot command.
#    Delete last night's staging file first: a snapshot command that exits 0 without writing must
#    not leave yesterday's database under today's name.
rm -f "$snap"
if ! out="$(timeout 120 docker compose exec -T "$SERVICE" /logbook snapshot -out backups/nightly.db 2>&1)"; then
	printf '%s\n' "$out" >&2
	fail "the snapshot command failed; nothing was uploaded"
fi
[ -s "$snap" ] || fail "the snapshot command reported success but backups/nightly.db is empty or missing"

# 3. The dated snapshot on the box, then local retention (before anything remote).
stamp="$(date -u +%Y-%m-%d)"
name="logbook-$stamp.db"
file="$LOCAL_DIR/$name"
mv "$snap" "$file"
chmod 600 "$file"
local_sum="$(sha256 "$file")"
local_removed=0
local_listing="$(ls -1 "$LOCAL_DIR" | grep -E '^logbook-[0-9]{4}-[0-9]{2}-[0-9]{2}\.db$' | LC_ALL=C sort || true)"
local_total=0
if [ -n "$local_listing" ]; then
	local_total="$(printf '%s\n' "$local_listing" | wc -l | tr -d ' ')"
fi
excess=$((local_total - KEEP))
if [ "$excess" -gt 0 ]; then
	while IFS= read -r old; do
		[ -n "$old" ] || continue
		rm -f "$LOCAL_DIR/$old" || fail "could not delete old local snapshot $old"
		local_removed=$((local_removed + 1))
	done <<<"$(sed -n "1,${excess}p" <<<"$local_listing")"
fi

# 4. The database snapshot, then read it back and compare SHA-256.
if ! timeout 300 rclone copyto "$file" "$(remote_path "db/$name")"; then
	fail "snapshot upload to $(remote_path "db/$name") failed"
fi
readback="$(mktemp -d)"
if ! timeout 300 rclone copyto "$(remote_path "db/$name")" "$readback/readback.db"; then
	fail "read-back of $(remote_path "db/$name") failed; the upload was not verified"
fi
remote_sum="$(sha256 "$readback/readback.db")"
if [ "$local_sum" != "$remote_sum" ]; then
	fail "read-back of $(remote_path "db/$name") does not match (sha256 $remote_sum, want $local_sum)"
fi

# 5. Remote snapshot retention: keep the newest $KEEP dated snapshots after tonight's verified.
remote_removed=0
if ! raw_db="$(timeout 60 rclone lsf "$(remote_path db)")"; then
	fail "could not list $(remote_path db), so retention did not run"
fi
remote_db="$(printf '%s\n' "$raw_db" | grep -E '^logbook-[0-9]{4}-[0-9]{2}-[0-9]{2}\.db$' | LC_ALL=C sort || true)"
db_total=0
if [ -n "$remote_db" ]; then
	db_total="$(printf '%s\n' "$remote_db" | wc -l | tr -d ' ')"
fi
excess=$((db_total - KEEP))
if [ "$excess" -gt 0 ]; then
	while IFS= read -r old; do
		[ -n "$old" ] || continue
		timeout 60 rclone deletefile "$(remote_path "db/$old")" || fail "could not delete old snapshot $(remote_path "db/$old")"
		remote_removed=$((remote_removed + 1))
	done <<<"$(sed -n "1,${excess}p" <<<"$remote_db")"
fi

# 6. The heartbeat: a timestamp on success only, written atomically for doctor.
printf '%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >"$LOCAL_DIR/heartbeat.tmp"
mv "$LOCAL_DIR/heartbeat.tmp" "$LOCAL_DIR/heartbeat"

printf '%s\n' "$out"
echo "backup ok: $name ($(du -h "$file" | cut -f1)), $local_removed old local snapshot(s) removed, $remote_removed old remote snapshot(s) removed, remote $REMOTE"
