#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-12 synthetic qualification requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"
: "${WP12_SYNTHETIC_CANDIDATE:?WP12_SYNTHETIC_CANDIDATE must name the exact notarized candidate}"
: "${WP12_SYNTHETIC_WP10_MANIFEST:?WP12_SYNTHETIC_WP10_MANIFEST must name the notarized WP-10 manifest}"
: "${WP12_SYNTHETIC_WP11_VERDICT:?WP12_SYNTHETIC_WP11_VERDICT must name the independent notarized WP-11 verdict}"

candidate_commit=6210186e73794e306d990b7b66fffdf728e40410
candidate_digest=0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad
identity_sha1=BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9
identity_sha256=97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a
team_id=FF83T227P2
wp10_manifest_digest=313522556d6436dcbbfe1e88a0b22c0247e939a637717edc7f33ab9cbdc85560
wp11_verdict_digest=397449ac75099986e7420f1142db851e9cfe4a4068d1f73686e1a5e7626cd0de
submission_id=8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92
synthetic_cycles=20
synthetic_decisions=60

case "$WP12_SYNTHETIC_CANDIDATE" in
	/*) ;;
	*) printf '%s\n' 'WP12_SYNTHETIC_CANDIDATE must be absolute' >&2; exit 2 ;;
esac
test "$(stat -f '%Lp' "$WP12_SYNTHETIC_CANDIDATE")" = 500
test "$(stat -f '%Lp' "$WP12_SYNTHETIC_WP10_MANIFEST")" = 600
test "$(stat -f '%Lp' "$WP12_SYNTHETIC_WP11_VERDICT")" = 600
test "$(shasum -a 256 "$WP12_SYNTHETIC_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test "$(shasum -a 256 "$WP12_SYNTHETIC_WP10_MANIFEST" | awk '{print $1}')" = "$wp10_manifest_digest"
test "$(shasum -a 256 "$WP12_SYNTHETIC_WP11_VERDICT" | awk '{print $1}')" = "$wp11_verdict_digest"

grep -Fx 'kind=permitmark-wp10-notarized-candidate-v1' "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx "identity_sha256=$identity_sha256" "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx "team_id=$team_id" "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx "submission_id=$submission_id" "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx 'notarization=PASS;Accepted' "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-10 NOTARIZED CANDIDATE PASS; PRIVATE; UNPUBLISHED' "$WP12_SYNTHETIC_WP10_MANIFEST" >/dev/null

grep -Fx 'kind=permitmark-wp11-notarized-independent-verdict-v1' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx "identity_sha256=$identity_sha256" "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx "team_id=$team_id" "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx 'source_gate_commands=PASS;count=19;status_zero=19' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
for number in 001 002 003 004 005 006 007 008 009 010 011; do
	grep -Fx "INV-$number=PASS" "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
done
grep -Fx 'kill_matrix=PASS;issued_unclaimed,claimed,expired_unclaimed,completed,evidence_blocked' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -F 'redaction_50MiB=PASS;bytes=52428800;' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx 'zero_egress=PASS;static_client_surface_absent;sandbox_network_deny;native_ipv4_loopback_only' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx 'notarization=PASS;Accepted;statusCode=0;issues=null' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -F 'notary_ticket_binding=PASS;cdhash=' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx 'native_exact_candidate_cleanup=PASS;state_absent;keychain_service_absent_without_values;broker_absent' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx 'unresolved_findings=0' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null
grep -Fx 'verdict=PASS' "$WP12_SYNTHETIC_WP11_VERDICT" >/dev/null

# Gate/test/document changes may follow the frozen candidate, but production
# command, internal packages, and module graph must remain byte-identical.
git diff --quiet "$candidate_commit"..HEAD -- cmd internal go.mod go.sum

artifact_parent=artifacts/gates/WP-12/synthetic
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-12 "$artifact_parent"
run_root_relative=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
run_root="$repository_root/$run_root_relative"
verification="$run_root/verification"
install_artifacts="$run_root/install"
mkdir -p "$verification" "$install_artifacts"
chmod 0700 "$run_root" "$verification" "$install_artifacts"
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
		printf 'status=%s\nverdict=WP-12 SYNTHETIC QUALIFICATION FAIL\n' "$permitmark_status" >>"$log"
		printf 'WP-12 synthetic qualification failed; see %s\n' "$log" >&2
		exit "$permitmark_status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
wp10_root=$(dirname -- "$WP12_SYNTHETIC_WP10_MANIFEST")
wp10_candidate="$wp10_root/permitmark"
wp10_archive="$wp10_root/permitmark-notarization.zip"
wp10_submission_info="$wp10_root/submission-info.json"
wp10_notary_log="$wp10_root/notary-log.json"
test "$(stat -f '%Lp' "$wp10_candidate")" = 500
test "$(stat -f '%Lp' "$wp10_archive")" = 600
test "$(stat -f '%Lp' "$wp10_submission_info")" = 600
test "$(stat -f '%Lp' "$wp10_notary_log")" = 600
run cmp "$WP12_SYNTHETIC_CANDIDATE" "$wp10_candidate"
run scripts/verify-notarized-candidate.sh \
	"$WP12_SYNTHETIC_CANDIDATE" "$wp10_archive" "$wp10_submission_info" "$wp10_notary_log" \
	"$identity_sha1" "$team_id" "$identity_sha256" "$verification"
run make test-hook-contract-offline
run go test ./internal/secret -run '^(TestLockedFailsClosed|TestNoFallback)$' -count=1 -v

test ! -e "$HOME/Library/Application Support/PermitMark"
login_keychain=$(security default-keychain -d user | tr -d '"[:space:]')
test -n "$login_keychain"
if security find-generic-password -s ai.lokomotif.permitmark "$login_keychain" >>"$log" 2>&1; then
	printf '%s\n' 'pre-existing PermitMark Keychain service item blocks synthetic qualification' >&2
	exit 2
else
	keychain_status=$?
	test "$keychain_status" -eq 44
fi

helper="$run_root/wp12synthetic"
run go build -trimpath -o "$helper" ./test/integration/wp13install
chmod 0700 "$helper"
helper_digest=$(shasum -a 256 "$helper" | awk '{print $1}')
run "$helper" -candidate "$WP12_SYNTHETIC_CANDIDATE" -expected-sha256 "$candidate_digest" -artifact-root "$install_artifacts" -cycles "$synthetic_cycles"
rm -f "$helper"

observation="$install_artifacts/install-observation.json"
test "$(stat -f '%Lp' "$observation")" = 600
test "$(jq -er '.candidate_sha256' "$observation")" = "$candidate_digest"
test "$(jq -er '.candidate_unchanged' "$observation")" = true
test "$(jq -er '.synthetic_cycles' "$observation")" -eq "$synthetic_cycles"
test "$(jq -er '.allow_decisions' "$observation")" -eq "$synthetic_cycles"
test "$(jq -er '.ask_decisions' "$observation")" -eq "$synthetic_cycles"
test "$(jq -er '.deny_decisions' "$observation")" -eq "$synthetic_cycles"
test "$(jq -er '.final_sequence' "$observation")" -eq "$synthetic_decisions"
test "$(jq -er '.anchor_match' "$observation")" = true
test "$(jq -er '.artifact_scan' "$observation")" = 'PASS;raw_and_four_base64_forms'
test "$(jq -er '.keychain_cleanup' "$observation")" = 'PASS;managed_value_signing_seed_anchor_absent'
test "$(jq -er '.state_cleanup' "$observation")" = 'PASS;ownership_marked_state_absent'
test "$(jq -er '.qualifying_dogfood_hours' "$observation")" -eq 0
test "$(shasum -a 256 "$WP12_SYNTHETIC_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test ! -e "$HOME/Library/Application Support/PermitMark"
if security find-generic-password -s ai.lokomotif.permitmark "$login_keychain" >>"$log" 2>&1; then
	printf '%s\n' 'PermitMark Keychain service item remained after synthetic qualification' >&2
	exit 2
else
	keychain_status=$?
	test "$keychain_status" -eq 44
fi
if pgrep -f 'permitmark __broker serve' >"$run_root/broker-process.txt"; then
	printf '%s\n' 'PermitMark broker remained after synthetic qualification' >&2
	exit 2
fi
chmod 0600 "$run_root/broker-process.txt"

permitmark_scan_roots="$run_root_relative artifacts/gates/WP-12"
if test -d artifacts/gates/WP-10; then
	permitmark_scan_roots="$permitmark_scan_roots artifacts/gates/WP-10"
fi
# Paths are constrained repository-relative artifact roots and contain no spaces.
# shellcheck disable=SC2086
run scripts/verify-no-secret-artifacts.sh $permitmark_scan_roots
signature_observation_digest=$(shasum -a 256 "$verification/notarized-candidate-observation.txt" | awk '{print $1}')
install_observation_digest=$(shasum -a 256 "$observation" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
chain_head=$(jq -er '.chain_head' "$observation")
{
	printf 'kind=permitmark-wp12-synthetic-qualification-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'gate_source_commit=%s\n' "$(git rev-parse HEAD)"
	printf 'candidate_source_commit=%s\n' "$candidate_commit"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'identity_sha256=%s\n' "$identity_sha256"
	printf 'team_id=%s\n' "$team_id"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'production_source_diff_from_candidate=clean;cmd_internal_go_mod_go_sum\n'
	printf 'notarized_wp10_manifest_sha256=%s\n' "$wp10_manifest_digest"
	printf 'notarized_wp11_independent_verdict_sha256=%s\n' "$wp11_verdict_digest"
	printf 'notarized_candidate_observation_sha256=%s\n' "$signature_observation_digest"
	printf 'synthetic_cycles=%s\n' "$synthetic_cycles"
	printf 'synthetic_decisions=%s;allow=20;ask=20;deny=20\n' "$synthetic_decisions"
	printf 'synthetic_evidence_chain=PASS;sequence=%s;anchor_match=true;chain_head=%s\n' "$synthetic_decisions" "$chain_head"
	printf 'synthetic_chain_head=%s\n' "$chain_head"
	printf 'broker_recovery=PASS;bound_to_independent_notarized_wp11_kill_matrix\n'
	printf 'keychain_locked_behavior=PASS;simulated_fail_closed;no_fallback\n'
	printf 'redaction_50mib=PASS;bound_to_independent_notarized_wp11\n'
	printf 'hook_contract=PASS;offline\n'
	printf 'native_exact_notarized_candidate=PASS;keychain_ipc_hooks_evidence_dashboard_cleanup\n'
	printf 'secret_artifact_scan=PASS;raw_and_four_base64_forms\n'
	printf 'helper_binary_sha256=%s\n' "$helper_digest"
	printf 'install_observation_sha256=%s\n' "$install_observation_digest"
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13\n'
	printf 'qualifying_real_work_hours=0;not_required_by_revised_acceptance\n'
	printf 'residual_risk=ACCEPTED;no_long_duration_real_work_usability_update_or_sleep_reboot_observation\n'
	printf 'notarization=PASS;Accepted;submission_id=%s\n' "$submission_id"
	printf 'notary_ticket_binding=PASS;exact_binary_cdhash_and_arm64\n'
	printf 'gatekeeper_assessment=NOT_APPLICABLE;standalone_Mach-O_is_not_an_app\n'
	printf 'stapling=NOT_APPLICABLE;standalone_binary_ticket_cannot_be_stapled\n'
	printf 'publication=UNPERFORMED\n'
	printf 'verdict=WP-12 SYNTHETIC QUALIFICATION PASS; REAL-WORK DOGFOOD WAIVED AND UNPERFORMED\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-12 SYNTHETIC QUALIFICATION PASS; REAL-WORK DOGFOOD WAIVED AND UNPERFORMED\nartifacts: %s\n' "$run_root_relative"
