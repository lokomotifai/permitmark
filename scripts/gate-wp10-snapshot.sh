#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'WP-10 snapshot gate requires a clean tracked and untracked tree' >&2
	exit 2
fi

artifact_parent=artifacts/gates/WP-10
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

run() {
	printf 'command=' >>"$log"
	printf ' %s' "$@" >>"$log"
	printf '\n' >>"$log"
	if "$@" >>"$log" 2>&1; then
		printf 'status=0\n' >>"$log"
	else
		status=$?
		printf 'status=%s\nverdict=WP-10 FAIL\n' "$status" >>"$log"
		printf 'WP-10 failed; see %s\n' "$log" >&2
		exit "$status"
	fi
}

run test "$GOPROXY" = off
run test "$GOSUMDB" = off
run test "$CGO_ENABLED" = 0
run go mod verify
run make verify-goreleaser-config
run make verify-packaging-metadata
run make verify-workflows
run make verify-cross-build
run make verify-change

require_release_tools=${WP10_REQUIRE_RELEASE_TOOLS:-1}
release_tools=unperformed_missing_checkpoint_N
if command -v goreleaser >/dev/null 2>&1 && command -v govulncheck >/dev/null 2>&1 && command -v syft >/dev/null 2>&1 && test -n "${GOVULNDB:-}"; then
	run make verify-release-tools
	PERMITMARK_SOURCE_COMMIT=$(git rev-parse HEAD)
	export PERMITMARK_SOURCE_COMMIT
	run test "${#PERMITMARK_SOURCE_COMMIT}" -eq 40
	run goreleaser release --snapshot --clean
	mv dist "$run_root/goreleaser-dist"
	run scripts/verify-goreleaser-output.sh "${run_root#"$repository_root/"}/goreleaser-dist"
	release_tools=observed_pass
elif test "$require_release_tools" -eq 1; then
	run make verify-release-tools
fi

run scripts/build-snapshot.sh dist
run scripts/verify-artifact.sh dist
repro_relative="${run_root#"$repository_root/"}/reproducible"
run scripts/build-snapshot.sh "$repro_relative"
run scripts/verify-artifact.sh "$repro_relative"

primary_digests="$run_root/primary-digests.txt"
repro_digests="$run_root/repro-digests.txt"
(
	cd dist
	find . -type f -print | sort | while IFS= read -r artifact; do shasum -a 256 "$artifact"; done
) >"$primary_digests"
(
	cd "$run_root/reproducible"
	find . -type f -print | sort | while IFS= read -r artifact; do shasum -a 256 "$artifact"; done
) >"$repro_digests"
chmod 0600 "$primary_digests" "$repro_digests"
run cmp "$primary_digests" "$repro_digests"

run make gate-platform-native
native_root=$(ls -td artifacts/gates/WP-10/native/run.* | head -1)
native_manifest_digest=$(shasum -a 256 "$native_root/manifest.txt" | awk '{print $1}')
snapshot_checksum_digest=$(shasum -a 256 dist/checksums.txt | awk '{print $1}')
snapshot_provenance_digest=$(shasum -a 256 dist/provenance.intoto.jsonl | awk '{print $1}')
repro_digest=$(shasum -a 256 "$primary_digests" | awk '{print $1}')
gate_log_digest=$(shasum -a 256 "$log" | awk '{print $1}')
goreleaser_version=unperformed
goreleaser_binary_digest=unperformed
govulncheck_binary_digest=unperformed
syft_version=unperformed
syft_binary_digest=unperformed
vulnerability_database_modified=unperformed
vulnerability_database_index_digest=unperformed
if test "$release_tools" = observed_pass; then
	goreleaser_version=$(goreleaser --version | awk '$1=="GitVersion:" {print $2; exit}')
	goreleaser_binary_digest=$(shasum -a 256 "$(command -v goreleaser)" | awk '{print $1}')
	govulncheck_binary_digest=$(shasum -a 256 "$(command -v govulncheck)" | awk '{print $1}')
	syft_version=$(syft version | awk '$1=="Version:" {print $2; exit}')
	syft_binary_digest=$(shasum -a 256 "$(command -v syft)" | awk '{print $1}')
	database_root=${GOVULNDB#file://}
	vulnerability_database_modified=$(jq -er '.modified' "$database_root/index/db.json")
	vulnerability_database_index_digest=$(shasum -a 256 "$database_root/index/db.json" | awk '{print $1}')
fi

{
	printf 'kind=permitmark-wp10-snapshot-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'publication=unperformed\n'
	printf 'snapshot_version=%s\n' "$(jq -r '.version' dist/snapshot.json)"
	printf 'go_version=%s\n' "$(go version)"
	printf 'goreleaser_govulncheck=%s\n' "$release_tools"
	printf 'goreleaser_version=%s\n' "$goreleaser_version"
	printf 'goreleaser_binary_sha256=%s\n' "$goreleaser_binary_digest"
	printf 'govulncheck_binary_sha256=%s\n' "$govulncheck_binary_digest"
	printf 'syft_version=%s\n' "$syft_version"
	printf 'syft_binary_sha256=%s\n' "$syft_binary_digest"
	printf 'vulnerability_database_modified=%s\n' "$vulnerability_database_modified"
	printf 'vulnerability_database_index_sha256=%s\n' "$vulnerability_database_index_digest"
	printf 'archives=5\n'
	printf 'sboms_spdx23=5\n'
	printf 'checksums_sha256=%s\n' "$snapshot_checksum_digest"
	printf 'provenance_sha256=%s\n' "$snapshot_provenance_digest"
	printf 'reproducible_file_digest_manifest_sha256=%s\n' "$repro_digest"
	printf 'native_manifest_sha256=%s\n' "$native_manifest_digest"
	printf 'native_platform=%s/%s\n' "$(go env GOOS)" "$(go env GOARCH)"
	printf 'darwin_arm64=preview_native_observed_adhoc_signing\n'
	printf 'darwin_amd64=preview_cross_built_native_unperformed\n'
	printf 'linux_amd64=preview_cross_built_native_unperformed\n'
	printf 'linux_arm64=preview_cross_built_native_unperformed\n'
	printf 'windows_amd64=preview_cross_built_native_unperformed\n'
	printf 'gate_log_sha256=%s\n' "$gate_log_digest"
	if test "$release_tools" = observed_pass; then
		printf 'verdict=WP-10 MAKER PASS\n'
	else
		printf 'verdict=WP-10 LOCAL CORE PASS; RELEASE TOOL CHECKPOINT PENDING\n'
	fi
} >"$manifest"
chmod 0600 "$manifest"

if test "$release_tools" = observed_pass; then
	printf 'WP-10 MAKER PASS\nartifacts: %s\n' "$run_root"
else
	printf 'WP-10 LOCAL CORE PASS; RELEASE TOOL CHECKPOINT PENDING\nartifacts: %s\n' "$run_root"
fi
