#!/usr/bin/env bash
# Tests for deploy/backup/backup.sh. They run the real script against a fake docker, rclone and
# timeout first on PATH, with real sha256, so every success and failure path is exercised without a
# box, a bucket or a live container.
#
#   bash deploy/backup/test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/backup.sh"
STAMP="$(date -u +%F)"

PASS=0
FAIL=0
ok() { PASS=$((PASS + 1)); echo "  ok   $1"; }
bad() { FAIL=$((FAIL + 1)); echo "  FAIL $1 ${2:-}"; }
run() {
	if "$@" >>"$SB/out.log" 2>&1; then return 0; else return 1; fi
}

setup() {
	SB="$(mktemp -d)"
	INST="$SB/install"
	DATA="$INST/data"
	REMOTE_ROOT="$SB/remote"
	mkdir -p "$INST/deploy/backup" "$DATA/backups" "$REMOTE_ROOT/logbook-backups/db" "$SB/bin"
	printf 'SQLITE-PLACEHOLDER' >"$DATA/logbook.db"
	cp "$SCRIPT" "$INST/deploy/backup/backup.sh"
	chmod +x "$INST/deploy/backup/backup.sh"
	: >"$SB/calls.log"
	: >"$SB/out.log"
	export SB INST DATA REMOTE_ROOT
	export LOGBOOK_DIR="$INST" LOGBOOK_DATA_DIR="$DATA"
	export LOGBOOK_BACKUP_REMOTE="r2test:logbook-backups"
	export PATH="$SB/bin:$PATH"
	unset LOGBOOK_BACKUP_KEEP LOGBOOK_SERVICE
	unset FAKE_SNAPSHOT_FAIL FAKE_SNAPSHOT_EMPTY FAKE_RCLONE_FAIL_UPLOAD FAKE_RCLONE_CORRUPT_READBACK
	unset FAKE_RCLONE_NO_REMOTE FAKE_RCLONE_FAIL_LSF FAKE_RCLONE_FAIL_DELETE

	cat >"$SB/bin/timeout" <<'T'
#!/usr/bin/env bash
shift
exec "$@"
T
	cat >"$SB/bin/docker" <<'T'
#!/usr/bin/env bash
echo "docker $*" >>"$SB/calls.log"
case "$*" in
*" /logbook snapshot -out backups/nightly.db"*)
	[ "${FAKE_SNAPSHOT_FAIL:-0}" = 1 ] && { echo "database is locked" >&2; exit 1; }
	[ "${FAKE_SNAPSHOT_EMPTY:-0}" = 1 ] && exit 0
	printf 'SQLITE-SNAPSHOT-BYTES' >"$LOGBOOK_DATA_DIR/backups/nightly.db"
	echo "snapshot ok: backups/nightly.db (3 to-do(s))"
	exit 0 ;;
esac
echo "docker: unexpected call: $*" >&2
exit 2
T
	cat >"$SB/bin/rclone" <<'T'
#!/usr/bin/env bash
echo "rclone $*" >>"$SB/calls.log"
map() { printf '%s/%s' "$REMOTE_ROOT" "${1#*:}"; }
case "$1" in
listremotes)
	[ "${FAKE_RCLONE_NO_REMOTE:-0}" = 1 ] && exit 0
	echo "r2test:" ; exit 0 ;;
copyto)
	src="$2"; dst="$3"
	case "$dst" in
	r2test:*)
		[ "${FAKE_RCLONE_FAIL_UPLOAD:-0}" = 1 ] && { echo "upload failed" >&2; exit 1; }
		mkdir -p "$(dirname "$(map "$dst")")"
		cp "$src" "$(map "$dst")" ;;
	*)
		[ "${FAKE_RCLONE_CORRUPT_READBACK:-0}" = 1 ] && { printf 'CORRUPT' >"$dst"; exit 0; }
		cp "$(map "$src")" "$dst" ;;
	esac
	exit 0 ;;
lsf)
	dir="$(map "$2")"
	[ "${FAKE_RCLONE_FAIL_LSF:-0}" = 1 ] && { echo "list failed" >&2; exit 1; }
	[ -d "$dir" ] && ls -1 "$dir"
	exit 0 ;;
deletefile)
	[ "${FAKE_RCLONE_FAIL_DELETE:-0}" = 1 ] && { echo "delete failed" >&2; exit 1; }
	rm -f "$(map "$2")"
	exit 0 ;;
esac
echo "rclone: unexpected call: $*" >&2
exit 2
T
	chmod +x "$SB/bin/timeout" "$SB/bin/docker" "$SB/bin/rclone"
}

finish() {
	rm -rf "$SB"
	if [ "$FAIL" -eq 0 ]; then
		echo "backup test ok: $PASS checks"
	else
		echo "backup test FAILED: $FAIL of $((PASS + FAIL))"
		exit 1
	fi
}

# --- happy path -------------------------------------------------------------
setup
run bash "$INST/deploy/backup/backup.sh"; rc=$?
[ "$rc" -eq 0 ] && ok "happy exits 0" || bad "happy exits 0" "rc=$rc $(tail -3 "$SB/out.log")"
[ -f "$DATA/backups/logbook-$STAMP.db" ] && ok "dated local snapshot written" || bad "dated local snapshot written"
[ -f "$REMOTE_ROOT/logbook-backups/db/logbook-$STAMP.db" ] && ok "remote snapshot uploaded" || bad "remote snapshot uploaded"
[ -f "$DATA/backups/heartbeat" ] && ok "heartbeat written" || bad "heartbeat written"
grep -q "^backup ok: logbook-$STAMP.db" "$SB/out.log" && ok "summary line printed" || bad "summary line printed" "$(tail -2 "$SB/out.log")"
[ ! -e "$DATA/backups/nightly.db" ] && ok "staging file moved away" || bad "staging file moved away"

# --- bad: snapshot fails ----------------------------------------------------
setup
rm -f "$DATA/backups/heartbeat"
FAKE_SNAPSHOT_FAIL=1 run bash "$INST/deploy/backup/backup.sh" && bad "snapshot failure must exit non-zero" || ok "snapshot failure exits non-zero"
grep -q "snapshot command failed" "$SB/out.log" && ok "snapshot failure explains itself" || bad "snapshot failure explains itself"
[ ! -e "$DATA/backups/heartbeat" ] && ok "no heartbeat after failure" || bad "no heartbeat after failure"
ls "$REMOTE_ROOT/logbook-backups/db" | grep -q . && bad "nothing uploaded on failure" || ok "nothing uploaded on failure"

# --- bad: snapshot command exits 0 without writing --------------------------
setup
FAKE_SNAPSHOT_EMPTY=1 run bash "$INST/deploy/backup/backup.sh" && bad "empty snapshot must fail" || ok "empty snapshot fails"
grep -q "empty or missing" "$SB/out.log" && ok "empty snapshot explained" || bad "empty snapshot explained"

# --- bad: missing data volume ----------------------------------------------
setup
rm -f "$DATA/logbook.db"
run bash "$INST/deploy/backup/backup.sh" && bad "missing database must fail" || ok "missing database fails"
grep -q "missing data directory" "$SB/out.log" && ok "missing database explained" || bad "missing database explained"
[ ! -e "$DATA/backups/heartbeat" ] && ok "no heartbeat on missing database" || bad "no heartbeat on missing database"

# --- bad: remote not configured --------------------------------------------
setup
FAKE_RCLONE_NO_REMOTE=1 run bash "$INST/deploy/backup/backup.sh" && bad "missing remote must fail" || ok "missing remote fails"
grep -q "is not configured" "$SB/out.log" && ok "missing remote explained" || bad "missing remote explained"

# --- bad: upload fails ------------------------------------------------------
setup
FAKE_RCLONE_FAIL_UPLOAD=1 run bash "$INST/deploy/backup/backup.sh" && bad "upload failure must fail" || ok "upload failure fails"
[ ! -e "$DATA/backups/heartbeat" ] && ok "no heartbeat after upload failure" || bad "no heartbeat after upload failure"

# --- bad: read-back does not match -----------------------------------------
setup
FAKE_RCLONE_CORRUPT_READBACK=1 run bash "$INST/deploy/backup/backup.sh" && bad "mismatched read-back must fail" || ok "mismatched read-back fails"
grep -q "does not match" "$SB/out.log" && ok "read-back mismatch explained" || bad "read-back mismatch explained"
[ ! -e "$DATA/backups/heartbeat" ] && ok "no heartbeat after read-back mismatch" || bad "no heartbeat after read-back mismatch"

# --- retention: local and remote keep only the newest KEEP ------------------
setup
export LOGBOOK_BACKUP_KEEP=2
for d in 2026-12-01 2026-12-02 2026-12-03; do
	printf old >"$DATA/backups/logbook-$d.db"
	printf old >"$REMOTE_ROOT/logbook-backups/db/logbook-$d.db"
done
run bash "$INST/deploy/backup/backup.sh"; rc=$?
[ "$rc" -eq 0 ] && ok "retention run exits 0" || bad "retention run exits 0" "rc=$rc $(tail -3 "$SB/out.log")"
[ "$(ls -1 "$DATA/backups" | grep -cE '^logbook-[0-9]{4}-[0-9]{2}-[0-9]{2}\.db$')" -eq 2 ] && ok "local keeps KEEP snapshots" || bad "local keeps KEEP snapshots" "$(ls -1 "$DATA/backups")"
[ "$(ls -1 "$REMOTE_ROOT/logbook-backups/db" | wc -l | tr -d ' ')" -eq 2 ] && ok "remote keeps KEEP snapshots" || bad "remote keeps KEEP snapshots" "$(ls -1 "$REMOTE_ROOT/logbook-backups/db")"
[ -f "$REMOTE_ROOT/logbook-backups/db/logbook-$STAMP.db" ] && ok "tonight's snapshot survives retention" || bad "tonight's snapshot survives retention"

finish
