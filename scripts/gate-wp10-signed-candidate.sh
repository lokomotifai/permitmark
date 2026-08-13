#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'signed WP-10 gate requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"
: "${GOVULNDB:?GOVULNDB must name the authorized local file:// vulnerability database}"
: "${PERMITMARK_SIGNING_IDENTITY_SHA1:?PERMITMARK_SIGNING_IDENTITY_SHA1 is required}"
: "${PERMITMARK_SIGNING_TEAM_ID:?PERMITMARK_SIGNING_TEAM_ID is required}"
: "${PERMITMARK_SIGNING_CERT_SHA256:?PERMITMARK_SIGNING_CERT_SHA256 is required}"
case "$GOVULNDB" in
	file:///*) ;;
	*) printf '%s\n' 'GOVULNDB must be an absolute file:// URL' >&2; exit 2 ;;
esac
test "$PERMITMARK_SIGNING_IDENTITY_SHA1" = BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9
test "$PERMITMARK_SIGNING_TEAM_ID" = FF83T227P2
test "$PERMITMARK_SIGNING_CERT_SHA256" = 97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a

login_keychain=$(security default-keychain -d user | tr -d '"[:space:]')
test -n "$login_keychain"
identity_count=$(security find-identity -v -p codesigning "$login_keychain" | awk -v expected="$PERMITMARK_SIGNING_IDENTITY_SHA1" '$2 == expected && index($0, "Developer ID Application:") { count++ } END { print count + 0 }')
test "$identity_count" -eq 1

artifact_parent=artifacts/gates/WP-10/signed
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-10 "$artifact_parent"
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
		status=$?
		printf 'status=%s\nverdict=WP-10 SIGNED CANDIDATE FAIL\n' "$status" >>"$log"
		printf 'WP-10 signed candidate failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run make gate-wp10-snapshot
wp10_root=$(ls -td artifacts/gates/WP-10/run.* | head -1)
wp10_manifest="$wp10_root/manifest.txt"
grep -Fx "commit=$(git rev-parse HEAD)" "$wp10_manifest" >/dev/null
grep -Fx 'verdict=WP-10 MAKER PASS' "$wp10_manifest" >/dev/null

version=$(jq -er '.version' dist/snapshot.json)
source_candidate="dist/permitmark_${version}_darwin_arm64/permitmark"
candidate="$run_root/permitmark"
cp "$source_candidate" "$candidate"
chmod 0700 "$candidate"
run codesign --force --sign "$PERMITMARK_SIGNING_IDENTITY_SHA1" --options runtime --timestamp=none "$candidate"
chmod 0500 "$candidate"
run scripts/verify-signed-candidate.sh "$candidate" "$PERMITMARK_SIGNING_IDENTITY_SHA1" "$PERMITMARK_SIGNING_TEAM_ID" "$PERMITMARK_SIGNING_CERT_SHA256" "$verification"

candidate_digest=$(shasum -a 256 "$candidate" | awk '{print $1}')
candidate_version=$($candidate --version)
printf '%s\n' "$candidate_version" | grep -F "permitmark $version ($(git rev-parse HEAD)," >/dev/null
go version -m "$candidate" >"$run_root/build-info.txt"
chmod 0600 "$run_root/build-info.txt"
awk '$1 == "build" && $2 == "vcs.modified=false" { found = 1 } END { exit !found }' "$run_root/build-info.txt"
awk -v expected="vcs.revision=$(git rev-parse HEAD)" '$1 == "build" && $2 == expected { found = 1 } END { exit !found }' "$run_root/build-info.txt"

helper="$run_root/wp13install"
run go build -trimpath -o "$helper" ./test/integration/wp13install
chmod 0700 "$helper"
run "$helper" -candidate "$candidate" -expected-sha256 "$candidate_digest" -artifact-root "$install_artifacts"
rm -f "$helper"
observation="$install_artifacts/install-observation.json"
test "$(jq -er '.candidate_sha256' "$observation")" = "$candidate_digest"
test "$(jq -er '.final_sequence' "$observation")" -eq 3
test "$(jq -er '.anchor_match' "$observation")" = true
test "$(jq -er '.keychain_cleanup' "$observation")" = 'PASS;managed_value_signing_seed_anchor_absent'
test "$(jq -er '.state_cleanup' "$observation")" = 'PASS;ownership_marked_state_absent'

run scripts/verify-no-secret-artifacts.sh "$run_root_relative" dist artifacts/gates/WP-10
wp10_manifest_digest=$(shasum -a 256 "$wp10_manifest" | awk '{print $1}')
signature_observation_digest=$(shasum -a 256 "$verification/signed-candidate-observation.txt" | awk '{print $1}')
install_observation_digest=$(shasum -a 256 "$observation" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp10-signed-candidate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'publication=UNPERFORMED\n'
	printf 'notarization=UNPERFORMED\n'
	printf 'candidate_version=%s\n' "$candidate_version"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'candidate_relative_path=%s\n' "${candidate#"$repository_root/"}"
	printf 'identity_sha1=%s\n' "$PERMITMARK_SIGNING_IDENTITY_SHA1"
	printf 'identity_sha256=%s\n' "$PERMITMARK_SIGNING_CERT_SHA256"
	printf 'team_id=%s\n' "$PERMITMARK_SIGNING_TEAM_ID"
	printf 'apple_signature=PASS;developer_id_application;hardened_runtime;timestamp_none\n'
	printf 'wp10_snapshot_manifest_sha256=%s\n' "$wp10_manifest_digest"
	printf 'signature_observation_sha256=%s\n' "$signature_observation_digest"
	printf 'native_exact_candidate_install_sha256=%s\n' "$install_observation_digest"
	printf 'native_keychain_continuity=PASS;exact_signed_candidate\n'
	printf 'archives=5;unsigned_preview_snapshot\n'
	printf 'sboms_spdx23=5\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'wp11_signed_independent=UNPERFORMED\n'
	printf 'wp12_clock=NOT_STARTED\n'
	printf 'verdict=WP-10 SIGNED CANDIDATE PASS; LOCAL DOGFOOD ONLY; NOT NOTARIZED\n'
} >"$manifest"
chmod 0600 "$manifest"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f ! -name permitmark -exec chmod 0600 {} \;
chmod 0500 "$candidate"
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-10 SIGNED CANDIDATE PASS; LOCAL DOGFOOD ONLY; NOT NOTARIZED\nartifacts: %s\n' "$run_root_relative"
