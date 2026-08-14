#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'notarized WP-10 gate requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"
: "${PERMITMARK_NOTARIZED_CANDIDATE:?PERMITMARK_NOTARIZED_CANDIDATE is required}"
: "${PERMITMARK_NOTARIZATION_ARCHIVE:?PERMITMARK_NOTARIZATION_ARCHIVE is required}"
: "${PERMITMARK_NOTARIZATION_INFO:?PERMITMARK_NOTARIZATION_INFO is required}"
: "${PERMITMARK_NOTARIZATION_LOG:?PERMITMARK_NOTARIZATION_LOG is required}"

candidate_commit=6210186e73794e306d990b7b66fffdf728e40410
candidate_digest=0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad
pre_sign_digest=33f00c4976ced86444868e494158f3e62566f73a42d30ab117f836d074a68193
archive_digest=f2cff45c8600e499b77ef5099fda5fb92c8f33d0281d878b987dfe2fc2677313
submission_id=8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92
identity_sha1=BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9
identity_sha256=97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a
team_id=FF83T227P2
version=0.1.0-preview.0

for permitmark_input in \
	"$PERMITMARK_NOTARIZED_CANDIDATE" \
	"$PERMITMARK_NOTARIZATION_ARCHIVE" \
	"$PERMITMARK_NOTARIZATION_INFO" \
	"$PERMITMARK_NOTARIZATION_LOG"; do
	case "$permitmark_input" in
		/*) ;;
		*) printf '%s\n' 'notarized WP-10 inputs must be absolute paths' >&2; exit 2 ;;
	esac
	test -f "$permitmark_input"
done
test "$(stat -f '%Lp' "$PERMITMARK_NOTARIZED_CANDIDATE")" = 500
test "$(stat -f '%Lp' "$PERMITMARK_NOTARIZATION_ARCHIVE")" = 600
test "$(stat -f '%Lp' "$PERMITMARK_NOTARIZATION_INFO")" = 600
test "$(stat -f '%Lp' "$PERMITMARK_NOTARIZATION_LOG")" = 600
test "$(shasum -a 256 "$PERMITMARK_NOTARIZED_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test "$(shasum -a 256 "$PERMITMARK_NOTARIZATION_ARCHIVE" | awk '{print $1}')" = "$archive_digest"
test "$(jq -er 'select(.status == "Accepted") | .id' "$PERMITMARK_NOTARIZATION_INFO")" = "$submission_id"
test "$(printf '%s' "$(jq -er '.jobId' "$PERMITMARK_NOTARIZATION_LOG")" | tr '[:upper:]' '[:lower:]')" = "$submission_id"
git diff --quiet "$candidate_commit"..HEAD -- cmd internal go.mod go.sum

artifact_parent=artifacts/gates/WP-10/notarized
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

candidate="$run_root/permitmark"
archive="$run_root/permitmark-notarization.zip"
submission_info="$run_root/submission-info.json"
notary_log="$run_root/notary-log.json"
cp "$PERMITMARK_NOTARIZED_CANDIDATE" "$candidate"
cp "$PERMITMARK_NOTARIZATION_ARCHIVE" "$archive"
cp "$PERMITMARK_NOTARIZATION_INFO" "$submission_info"
cp "$PERMITMARK_NOTARIZATION_LOG" "$notary_log"
chmod 0500 "$candidate"
chmod 0600 "$archive" "$submission_info" "$notary_log"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

source_parent=$(mktemp -d /private/tmp/permitmark-wp10-notarized-source.XXXXXXXX)
source_checkout="$source_parent/repository"
rebuild_one="$source_parent/permitmark.pre-sign.1"
rebuild_two="$source_parent/permitmark.pre-sign.2"
trap 'rm -rf "$source_parent"' EXIT HUP INT TERM

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-10 NOTARIZED CANDIDATE FAIL\n' "$status" >>"$log"
		printf 'WP-10 notarized candidate failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

build_candidate() {
	permitmark_output=$1
	(
		cd "$source_checkout"
		CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOARM64=v8.0 \
			go build -trimpath -buildvcs=true \
			-ldflags "-s -w -X github.com/lokomotifai/permitmark/internal/app.Version=$version -X github.com/lokomotifai/permitmark/internal/app.Commit=$candidate_commit" \
			-o "$permitmark_output" ./cmd/permitmark
	)
	chmod 0700 "$permitmark_output"
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run git clone --quiet --no-hardlinks "$repository_root" "$source_checkout"
run git -C "$source_checkout" remote remove origin
run git -C "$source_checkout" checkout --quiet --detach "$candidate_commit"
run test -z "$(git -C "$source_checkout" status --porcelain --untracked-files=all)"
run test ! -f "$source_checkout/.git/objects/info/alternates"
run build_candidate "$rebuild_one"
run build_candidate "$rebuild_two"
run cmp "$rebuild_one" "$rebuild_two"
test "$(shasum -a 256 "$rebuild_one" | awk '{print $1}')" = "$pre_sign_digest"

run scripts/verify-notarized-candidate.sh \
	"$candidate" "$archive" "$submission_info" "$notary_log" \
	"$identity_sha1" "$team_id" "$identity_sha256" "$verification"

candidate_version=$($candidate --version)
test "$candidate_version" = "permitmark $version ($candidate_commit, $(go env GOVERSION), darwin/arm64)"
go version -m "$candidate" >"$run_root/build-info.txt"
chmod 0600 "$run_root/build-info.txt"
awk '$1 == "build" && $2 == "vcs.modified=false" { found = 1 } END { exit !found }' "$run_root/build-info.txt"
awk -v expected="vcs.revision=$candidate_commit" '$1 == "build" && $2 == expected { found = 1 } END { exit !found }' "$run_root/build-info.txt"

helper="$run_root/wp13install"
run go build -trimpath -o "$helper" ./test/integration/wp13install
chmod 0700 "$helper"
run "$helper" -candidate "$candidate" -expected-sha256 "$candidate_digest" -artifact-root "$install_artifacts"
rm -f "$helper"
observation="$install_artifacts/install-observation.json"
test "$(jq -er '.candidate_sha256' "$observation")" = "$candidate_digest"
test "$(jq -er '.candidate_unchanged' "$observation")" = true
test "$(jq -er '.final_sequence' "$observation")" -eq 3
test "$(jq -er '.anchor_match' "$observation")" = true
test "$(jq -er '.keychain_cleanup' "$observation")" = 'PASS;managed_value_signing_seed_anchor_absent'
test "$(jq -er '.state_cleanup' "$observation")" = 'PASS;ownership_marked_state_absent'

run scripts/verify-no-secret-artifacts.sh "$run_root_relative"
verification_observation="$verification/notarized-candidate-observation.txt"
verification_digest=$(shasum -a 256 "$verification_observation" | awk '{print $1}')
install_digest=$(shasum -a 256 "$observation" | awk '{print $1}')
submission_info_digest=$(shasum -a 256 "$submission_info" | awk '{print $1}')
notary_log_digest=$(shasum -a 256 "$notary_log" | awk '{print $1}')
ticket_contents_digest=$(sed -n 's/^ticket_contents_sha256=//p' "$verification_observation")
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-wp10-notarized-candidate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'gate_source_commit=%s\n' "$(git rev-parse HEAD)"
	printf 'candidate_source_commit=%s\n' "$candidate_commit"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'production_source_diff_from_candidate=clean;cmd_internal_go_mod_go_sum\n'
	printf 'network=apple_timestamp_notary_and_gatekeeper_only\n'
	printf 'publication=UNPERFORMED\n'
	printf 'candidate_version=%s\n' "$candidate_version"
	printf 'pre_sign_binary_sha256=%s\n' "$pre_sign_digest"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'notarization_archive_sha256=%s\n' "$archive_digest"
	printf 'submission_id=%s\n' "$submission_id"
	printf 'submission_status=Accepted\n'
	printf 'submission_info_sha256=%s\n' "$submission_info_digest"
	printf 'notary_log_sha256=%s\n' "$notary_log_digest"
	printf 'ticket_contents_sha256=%s\n' "$ticket_contents_digest"
	printf 'identity_sha1=%s\n' "$identity_sha1"
	printf 'identity_sha256=%s\n' "$identity_sha256"
	printf 'team_id=%s\n' "$team_id"
	printf 'apple_signature=PASS;developer_id_application;hardened_runtime;secure_timestamp\n'
	printf 'notarization=PASS;Accepted\n'
	printf 'notary_ticket_binding=PASS;exact_binary_cdhash_and_arm64\n'
	printf 'gatekeeper_assessment=NOT_APPLICABLE;standalone_Mach-O_is_not_an_app\n'
	printf 'stapling=NOT_APPLICABLE;standalone_binary_ticket_cannot_be_stapled\n'
	printf 'notarized_candidate_observation_sha256=%s\n' "$verification_digest"
	printf 'native_exact_candidate_install_sha256=%s\n' "$install_digest"
	printf 'native_keychain_continuity=PASS;exact_notarized_candidate\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'wp11_notarized_independent=UNPERFORMED\n'
	printf 'wp12_notarized_synthetic=NOT_STARTED\n'
	printf 'verdict=WP-10 NOTARIZED CANDIDATE PASS; PRIVATE; UNPUBLISHED\n'
} >"$manifest"
chmod 0600 "$manifest"

trap - EXIT HUP INT TERM
rm -rf "$source_parent"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f ! -name permitmark -exec chmod 0600 {} \;
chmod 0500 "$candidate"
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-10 NOTARIZED CANDIDATE PASS; PRIVATE; UNPUBLISHED\nartifacts: %s\n' "$run_root_relative"
