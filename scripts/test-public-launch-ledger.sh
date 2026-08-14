#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

temporary_root=${TMPDIR:-/tmp}
test -d "$temporary_root"
output=$(mktemp "$temporary_root/permitmark-public-launch-ledger.XXXXXXXX")
trap 'rm -f "$output"' EXIT HUP INT TERM

set +e
scripts/check-public-launch-readiness.sh >"$output" 2>&1
status=$?
set -e

declared_status=$(jq -r '.public_launch_status' packaging/public-launch-status.json)
case "$declared_status" in
  blocked)
    test "$status" -eq 2
    expected_blockers=$(jq '[.checkpoints[] | select(.status != "observed")] | length' packaging/public-launch-status.json)
    grep -Fx "public_launch_readiness=BLOCKED blockers=$expected_blockers" "$output" >/dev/null
    test "$(grep -c '^blocker=' "$output")" -eq "$expected_blockers"
    ;;
  ready)
    test "$status" -eq 0
    grep -Fx 'public_launch_readiness=READY blockers=0' "$output" >/dev/null
    ;;
  *)
    printf 'unexpected public launch status: %s\n' "$declared_status" >&2
    exit 1
    ;;
esac

printf 'public_launch_ledger=PASS declared_status=%s\n' "$declared_status"
