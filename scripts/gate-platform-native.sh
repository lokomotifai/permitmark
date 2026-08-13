#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
native_os=$(go env GOOS)
native_arch=$(go env GOARCH)
if test "$native_os" != darwin; then
	printf 'native platform gate is unperformed on %s/%s in this local workspace\n' "$native_os" "$native_arch" >&2
	exit 2
fi

artifact_parent=artifacts/gates/WP-10/native
mkdir -p "$artifact_parent"
chmod 0700 artifacts/gates/WP-10 "$artifact_parent"
run_root=$(mktemp -d "$artifact_parent/run.XXXXXXXX")
chmod 0700 "$run_root"
log="$run_root/native.log"
manifest="$run_root/manifest.txt"
: >"$log"
chmod 0600 "$log"

binary="$run_root/permitmark-wp10-native-harness"
CGO_ENABLED=0 go build -trimpath -o "$binary" ./test/integration/wp09native >>"$log" 2>&1
chmod 0700 "$binary"
binary_digest=$(shasum -a 256 "$binary" | awk '{print $1}')
"$binary" --native-harness >>"$log" 2>&1
grep -q '^WP-09 native dashboard PASS ' "$log"

snapshot_version=$(jq -er '.version' dist/snapshot.json)
release_binary="dist/permitmark_${snapshot_version}_${native_os}_${native_arch}/permitmark"
test -f "$release_binary"
release_binary_digest=$(shasum -a 256 "$release_binary" | awk '{print $1}')
"$release_binary" --version >"$run_root/archive-version.txt"
chmod 0600 "$run_root/archive-version.txt"
grep -F "permitmark $snapshot_version ($(git rev-parse HEAD)," "$run_root/archive-version.txt" >/dev/null
grep -F "$native_os/$native_arch)" "$run_root/archive-version.txt" >/dev/null

signature="$run_root/codesign.txt"
if codesign -d --verbose=4 "$release_binary" >"$signature" 2>&1; then
	signing_observation=adhoc_no_team_identifier_preview
else
	signing_observation=unsigned_or_unreadable_preview
fi
chmod 0600 "$signature"
if grep -q '^TeamIdentifier=' "$signature" && ! grep -q '^TeamIdentifier=not set$' "$signature"; then
	signing_observation=stable_team_identifier_present_unapproved
fi
rm -f "$binary"

{
	printf 'kind=permitmark-wp10-native-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'platform=%s/%s\n' "$native_os" "$native_arch"
	printf 'harness_sha256=%s\n' "$binary_digest"
	printf 'release_binary_sha256=%s\n' "$release_binary_digest"
	printf 'runtime_observation=keychain_ipc_direct_run_verify_dashboard_cleanup_pass\n'
	printf 'archive_install_observation=extracted_binary_version_only\n'
	printf 'signing_observation=%s\n' "$signing_observation"
	printf 'support_label=preview\n'
	printf 'verdict=WP-10 NATIVE PREVIEW PASS\n'
} >"$manifest"
chmod 0600 "$manifest"
printf 'WP-10 NATIVE PREVIEW PASS\nartifacts: %s\n' "$run_root"
