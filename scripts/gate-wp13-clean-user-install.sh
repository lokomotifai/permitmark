#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-13 clean-user install gate requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"
: "${WP13_INSTALL_CANDIDATE:?WP13_INSTALL_CANDIDATE must name the exact notarized candidate}"
: "${WP13_INSTALL_SIGNED_RELEASE_MANIFEST:?WP13_INSTALL_SIGNED_RELEASE_MANIFEST must name the notarized release manifest}"
: "${WP13_INSTALL_MAKER_MANIFEST:?WP13_INSTALL_MAKER_MANIFEST must name the WP-13 maker manifest}"
: "${WP13_INSTALL_WP12_MANIFEST:?WP13_INSTALL_WP12_MANIFEST must name the revised WP-12 manifest}"

candidate_commit=6210186e73794e306d990b7b66fffdf728e40410
candidate_digest=0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad
wp12_manifest_digest=4ba6a1f1cbd27902a7706f6fc3002dfa5f5079a3aecd02d7df3f863056686f70
submission_id=8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92
for permitmark_input in \
	"$WP13_INSTALL_CANDIDATE" \
	"$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" \
	"$WP13_INSTALL_MAKER_MANIFEST" \
	"$WP13_INSTALL_WP12_MANIFEST"; do
	case "$permitmark_input" in /*) ;; *) printf '%s\n' 'WP-13 install inputs must be absolute paths' >&2; exit 2 ;; esac
done
test "$(stat -f '%Lp' "$WP13_INSTALL_CANDIDATE")" = 500
test "$(stat -f '%Lp' "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST")" = 600
test "$(stat -f '%Lp' "$WP13_INSTALL_MAKER_MANIFEST")" = 600
test "$(stat -f '%Lp' "$WP13_INSTALL_WP12_MANIFEST")" = 600
test "$(shasum -a 256 "$WP13_INSTALL_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test "$(shasum -a 256 "$WP13_INSTALL_WP12_MANIFEST" | awk '{print $1}')" = "$wp12_manifest_digest"
grep -Fx 'kind=permitmark-notarized-release-candidate-v1' "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "commit=$candidate_commit" "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx "notarization=PASS;Accepted;submission_id=$submission_id" "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-13 NOTARIZED RELEASE BUNDLE PASS; UNPUBLISHED' "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" >/dev/null
grep -Fx 'kind=permitmark-wp13-release-candidate-maker-v1' "$WP13_INSTALL_MAKER_MANIFEST" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP13_INSTALL_MAKER_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_INSTALL_MAKER_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-13 RELEASE-CANDIDATE MAKER PASS; INDEPENDENT INSTALL STILL REQUIRED' "$WP13_INSTALL_MAKER_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-12 SYNTHETIC QUALIFICATION PASS; REAL-WORK DOGFOOD WAIVED AND UNPERFORMED' "$WP13_INSTALL_WP12_MANIFEST" >/dev/null

maker_root=$(dirname -- "$WP13_INSTALL_MAKER_MANIFEST")
handoff="$maker_root/handoff.md"
test "$(stat -f '%Lp' "$handoff")" = 600
handoff_digest=$(shasum -a 256 "$handoff" | awk '{print $1}')
grep -Fx "handoff_sha256=$handoff_digest" "$WP13_INSTALL_MAKER_MANIFEST" >/dev/null
grep -F 'Real-work dogfood: `UNPERFORMED; PERMANENTLY WAIVED BY PRODUCT OWNER`' "$handoff" >/dev/null
grep -F 'Penetration test: unperformed' "$handoff" >/dev/null

test ! -e "$HOME/Library/Application Support/PermitMark"
login_keychain=$(security default-keychain -d user | tr -d '"[:space:]')
test -n "$login_keychain"
if security find-generic-password -s ai.lokomotif.permitmark "$login_keychain" >/dev/null 2>&1; then
	printf '%s\n' 'pre-existing PermitMark Keychain service item blocks clean-user install' >&2
	exit 2
else
	permitmark_keychain_status=$?
	test "$permitmark_keychain_status" -eq 44
fi
if pgrep -f 'permitmark __broker serve' >/dev/null; then
	printf '%s\n' 'pre-existing PermitMark broker blocks clean-user install' >&2
	exit 2
fi

artifact_parent=artifacts/gates/WP-13/clean-user-install
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-13 "$artifact_parent"
run_root_relative=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
run_root="$repository_root/$run_root_relative"
install_artifacts="$run_root/install"
mkdir -p "$install_artifacts"
chmod 0700 "$run_root" "$install_artifacts"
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
		permitmark_status=$?
		printf 'status=%s\nverdict=WP-13 CLEAN-USER MAKER INSTALL FAIL\n' "$permitmark_status" >>"$log"
		printf 'WP-13 clean-user install failed; see %s\n' "$log" >&2
		exit "$permitmark_status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
helper="$run_root/wp13install"
run go build -trimpath -o "$helper" ./test/integration/wp13install
chmod 0700 "$helper"
helper_digest=$(shasum -a 256 "$helper" | awk '{print $1}')
run "$helper" -candidate "$WP13_INSTALL_CANDIDATE" -expected-sha256 "$candidate_digest" -artifact-root "$install_artifacts" -observer maker
rm -f "$helper"

observation="$install_artifacts/install-observation.json"
test "$(stat -f '%Lp' "$observation")" = 600
test "$(jq -er '.kind' "$observation")" = permitmark-wp13-clean-user-maker-v1
test "$(jq -er '.candidate_sha256' "$observation")" = "$candidate_digest"
test "$(jq -er '.candidate_unchanged' "$observation")" = true
test "$(jq -er '.synthetic_cycles' "$observation")" -eq 1
test "$(jq -er '.allow_decisions' "$observation")" -eq 1
test "$(jq -er '.ask_decisions' "$observation")" -eq 1
test "$(jq -er '.deny_decisions' "$observation")" -eq 1
test "$(jq -er '.final_sequence' "$observation")" -eq 3
test "$(jq -er '.anchor_match' "$observation")" = true
test "$(jq -er '.artifact_scan' "$observation")" = 'PASS;raw_and_four_base64_forms'
test "$(jq -er '.keychain_cleanup' "$observation")" = 'PASS;managed_value_signing_seed_anchor_absent'
test "$(jq -er '.state_cleanup' "$observation")" = 'PASS;ownership_marked_state_absent'
test "$(jq -er '.independent_verifier' "$observation")" = 'UNPERFORMED;maker_only'
test "$(shasum -a 256 "$WP13_INSTALL_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test ! -e "$HOME/Library/Application Support/PermitMark"
if security find-generic-password -s ai.lokomotif.permitmark "$login_keychain" >/dev/null 2>&1; then
	printf '%s\n' 'PermitMark Keychain service item remained after clean-user install' >&2
	exit 2
else
	permitmark_keychain_status=$?
	test "$permitmark_keychain_status" -eq 44
fi
if pgrep -f 'permitmark __broker serve' >"$run_root/broker-process.txt"; then
	printf '%s\n' 'PermitMark broker remained after clean-user install' >&2
	exit 2
fi
chmod 0600 "$run_root/broker-process.txt"
permitmark_scan_roots="$run_root_relative artifacts/gates/WP-13/signed-release artifacts/gates/WP-13/maker"
for permitmark_optional_root in artifacts/gates/WP-10 artifacts/gates/WP-12; do
	if test -d "$permitmark_optional_root"; then
		permitmark_scan_roots="$permitmark_scan_roots $permitmark_optional_root"
	fi
done
# Paths are constrained repository-relative artifact roots and contain no spaces.
# shellcheck disable=SC2086
run scripts/verify-no-secret-artifacts.sh $permitmark_scan_roots

signed_release_manifest_digest=$(shasum -a 256 "$WP13_INSTALL_SIGNED_RELEASE_MANIFEST" | awk '{print $1}')
maker_manifest_digest=$(shasum -a 256 "$WP13_INSTALL_MAKER_MANIFEST" | awk '{print $1}')
observation_digest=$(shasum -a 256 "$observation" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp13-clean-user-maker-install-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'gate_source_commit=%s\n' "$(git rev-parse HEAD)"
	printf 'candidate_source_commit=%s\n' "$candidate_commit"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'notarized_release_manifest_sha256=%s\n' "$signed_release_manifest_digest"
	printf 'maker_manifest_sha256=%s\n' "$maker_manifest_digest"
	printf 'wp12_synthetic_manifest_sha256=%s\n' "$wp12_manifest_digest"
	printf 'handoff_sha256=%s\n' "$handoff_digest"
	printf 'install=PASS;private_copy_exact_notarized_binary\n'
	printf 'allow_ask_deny=PASS;production_hooks;ask_ticket_explicitly_executed_without_live_claude_ui\n'
	printf 'verify=PASS;sequence=3;anchor_match=true\n'
	printf 'dashboard=PASS;native_ipv4_loopback\n'
	printf 'artifact_scan=PASS;raw_and_four_base64_forms\n'
	printf 'notarization=PASS;Accepted;submission_id=%s\n' "$submission_id"
	printf 'stapling=NOT_APPLICABLE;standalone_binary_ticket_cannot_be_stapled\n'
	printf 'keychain_state_process_cleanup=PASS\n'
	printf 'helper_binary_sha256=%s\n' "$helper_digest"
	printf 'install_observation_sha256=%s\n' "$observation_digest"
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'live_claude=UNPERFORMED\n'
	printf 'independent_verifier=UNPERFORMED;maker_only\n'
	printf 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13\n'
	printf 'penetration_test=UNPERFORMED;public_launch_blocked\n'
	printf 'verdict=WP-13 CLEAN-USER MAKER INSTALL PASS; INDEPENDENT VERIFICATION REQUIRED\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-13 CLEAN-USER MAKER INSTALL PASS; INDEPENDENT VERIFICATION REQUIRED\nartifacts: %s\n' "$run_root_relative"
