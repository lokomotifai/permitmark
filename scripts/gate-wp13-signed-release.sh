#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-13 signed release gate requires a clean tracked and untracked tree' >&2
	exit 2
fi
test "$(go env GOOS)" = darwin
test "$(go env GOARCH)" = arm64
test -z "$(git remote)"
: "${WP13_RELEASE_CANDIDATE:?WP13_RELEASE_CANDIDATE must name the exact notarized candidate}"
: "${WP13_RELEASE_WP10_MANIFEST:?WP13_RELEASE_WP10_MANIFEST must name the notarized WP-10 manifest}"
: "${WP13_RELEASE_WP11_VERDICT:?WP13_RELEASE_WP11_VERDICT must name the independent notarized WP-11 verdict}"
: "${WP13_RELEASE_WP12_MANIFEST:?WP13_RELEASE_WP12_MANIFEST must name the revised WP-12 synthetic manifest}"

candidate_commit=6210186e73794e306d990b7b66fffdf728e40410
candidate_digest=0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad
identity_sha1=BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9
identity_sha256=97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a
team_id=FF83T227P2
wp10_manifest_digest=313522556d6436dcbbfe1e88a0b22c0247e939a637717edc7f33ab9cbdc85560
wp11_verdict_digest=397449ac75099986e7420f1142db851e9cfe4a4068d1f73686e1a5e7626cd0de
wp12_manifest_digest=4ba6a1f1cbd27902a7706f6fc3002dfa5f5079a3aecd02d7df3f863056686f70
submission_id=8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92
version=0.1.0-preview.0

for permitmark_input in \
	"$WP13_RELEASE_CANDIDATE" \
	"$WP13_RELEASE_WP10_MANIFEST" \
	"$WP13_RELEASE_WP11_VERDICT" \
	"$WP13_RELEASE_WP12_MANIFEST"; do
	case "$permitmark_input" in
		/*) ;;
		*) printf '%s\n' 'WP-13 signed release inputs must be absolute paths' >&2; exit 2 ;;
	esac
done
test "$(stat -f '%Lp' "$WP13_RELEASE_CANDIDATE")" = 500
test "$(stat -f '%Lp' "$WP13_RELEASE_WP10_MANIFEST")" = 600
test "$(stat -f '%Lp' "$WP13_RELEASE_WP11_VERDICT")" = 600
test "$(stat -f '%Lp' "$WP13_RELEASE_WP12_MANIFEST")" = 600
test "$(shasum -a 256 "$WP13_RELEASE_CANDIDATE" | awk '{print $1}')" = "$candidate_digest"
test "$(shasum -a 256 "$WP13_RELEASE_WP10_MANIFEST" | awk '{print $1}')" = "$wp10_manifest_digest"
test "$(shasum -a 256 "$WP13_RELEASE_WP11_VERDICT" | awk '{print $1}')" = "$wp11_verdict_digest"
test "$(shasum -a 256 "$WP13_RELEASE_WP12_MANIFEST" | awk '{print $1}')" = "$wp12_manifest_digest"
grep -Fx 'kind=permitmark-wp10-notarized-candidate-v1' "$WP13_RELEASE_WP10_MANIFEST" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP13_RELEASE_WP10_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_RELEASE_WP10_MANIFEST" >/dev/null
grep -Fx "submission_id=$submission_id" "$WP13_RELEASE_WP10_MANIFEST" >/dev/null
grep -Fx 'notarization=PASS;Accepted' "$WP13_RELEASE_WP10_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-10 NOTARIZED CANDIDATE PASS; PRIVATE; UNPUBLISHED' "$WP13_RELEASE_WP10_MANIFEST" >/dev/null
grep -Fx 'kind=permitmark-wp11-notarized-independent-verdict-v1' "$WP13_RELEASE_WP11_VERDICT" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP13_RELEASE_WP11_VERDICT" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_RELEASE_WP11_VERDICT" >/dev/null
grep -Fx 'notarization=PASS;Accepted;statusCode=0;issues=null' "$WP13_RELEASE_WP11_VERDICT" >/dev/null
grep -Fx 'unresolved_findings=0' "$WP13_RELEASE_WP11_VERDICT" >/dev/null
grep -Fx 'verdict=PASS' "$WP13_RELEASE_WP11_VERDICT" >/dev/null
grep -Fx "candidate_source_commit=$candidate_commit" "$WP13_RELEASE_WP12_MANIFEST" >/dev/null
grep -Fx "candidate_binary_sha256=$candidate_digest" "$WP13_RELEASE_WP12_MANIFEST" >/dev/null
grep -Fx "notarization=PASS;Accepted;submission_id=$submission_id" "$WP13_RELEASE_WP12_MANIFEST" >/dev/null
grep -Fx 'verdict=WP-12 SYNTHETIC QUALIFICATION PASS; REAL-WORK DOGFOOD WAIVED AND UNPERFORMED' "$WP13_RELEASE_WP12_MANIFEST" >/dev/null
git diff --quiet "$candidate_commit"..HEAD -- cmd internal go.mod go.sum

artifact_parent=artifacts/gates/WP-13/signed-release
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-13 "$artifact_parent"
run_root_relative=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
run_root="$repository_root/$run_root_relative"
release_root="$run_root/release"
primary_root="$release_root"
repro_root="$run_root/binaries-reproducible"
stage_root="$run_root/stage"
verification_root="$run_root/verification"
mkdir -p "$release_root" "$primary_root" "$repro_root" "$stage_root" "$verification_root"
chmod 0700 "$run_root" "$release_root" "$primary_root" "$repro_root" "$stage_root" "$verification_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
: >"$log"
chmod 0600 "$log"

export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT

source_parent=$(mktemp -d /private/tmp/permitmark-wp13-source.XXXXXXXX)
source_checkout="$source_parent/repository"
trap 'rm -rf "$source_parent"' EXIT HUP INT TERM

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		permitmark_status=$?
		printf 'status=%s\nverdict=WP-13 SIGNED RELEASE FAIL\n' "$permitmark_status" >>"$log"
		printf 'WP-13 signed release failed; see %s\n' "$log" >&2
		exit "$permitmark_status"
	fi
}

build_set() {
	permitmark_output_root=$1
	for permitmark_target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
		permitmark_os=${permitmark_target%/*}
		permitmark_arch=${permitmark_target#*/}
		permitmark_target_name="permitmark_${version}_${permitmark_os}_${permitmark_arch}"
		permitmark_binary_name=permitmark
		if test "$permitmark_os" = windows; then permitmark_binary_name=permitmark.exe; fi
		mkdir -p "$permitmark_output_root/$permitmark_target_name"
		chmod 0700 "$permitmark_output_root/$permitmark_target_name"
		(
			cd "$source_checkout"
			CGO_ENABLED=0 GOOS="$permitmark_os" GOARCH="$permitmark_arch" GOAMD64=v1 GOARM64=v8.0 \
				go build -trimpath -buildvcs=true \
				-ldflags "-s -w -X github.com/lokomotifai/permitmark/internal/app.Version=$version -X github.com/lokomotifai/permitmark/internal/app.Commit=$candidate_commit" \
				-o "$permitmark_output_root/$permitmark_target_name/$permitmark_binary_name" ./cmd/permitmark
		)
		chmod 0700 "$permitmark_output_root/$permitmark_target_name/$permitmark_binary_name"
	done
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run git clone --quiet --no-hardlinks "$repository_root" "$source_checkout"
run git -C "$source_checkout" remote remove origin
run git -C "$source_checkout" checkout --quiet --detach "$candidate_commit"
run test -z "$(git -C "$source_checkout" status --porcelain --untracked-files=all)"
run test ! -f "$source_checkout/.git/objects/info/alternates"
run build_set "$primary_root"
run build_set "$repro_root"

for permitmark_target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	permitmark_os=${permitmark_target%/*}
	permitmark_arch=${permitmark_target#*/}
	permitmark_target_name="permitmark_${version}_${permitmark_os}_${permitmark_arch}"
	permitmark_binary_name=permitmark
	if test "$permitmark_os" = windows; then permitmark_binary_name=permitmark.exe; fi
	run cmp "$primary_root/$permitmark_target_name/$permitmark_binary_name" "$repro_root/$permitmark_target_name/$permitmark_binary_name"
done

signed_target_root="$primary_root/permitmark_${version}_darwin_arm64"
cp "$WP13_RELEASE_CANDIDATE" "$signed_target_root/permitmark"
chmod 0500 "$signed_target_root/permitmark"
wp10_root=$(dirname -- "$WP13_RELEASE_WP10_MANIFEST")
wp10_archive="$wp10_root/permitmark-notarization.zip"
wp10_submission_info="$wp10_root/submission-info.json"
wp10_notary_log="$wp10_root/notary-log.json"
test "$(stat -f '%Lp' "$wp10_archive")" = 600
test "$(stat -f '%Lp' "$wp10_submission_info")" = 600
test "$(stat -f '%Lp' "$wp10_notary_log")" = 600
run scripts/verify-notarized-candidate.sh \
	"$signed_target_root/permitmark" "$wp10_archive" "$wp10_submission_info" "$wp10_notary_log" \
	"$identity_sha1" "$team_id" "$identity_sha256" "$verification_root"
test "$(shasum -a 256 "$signed_target_root/permitmark" | awk '{print $1}')" = "$candidate_digest"
test "$("$signed_target_root/permitmark" --version)" = "permitmark $version ($candidate_commit, $(go env GOVERSION), darwin/arm64)"

source_epoch=$(git show -s --format=%ct "$candidate_commit")
source_time=$(date -u -r "$source_epoch" '+%Y-%m-%dT%H:%M:%SZ')
for permitmark_target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	permitmark_os=${permitmark_target%/*}
	permitmark_arch=${permitmark_target#*/}
	permitmark_target_name="permitmark_${version}_${permitmark_os}_${permitmark_arch}"
	permitmark_binary_name=permitmark
	permitmark_archive_format=tar.gz
	permitmark_archive_name="$permitmark_target_name.tar.gz"
	if test "$permitmark_os" = windows; then
		permitmark_binary_name=permitmark.exe
		permitmark_archive_format=zip
		permitmark_archive_name="$permitmark_target_name.zip"
	fi
	permitmark_stage="$stage_root/$permitmark_target_name"
	mkdir -p "$permitmark_stage"
	chmod 0700 "$permitmark_stage"
	cp "$primary_root/$permitmark_target_name/$permitmark_binary_name" "$permitmark_stage/$permitmark_binary_name"
	cp LICENSE NOTICE README.md CHECKSUMS.md "$permitmark_stage/"
	chmod 0700 "$permitmark_stage/$permitmark_binary_name"
	chmod 0600 "$permitmark_stage/LICENSE" "$permitmark_stage/NOTICE" "$permitmark_stage/README.md" "$permitmark_stage/CHECKSUMS.md"
	run go run ./test/releasearchive -format "$permitmark_archive_format" -output "$release_root/$permitmark_archive_name" -root "$permitmark_stage" -epoch "$source_epoch"
	run go run ./test/releasesbom -binary "$primary_root/$permitmark_target_name/$permitmark_binary_name" -output "$release_root/$permitmark_archive_name.spdx.json" -artifact "$permitmark_archive_name" -version "$version" -commit "$candidate_commit" -created "$source_time"
done

packaging_commit=$(git rev-parse HEAD)
platform_support_digest=$(shasum -a 256 packaging/platform-support.json | awk '{print $1}')
jq -n \
	--arg version "$version" \
	--arg candidate_commit "$candidate_commit" \
	--arg packaging_commit "$packaging_commit" \
	--arg source_time "$source_time" \
	--arg go_version "$(go env GOVERSION)" \
	--arg platform_support_sha256 "$platform_support_digest" \
	--arg candidate_sha256 "$candidate_digest" \
	--arg identity_sha1 "$identity_sha1" \
	--arg identity_sha256 "$identity_sha256" \
	--arg team_id "$team_id" \
	--arg submission_id "$submission_id" \
	'{schema_version:1, kind:"permitmark-local-unpublished-notarized-candidate-release-bundle", version:$version, commit:$candidate_commit, packaging_commit:$packaging_commit, source_time:$source_time, go_version:$go_version, cgo_enabled:false, trimpath:true, published:false, signed:true, notarized:true, notarization_submission_id:$submission_id, platform_support_sha256:$platform_support_sha256, signed_candidate_sha256:$candidate_sha256, identity_sha1:$identity_sha1, identity_sha256:$identity_sha256, team_id:$team_id, signature_scope:"darwin_arm64_exact_notarized_candidate_only", other_targets:"unsigned_cross_built_preview", real_work_dogfood:"UNPERFORMED;PERMANENTLY_WAIVED", residual_risk:"ACCEPTED;no_long_duration_real_work_usability_update_or_sleep_reboot_observation"}' \
	>"$release_root/snapshot.json"
chmod 0600 "$release_root/snapshot.json"

module_graph="$run_root/module-graph.txt"
(cd "$source_checkout" && go mod graph) >"$module_graph"
chmod 0600 "$module_graph"
module_graph_digest=$(shasum -a 256 "$module_graph" | awk '{print $1}')
go_mod_digest=$(git show "$candidate_commit:go.mod" | shasum -a 256 | awk '{print $1}')
go_sum_digest=$(git show "$candidate_commit:go.sum" | shasum -a 256 | awk '{print $1}')
subjects="$run_root/subjects.tsv"
find "$release_root" -maxdepth 1 -type f \( -name '*.tar.gz' -o -name '*.zip' -o -name '*.spdx.json' -o -name snapshot.json \) -print | sort | while IFS= read -r permitmark_subject; do
	printf '%s\t%s\n' "${permitmark_subject##*/}" "$(shasum -a 256 "$permitmark_subject" | awk '{print $1}')"
done >"$subjects"
chmod 0600 "$subjects"
subjects_json="$run_root/subjects.json"
jq -Rn '[inputs | split("\t") | {name:.[0], digest:{sha256:.[1]}}]' <"$subjects" >"$subjects_json"
chmod 0600 "$subjects_json"
jq -n \
	--slurpfile subjects "$subjects_json" \
	--arg candidate_commit "$candidate_commit" \
	--arg packaging_commit "$packaging_commit" \
	--arg version "$version" \
	--arg go_version "$(go env GOVERSION)" \
	--arg source_time "$source_time" \
	--arg go_mod_digest "$go_mod_digest" \
	--arg go_sum_digest "$go_sum_digest" \
	--arg module_graph_digest "$module_graph_digest" \
	'{_type:"https://in-toto.io/Statement/v1", subject:$subjects[0], predicateType:"https://slsa.dev/provenance/v1", predicate:{buildDefinition:{buildType:"urn:permitmark:local-notarized-candidate-release-bundle:v1", externalParameters:{version:$version,cgoEnabled:false,trimpath:true,published:false}, internalParameters:{goVersion:$go_version,signatureScope:"darwin_arm64_exact_notarized_candidate_only"}, resolvedDependencies:[{uri:"git+local:permitmark-candidate",digest:{gitCommit:$candidate_commit}},{uri:"git+local:permitmark-packaging",digest:{gitCommit:$packaging_commit}},{uri:"file:go.mod",digest:{sha256:$go_mod_digest}},{uri:"file:go.sum",digest:{sha256:$go_sum_digest}},{uri:"urn:permitmark:go-module-graph",digest:{sha256:$module_graph_digest}}]},runDetails:{builder:{id:"urn:permitmark:builder:local-notarized-release-v1"},metadata:{invocationId:$packaging_commit,startedOn:$source_time,finishedOn:$source_time}}}}' \
	>"$release_root/provenance.intoto.jsonl"
chmod 0600 "$release_root/provenance.intoto.jsonl"
(
	cd "$release_root"
	find . -maxdepth 1 -type f ! -name checksums.txt -print | sed 's#^./##' | sort | while IFS= read -r permitmark_artifact; do
		shasum -a 256 "$permitmark_artifact"
	done >checksums.txt
	chmod 0600 checksums.txt
)

release_relative=${release_root#"$repository_root/"}
export PERMITMARK_EXPECT_SIGNED_ARM64=1
export PERMITMARK_EXPECT_NOTARIZED_ARM64=1
export PERMITMARK_SIGNED_CANDIDATE="$WP13_RELEASE_CANDIDATE"
export PERMITMARK_NOTARIZATION_ARCHIVE="$wp10_archive"
export PERMITMARK_NOTARIZATION_INFO="$wp10_submission_info"
export PERMITMARK_NOTARIZATION_LOG="$wp10_notary_log"
run scripts/verify-artifact.sh "$release_relative"
unset PERMITMARK_EXPECT_SIGNED_ARM64 PERMITMARK_EXPECT_NOTARIZED_ARM64 PERMITMARK_SIGNED_CANDIDATE
unset PERMITMARK_NOTARIZATION_ARCHIVE PERMITMARK_NOTARIZATION_INFO PERMITMARK_NOTARIZATION_LOG
permitmark_scan_roots=$run_root_relative
for permitmark_optional_root in artifacts/gates/WP-10 artifacts/gates/WP-12; do
	if test -d "$permitmark_optional_root"; then
		permitmark_scan_roots="$permitmark_scan_roots $permitmark_optional_root"
	fi
done
# Paths are constrained repository-relative artifact roots and contain no spaces.
# shellcheck disable=SC2086
run scripts/verify-no-secret-artifacts.sh $permitmark_scan_roots

checksums_digest=$(shasum -a 256 "$release_root/checksums.txt" | awk '{print $1}')
provenance_digest=$(shasum -a 256 "$release_root/provenance.intoto.jsonl" | awk '{print $1}')
metadata_digest=$(shasum -a 256 "$release_root/snapshot.json" | awk '{print $1}')
signature_observation_digest=$(shasum -a 256 "$verification_root/notarized-candidate-observation.txt" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
{
	printf 'kind=permitmark-notarized-release-candidate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$candidate_commit"
	printf 'packaging_commit=%s\n' "$packaging_commit"
	printf 'candidate_binary_sha256=%s\n' "$candidate_digest"
	printf 'team_id=%s\n' "$team_id"
	printf 'identity_sha256=%s\n' "$identity_sha256"
	printf 'tracked_and_untracked_tree=clean\n'
	printf 'network=disabled\n'
	printf 'production_source_diff_from_candidate=clean;cmd_internal_go_mod_go_sum\n'
	printf 'apple_signature=PASS;secure_timestamp\n'
	printf 'apple_signature_scope=darwin_arm64_exact_notarized_candidate_only;other_targets_unsigned_preview\n'
	printf 'notarized_candidate_observation_sha256=%s\n' "$signature_observation_digest"
	printf 'notarized_wp10=PASS\n'
	printf 'notarized_wp10_manifest_sha256=%s\n' "$wp10_manifest_digest"
	printf 'notarized_wp11_independent=PASS\n'
	printf 'notarized_wp11_independent_verdict_sha256=%s\n' "$wp11_verdict_digest"
	printf 'wp12_synthetic_qualification=PASS\n'
	printf 'wp12_synthetic_manifest_sha256=%s\n' "$wp12_manifest_digest"
	printf 'archives=5\n'
	printf 'sboms_spdx23=5\n'
	printf 'reproducible_cross_builds=PASS;targets=5;pre_sign_darwin_arm64_match=true\n'
	printf 'release_bundle_relative_path=%s\n' "$release_relative"
	printf 'release_checksums_sha256=%s\n' "$checksums_digest"
	printf 'release_provenance_sha256=%s\n' "$provenance_digest"
	printf 'release_metadata_sha256=%s\n' "$metadata_digest"
	printf 'darwin_arm64=preview_native_observed_exact_developer_id_candidate_notarized\n'
	printf 'darwin_amd64=preview_cross_built_unsigned_native_unperformed\n'
	printf 'linux_amd64=preview_cross_built_unsigned_native_unperformed\n'
	printf 'linux_arm64=preview_cross_built_unsigned_native_unperformed\n'
	printf 'windows_amd64=preview_cross_built_unsigned_native_unperformed\n'
	printf 'real_work_dogfood=UNPERFORMED;PERMANENTLY_WAIVED_BY_PRODUCT_OWNER_2026-08-13\n'
	printf 'residual_risk=ACCEPTED;no_long_duration_real_work_usability_update_or_sleep_reboot_observation\n'
	printf 'notarization=PASS;Accepted;submission_id=%s\n' "$submission_id"
	printf 'notary_ticket_binding=PASS;exact_binary_cdhash_and_arm64\n'
	printf 'gatekeeper_assessment=NOT_APPLICABLE;standalone_Mach-O_is_not_an_app\n'
	printf 'stapling=NOT_APPLICABLE;standalone_binary_ticket_cannot_be_stapled\n'
	printf 'publication=UNPERFORMED\n'
	printf 'penetration_test=UNPERFORMED;checkpoint_D_requires_separate_authorization\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	printf 'verdict=WP-13 NOTARIZED RELEASE BUNDLE PASS; UNPUBLISHED\n'
} >"$manifest"
chmod 0600 "$manifest"
rm -rf "$stage_root" "$repro_root"
find "$run_root" -type d -exec chmod 0700 {} \;
find "$run_root" -type f -exec chmod 0600 {} \;
find "$primary_root" -type f -name permitmark -exec chmod 0500 {} \;
find "$primary_root" -type f -name permitmark.exe -exec chmod 0500 {} \;
test -z "$(git status --porcelain --untracked-files=all)"
printf 'WP-13 NOTARIZED RELEASE BUNDLE PASS; UNPUBLISHED\nartifacts: %s\n' "$run_root_relative"
