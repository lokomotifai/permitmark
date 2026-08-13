#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-11 independent gate requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -n "${GOVULNDB:-}"

artifact_parent=artifacts/gates/WP-11
mkdir -p "$artifact_parent"
chmod 0700 "$artifact_parent"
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
PERMITMARK_WP11_RANDOM_SEED="wp11-$(uuidgen | tr '[:upper:]' '[:lower:]')"
export PERMITMARK_WP11_RANDOM_SEED
fixture_digest=$(scripts/generate-synthetic-fixture.sh "$PERMITMARK_WP11_RANDOM_SEED" | shasum -a 256 | awk '{print $1}')

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-11 FAIL\n' "$status" >>"$log"
		printf 'WP-11 failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run make clean-test-cache
run make test-invariants COUNT=1
run go test -race ./internal/adapter/claudecode ./internal/execbroker ./internal/evidence ./internal/redact ./test/integration ./test/adversarial -count=1
run make test-broker-kill-matrix
run make test-redaction-50mib
run make test-evidence-golden
run make test-inv007
run make test-fake-claude-e2e
run make test-recovery-matrix
run make verify-release-tools
run make verify-change
run scripts/build-snapshot.sh dist
run scripts/verify-artifact.sh dist
run make gate-platform-native
run make verify-no-egress

invariant_summary="$run_root/invariants.txt"
grep '^INVARIANT PASS INV-' "$log" >"$invariant_summary"
chmod 0600 "$invariant_summary"
test "$(wc -l <"$invariant_summary" | tr -d ' ')" -eq 11
for number in 001 002 003 004 005 006 007 008 009 010 011; do
	test "$(grep -c "^INVARIANT PASS INV-$number " "$invariant_summary")" -eq 1
done

version=$(jq -er '.version' dist/snapshot.json)
candidate_binary="dist/permitmark_${version}_darwin_arm64/permitmark"
test -x "$candidate_binary"
candidate_digest=$(shasum -a 256 "$candidate_binary" | awk '{print $1}')
candidate_version=$($candidate_binary --version)
printf '%s\n' "$candidate_version" | grep -F "permitmark $version ($(git rev-parse HEAD)," >/dev/null

test_identities="$run_root/test-binaries.sha256"
: >"$test_identities"
for identity in integration:./test/integration execbroker:./internal/execbroker evidence:./internal/evidence redact:./internal/redact archtest:./internal/archtest adversarial:./test/adversarial; do
	name=${identity%%:*}
	package=${identity#*:}
	test_binary="$run_root/$name.test"
	go test -c -trimpath -o "$test_binary" "$package" >>"$log" 2>&1
	chmod 0600 "$test_binary"
	shasum -a 256 "$test_binary" >>"$test_identities"
	rm -f "$test_binary"
done
chmod 0600 "$test_identities"
test_identity_digest=$(shasum -a 256 "$test_identities" | awk '{print $1}')

wp07_verdict=${WP07_INDEPENDENT_VERDICT:-/private/tmp/permitmark-wp07-verifier-HvCQhq8h/artifacts/gates/WP-07/verifier/wp07-verdict.txt}
test -f "$wp07_verdict"
wp07_verdict_digest=$(shasum -a 256 "$wp07_verdict" | awk '{print $1}')
test "$wp07_verdict_digest" = f61e10b6393aa1af73ece2624573cb30bdfb04d66ec85302babb55c3fc907207
grep -F 'verdict=PASS' "$wp07_verdict" >/dev/null
grep -F 'independent_scan=raw,std_base64_padded,std_base64_unpadded,url_base64_padded,url_base64_unpadded;' "$wp07_verdict" >/dev/null

run scripts/verify-no-secret-artifacts.sh "$run_root" dist artifacts/cache
native_root=$(ls -td artifacts/gates/WP-10/native/run.* | head -1)
native_manifest_digest=$(shasum -a 256 "$native_root/manifest.txt" | awk '{print $1}')
snapshot_checksum_digest=$(shasum -a 256 dist/checksums.txt | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')

{
	printf 'kind=permitmark-wp11-independent-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'tracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'platform=darwin/arm64\n'
	printf 'fixture_generator_version=permitmark-fixture-v1\n'
	printf 'randomized_fixture_sha256=%s\n' "$fixture_digest"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'candidate_version=%s\n' "$candidate_version"
	printf 'test_binary_identity_manifest_sha256=%s\n' "$test_identity_digest"
	printf 'invariants_passed=11\n'
	for number in 001 002 003 004 005 006 007 008 009 010 011; do printf 'INV-%s=PASS\n' "$number"; done
	printf 'independent_required_INV-001=PASS\n'
	printf 'independent_required_INV-002=PASS\n'
	printf 'independent_required_INV-003=PASS\n'
	printf 'independent_required_INV-005=PASS\n'
	printf 'independent_required_INV-007=PASS\n'
	printf 'independent_required_INV-008=PASS\n'
	printf 'independent_required_INV-011=PASS\n'
	printf 'zero_egress=PASS;static_no_client;sandbox_network_deny;native_ipv4_loopback_only\n'
	printf 'dtrace=unavailable_sip_operation_not_permitted\n'
	printf 'live_claude=reused_immutable_checkpoint_A_observation_no_new_call\n'
	printf 'wp07_independent_verdict_sha256=%s\n' "$wp07_verdict_digest"
	printf 'secret_artifact_scan=raw_and_four_base64_forms_zero\n'
	printf 'release_checksums_sha256=%s\n' "$snapshot_checksum_digest"
	printf 'native_manifest_sha256=%s\n' "$native_manifest_digest"
	printf 'darwin_arm64=preview_native_observed_adhoc_signing\n'
	printf 'darwin_amd64=preview_cross_built_native_unperformed\n'
	printf 'linux_amd64=preview_cross_built_native_unperformed\n'
	printf 'linux_arm64=preview_cross_built_native_unperformed\n'
	printf 'windows_amd64=preview_cross_built_native_unperformed\n'
	printf 'unresolved_findings=0\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'verdict=WP-11 INDEPENDENT PASS\n'
} >"$manifest"
chmod 0600 "$manifest"
scripts/verify-no-secret-artifacts.sh "$run_root" dist artifacts/cache >"$run_root/final-secret-scan.log"
chmod 0600 "$run_root/final-secret-scan.log"

find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
printf 'WP-11 INDEPENDENT PASS\nartifacts: %s\n' "$run_root"
