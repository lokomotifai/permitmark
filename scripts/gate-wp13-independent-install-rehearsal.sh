#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-13 independent-install rehearsal requires a clean tracked and untracked tree' >&2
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

artifact_parent=artifacts/gates/WP-13/independent-install-rehearsal
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-13 "$artifact_parent"
run_root=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
install_artifacts="$repository_root/$run_root/install"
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
		status=$?
		printf 'status=%s\nverdict=WP-13 INDEPENDENT-INSTALL REHEARSAL FAIL; NOT AN INDEPENDENT VERDICT\n' "$status" >>"$log"
		printf 'WP-13 independent-install rehearsal failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run make gate-wp13-handoff-rehearsal
handoff_root=$(ls -td artifacts/gates/WP-13/rehearsal/run.* | head -1)
handoff_manifest="$handoff_root/manifest.txt"
commit=$(git rev-parse HEAD)
grep -Fx 'kind=permitmark-wp13-handoff-rehearsal-v1' "$handoff_manifest" >/dev/null
grep -Fx "commit=$commit" "$handoff_manifest" >/dev/null
grep -Fx 'official_wp12=UNPERFORMED;requires_exact_signed_synthetic_gate' "$handoff_manifest" >/dev/null
grep -Fx 'official_wp13=BLOCKED' "$handoff_manifest" >/dev/null
grep -Fx 'verdict=WP-13 HANDOFF REHEARSAL PASS; NOT A RELEASE CANDIDATE' "$handoff_manifest" >/dev/null
candidate_digest=$(sed -n 's/^candidate_binary_sha256=//p' "$handoff_manifest")
test -n "$candidate_digest"
version=$(jq -er '.version' dist/snapshot.json)
candidate_relative="dist/permitmark_${version}_darwin_arm64/permitmark"
candidate="$repository_root/$candidate_relative"
test "$(shasum -a 256 "$candidate" | awk '{print $1}')" = "$candidate_digest"

helper="$run_root/wp13install"
run go build -trimpath -o "$helper" ./test/integration/wp13install
chmod 0700 "$helper"
helper_digest=$(shasum -a 256 "$helper" | awk '{print $1}')
run "$helper" -candidate "$candidate" -expected-sha256 "$candidate_digest" -artifact-root "$install_artifacts"
rm -f "$helper"

observation="$install_artifacts/install-observation.json"
test "$(stat -f '%Lp' "$observation")" = 600
test "$(jq -er '.kind' "$observation")" = permitmark-wp13-clean-user-rehearsal-v1
test "$(jq -er '.candidate_sha256' "$observation")" = "$candidate_digest"
test "$(jq -er '.candidate_unchanged' "$observation")" = true
test "$(jq -er '.final_sequence' "$observation")" -eq 3
test "$(jq -er '.anchor_match' "$observation")" = true
test "$(jq -er '.qualifying_dogfood_hours' "$observation")" -eq 0
test "$(jq -er '.live_claude' "$observation")" = UNPERFORMED
test "$(jq -er '.independent_verifier' "$observation")" = 'UNPERFORMED;maker_rehearsal_only'
test "$(shasum -a 256 "$candidate" | awk '{print $1}')" = "$candidate_digest"
run scripts/verify-no-secret-artifacts.sh "$run_root" dist artifacts/gates/WP-10 artifacts/gates/WP-12 artifacts/gates/WP-13/preparation artifacts/gates/WP-13/rehearsal

handoff_manifest_digest=$(shasum -a 256 "$handoff_manifest" | awk '{print $1}')
observation_digest=$(shasum -a 256 "$observation" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp13-independent-install-rehearsal-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$commit"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'install=PASS;private_copy_exact_binary\n'
	printf 'allow_ask_deny=PASS;production_hooks;ask_ticket_explicitly_executed_without_live_claude_ui\n'
	printf 'verify=PASS;sequence=3;anchor_match=true\n'
	printf 'dashboard=PASS;native_ipv4_loopback\n'
	printf 'artifact_scan=PASS;raw_and_four_base64_forms\n'
	printf 'keychain_state_process_cleanup=PASS\n'
	printf 'helper_binary_sha256=%s\n' "$helper_digest"
	printf 'install_observation_sha256=%s\n' "$observation_digest"
	printf 'handoff_rehearsal_manifest_sha256=%s\n' "$handoff_manifest_digest"
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'qualifying_hours=0\n'
	printf 'live_claude=UNPERFORMED\n'
	printf 'independent_verifier=UNPERFORMED;maker_rehearsal_only\n'
	printf 'official_wp12=UNPERFORMED;requires_exact_signed_synthetic_gate\n'
	printf 'official_wp13=BLOCKED\n'
	printf 'verdict=WP-13 INDEPENDENT-INSTALL REHEARSAL PASS; NOT AN INDEPENDENT VERDICT\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-13 INDEPENDENT-INSTALL REHEARSAL PASS; NOT AN INDEPENDENT VERDICT\nartifacts: %s\n' "$run_root"
