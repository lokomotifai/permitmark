#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-13 handoff rehearsal requires a clean tracked and untracked tree' >&2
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

artifact_parent=artifacts/gates/WP-13/rehearsal
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-13 "$artifact_parent"
run_root=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
handoff="$run_root/handoff-preview.md"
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
		printf 'status=%s\nverdict=WP-13 HANDOFF REHEARSAL FAIL; NOT A RELEASE CANDIDATE\n' "$status" >>"$log"
		printf 'WP-13 handoff rehearsal failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run make gate-wp12-rehearsal
wp12_root=$(ls -td artifacts/gates/WP-12/rehearsal/run.* | head -1)
wp12_manifest="$wp12_root/manifest.txt"
commit=$(git rev-parse HEAD)
grep -Fx 'kind=permitmark-wp12-rehearsal-v1' "$wp12_manifest" >/dev/null
grep -Fx "commit=$commit" "$wp12_manifest" >/dev/null
grep -Fx 'signing_observation=adhoc_no_team_identifier_preview' "$wp12_manifest" >/dev/null
grep -Fx 'data_scope=synthetic_only' "$wp12_manifest" >/dev/null
grep -Fx 'qualifying_hours=0' "$wp12_manifest" >/dev/null
grep -Fx 'official_wp12_status=REPLACED;use_exact_signed_gate-wp12-synthetic' "$wp12_manifest" >/dev/null
grep -Fx 'verdict=WP-12 LEGACY REHEARSAL PASS; NOT SYNTHETIC QUALIFICATION' "$wp12_manifest" >/dev/null
wp12_candidate_digest=$(sed -n 's/^candidate_binary_sha256=//p' "$wp12_manifest")
test -n "$wp12_candidate_digest"

run make gate-release-candidate-local-prep
preparation_root=$(ls -td artifacts/gates/WP-13/preparation/run.* | head -1)
preparation_manifest="$preparation_root/manifest.txt"
grep -Fx 'kind=permitmark-wp13-local-preparation-v1' "$preparation_manifest" >/dev/null
grep -Fx "commit=$commit" "$preparation_manifest" >/dev/null
grep -Fx "candidate_binary_sha256=$wp12_candidate_digest" "$preparation_manifest" >/dev/null
grep -Fx 'signing_observation=adhoc_no_team_identifier_preview' "$preparation_manifest" >/dev/null
grep -Fx 'invariants_passed=11' "$preparation_manifest" >/dev/null
grep -Fx 'wp12=EXTERNAL_INPUT_REQUIRED;revised_exact_signed_synthetic_qualification_not_bound_by_local_prep' "$preparation_manifest" >/dev/null
grep -Fx 'penetration_test=UNPERFORMED;checkpoint_D_requires_separate_authorization_after_revised_WP12' "$preparation_manifest" >/dev/null
grep -Fx 'verdict=WP-13 LOCAL PREPARATION PASS; NOT A RELEASE CANDIDATE' "$preparation_manifest" >/dev/null

wp12_manifest_digest=$(shasum -a 256 "$wp12_manifest" | awk '{print $1}')
preparation_manifest_digest=$(shasum -a 256 "$preparation_manifest" | awk '{print $1}')
{
	printf '# PermitMark WP-13 handoff rehearsal\n\n'
	printf '> NOT A RELEASE CANDIDATE. This synthetic preview records zero qualifying dogfood hours.\n\n'
	printf '## Candidate binding\n\n'
	printf -- '- Commit: `%s`\n' "$commit"
	printf -- '- Ad-hoc preview binary SHA-256: `%s`\n' "$wp12_candidate_digest"
	printf -- '- WP-12 rehearsal manifest SHA-256: `%s`\n' "$wp12_manifest_digest"
	printf -- '- WP-13 local-preparation manifest SHA-256: `%s`\n\n' "$preparation_manifest_digest"
	printf '## Observed technical checks\n\n'
	printf -- '- Synthetic allow/ask/deny, broker restart, simulated Keychain lock/retry, offline Claude contract, and native macOS Keychain/IPC/verify/cleanup: PASS.\n'
	printf -- '- Full local WP-10/WP-13 artifact, race, eleven-invariant, fuzz-smoke, zero-egress, and secret-artifact gates: PASS.\n'
	printf -- '- Candidate digest binding across both rehearsals: PASS.\n\n'
	printf '## Unperformed requirements and blockers\n\n'
	printf -- '- Exact signed WP-10/WP-11 inputs and revised WP-12 synthetic qualification: not supplied to this legacy rehearsal.\n'
	printf -- '- Real-work dogfood: permanently waived by product owner and unperformed; qualifying hours: 0.\n'
	printf -- '- Exact signed-candidate synthetic qualification and final clean-user candidate install: unperformed in this legacy rehearsal.\n'
	printf -- '- Penetration test, notarization, publication, registries, trademark, disclosure operation, CLA approval, and Windows signing: unperformed.\n'
	printf -- '- macOS arm64 is the only native-observed preview; the other four targets remain cross-built only.\n\n'
	printf '## First maintenance commands\n\n```sh\nmake verify-change\nmake verify-nightly\nmake test-hook-contract-offline\n```\n\n'
	printf 'Cold resume: read `docs/public-release.md` and `packaging/public-launch-status.json`, keep official gates fail-closed, and replace this rehearsal only with exact stable-signed and independently observed evidence.\n'
} >"$handoff"
chmod 0600 "$handoff"

run scripts/verify-no-secret-artifacts.sh "$run_root" dist artifacts/gates/WP-10 artifacts/gates/WP-12 artifacts/gates/WP-13/preparation
handoff_digest=$(shasum -a 256 "$handoff" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp13-handoff-rehearsal-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$commit"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'candidate_binary_sha256=%s\n' "$wp12_candidate_digest"
	printf 'candidate_binding=PASS;wp12_rehearsal_and_wp13_preparation\n'
	printf 'wp12_rehearsal_manifest_sha256=%s\n' "$wp12_manifest_digest"
	printf 'wp13_preparation_manifest_sha256=%s\n' "$preparation_manifest_digest"
	printf 'handoff_preview_sha256=%s\n' "$handoff_digest"
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'qualifying_hours=0\n'
	printf 'independent_install=UNPERFORMED\n'
	printf 'publication=UNPERFORMED\n'
	printf 'official_wp12=UNPERFORMED;requires_exact_signed_synthetic_gate\n'
	printf 'official_wp13=BLOCKED\n'
	printf 'verdict=WP-13 HANDOFF REHEARSAL PASS; NOT A RELEASE CANDIDATE\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-13 HANDOFF REHEARSAL PASS; NOT A RELEASE CANDIDATE\nartifacts: %s\n' "$run_root"
