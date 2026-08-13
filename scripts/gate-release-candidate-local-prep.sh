#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-13 local preparation requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"
: "${GOVULNDB:?GOVULNDB must name the authorized local file:// vulnerability database}"
case "$GOVULNDB" in
	file:///*) ;;
	*) printf '%s\n' 'GOVULNDB must be an absolute file:// URL' >&2; exit 2 ;;
esac

fuzz_time=${WP13_FUZZTIME:-5s}
case "$fuzz_time" in
	*s) fuzz_seconds=${fuzz_time%s} ;;
	*) printf '%s\n' 'WP13_FUZZTIME must be whole seconds, for example 5s' >&2; exit 2 ;;
esac
case "$fuzz_seconds" in
	''|*[!0-9]*) printf '%s\n' 'WP13_FUZZTIME must be whole seconds, for example 5s' >&2; exit 2 ;;
esac
test "$fuzz_seconds" -ge 1
test "$fuzz_seconds" -le 60

artifact_parent=artifacts/gates/WP-13/preparation
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-13 "$artifact_parent"
run_root=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
: >"$log"
chmod 0600 "$log"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
export SYFT_CHECK_FOR_APP_UPDATE=false SYFT_DISABLE_FILE_LOGGING=true
unset GOEXPERIMENT

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-13 LOCAL PREPARATION FAIL\n' "$status" >>"$log"
		printf 'WP-13 local preparation failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run go mod verify
run make gate-wp10-snapshot
run go test -race ./internal/adapter/claudecode ./internal/dashboard ./internal/evidence ./internal/execbroker ./internal/ipc ./internal/redact ./test/integration ./test/adversarial -count=1
run make clean-test-cache
run make test-invariants COUNT=1
run make test-broker-kill-matrix
run make test-redaction-50mib
run make test-evidence-golden
run make test-inv007
run make test-dashboard-security
run make test-dashboard-readonly
run make test-dashboard-binary-assets
run make test-hook-contract-offline
run make test-wp12-ledger
run go test ./internal/core -run '^$' -fuzz=FuzzPlaceholderParser -fuzztime="$fuzz_time"
run go test ./internal/core -run '^$' -fuzz=FuzzShellRewrite -fuzztime="$fuzz_time"
run go test ./internal/policy -run '^$' -fuzz=FuzzPolicyYAML -fuzztime="$fuzz_time"
run go test ./internal/policy -run '^$' -fuzz=FuzzGlobMatch -fuzztime="$fuzz_time"
run go test ./internal/evidence -run '^$' -fuzz=FuzzVerifyEnvelope -fuzztime="$fuzz_time"
run go test ./internal/redact -run '^$' -fuzz=FuzzStreamingRedactor -fuzztime="$fuzz_time"
run make verify-no-egress
permitmark_scan_roots="$run_root dist artifacts/gates/WP-10"
if test -d artifacts/cache; then
	permitmark_scan_roots="$permitmark_scan_roots artifacts/cache"
fi
# Paths are constrained repository-relative artifact roots and contain no spaces.
# shellcheck disable=SC2086
run scripts/verify-no-secret-artifacts.sh $permitmark_scan_roots

invariant_summary="$run_root/invariants.txt"
grep '^INVARIANT PASS INV-' "$log" >"$invariant_summary"
chmod 0600 "$invariant_summary"
test "$(wc -l <"$invariant_summary" | tr -d ' ')" -eq 11
for number in 001 002 003 004 005 006 007 008 009 010 011; do
	test "$(grep -c "^INVARIANT PASS INV-$number " "$invariant_summary")" -eq 1
done

wp10_root=$(ls -td artifacts/gates/WP-10/run.* | head -1)
wp10_manifest_digest=$(shasum -a 256 "$wp10_root/manifest.txt" | awk '{print $1}')
grep -F 'verdict=WP-10 MAKER PASS' "$wp10_root/manifest.txt" >/dev/null
version=$(jq -er '.version' dist/snapshot.json)
candidate_binary="dist/permitmark_${version}_darwin_arm64/permitmark"
candidate_digest=$(shasum -a 256 "$candidate_binary" | awk '{print $1}')
candidate_version=$($candidate_binary --version)
printf '%s\n' "$candidate_version" | grep -F "permitmark $version ($(git rev-parse HEAD)," >/dev/null
signature="$run_root/codesign.txt"
codesign --display --verbose=4 "$candidate_binary" >"$signature" 2>&1
chmod 0600 "$signature"
if grep -q '^TeamIdentifier=' "$signature" && ! grep -q '^TeamIdentifier=not set$' "$signature"; then
	signing_observation=stable_team_identifier_present_not_approved_for_dogfood
else
	signing_observation=adhoc_no_team_identifier_preview
fi

gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp13-local-preparation-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'publication=unperformed\n'
	printf 'candidate_version=%s\n' "$candidate_version"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'signing_observation=%s\n' "$signing_observation"
	printf 'wp10_manifest_sha256=%s\n' "$wp10_manifest_digest"
	printf 'invariants_passed=11\n'
	printf 'race=PASS\n'
	printf 'fuzz_smoke=PASS;targets=6;each=%s\n' "$fuzz_time"
	printf 'zero_egress=PASS\n'
	printf 'secret_artifact_scan=PASS;raw_and_four_base64_forms\n'
	printf 'wp12=EXTERNAL_INPUT_REQUIRED;revised_exact_signed_synthetic_qualification_not_bound_by_local_prep\n'
	printf 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13\n'
	printf 'penetration_test=UNPERFORMED;checkpoint_D_requires_separate_authorization_after_revised_WP12\n'
	printf 'remote_release_registries=UNPERFORMED;not_authorized\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'verdict=WP-13 LOCAL PREPARATION PASS; NOT A RELEASE CANDIDATE\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-13 LOCAL PREPARATION PASS; NOT A RELEASE CANDIDATE\nartifacts: %s\n' "$run_root"
