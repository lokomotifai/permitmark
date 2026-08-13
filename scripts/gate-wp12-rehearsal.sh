#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-12 rehearsal requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"

artifact_parent=artifacts/gates/WP-12/rehearsal
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-12 "$artifact_parent"
run_root=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
: >"$log"
chmod 0600 "$log"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-12 REHEARSAL FAIL; QUALIFYING_HOURS=0\n' "$status" >>"$log"
		printf 'WP-12 rehearsal failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run go mod verify
run make build-snapshot

version=$(jq -er '.version' dist/snapshot.json)
candidate_binary="dist/permitmark_${version}_darwin_arm64/permitmark"
test -f "$candidate_binary"
candidate_digest_start=$(shasum -a 256 "$candidate_binary" | awk '{print $1}')
candidate_version_start=$($candidate_binary --version)
printf '%s\n' "$candidate_version_start" | grep -F "permitmark $version ($(git rev-parse HEAD)," >/dev/null
signature="$run_root/codesign.txt"
codesign --display --verbose=4 "$candidate_binary" >"$signature" 2>&1
chmod 0600 "$signature"
if grep -q '^TeamIdentifier=' "$signature" && ! grep -q '^TeamIdentifier=not set$' "$signature"; then
	printf '%s\n' 'stable Team ID observed; stop ad-hoc rehearsal and use the signed WP-10/WP-11 checkpoint flow' >&2
	exit 2
fi

run make test-hook-contract-offline
run go test ./internal/execbroker -run '^(TestINV006ExactlyOneEvidencePerDecision|TestAskTicketRemainsPendingUntilReplacedCommandRuns)$' -count=1 -v
for decision in allow ask deny; do
	grep -F "=== RUN   TestINV006ExactlyOneEvidencePerDecision/$decision" "$log" >/dev/null
done
run make test-invariants INVARIANTS='INV-004 INV-005 INV-006'
run make test-broker-kill-matrix
run go test ./internal/secret -run '^(TestLockedFailsClosed|TestNoFallback)$' -count=1 -v
run make gate-platform-native

native_root=$(ls -td artifacts/gates/WP-10/native/run.* | head -1)
native_manifest="$native_root/manifest.txt"
grep -F "commit=$(git rev-parse HEAD)" "$native_manifest" >/dev/null
grep -F 'runtime_observation=keychain_ipc_direct_run_verify_dashboard_cleanup_pass' "$native_manifest" >/dev/null
grep -F 'signing_observation=adhoc_no_team_identifier_preview' "$native_manifest" >/dev/null

candidate_digest_end=$(shasum -a 256 "$candidate_binary" | awk '{print $1}')
candidate_version_end=$($candidate_binary --version)
test "$candidate_digest_start" = "$candidate_digest_end"
test "$candidate_version_start" = "$candidate_version_end"
run scripts/verify-no-secret-artifacts.sh "$run_root" dist artifacts/gates/WP-10

native_manifest_digest=$(shasum -a 256 "$native_manifest" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp12-rehearsal-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'candidate_version=%s\n' "$candidate_version_start"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest_start"
	printf 'candidate_unchanged_during_rehearsal=PASS\n'
	printf 'signing_observation=adhoc_no_team_identifier_preview\n'
	printf 'data_scope=synthetic_only\n'
	printf 'real_project=UNPERFORMED\n'
	printf 'real_managed_values=UNPERFORMED\n'
	printf 'live_claude_session=UNPERFORMED\n'
	printf 'allow_ask_deny=PASS;test_only\n'
	printf 'broker_restart_recovery=PASS;test_only\n'
	printf 'keychain_lock_recovery=PASS;simulated_locked_then_retry\n'
	printf 'native_keychain_ipc_verify_cleanup=PASS\n'
	printf 'hook_contract=PASS;offline\n'
	printf 'secret_artifact_scan=PASS;raw_and_four_base64_forms\n'
	printf 'native_manifest_sha256=%s\n' "$native_manifest_digest"
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'qualifying_hours=0\n'
	printf 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13\n'
	printf 'official_wp12_status=REPLACED;use_exact_signed_gate-wp12-synthetic\n'
	printf 'verdict=WP-12 LEGACY REHEARSAL PASS; NOT SYNTHETIC QUALIFICATION\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-12 LEGACY REHEARSAL PASS; NOT SYNTHETIC QUALIFICATION\nartifacts: %s\n' "$run_root"
