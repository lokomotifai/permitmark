#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
artifact_root="$repository_root/artifacts/gates/WP-03"
mkdir -p "$artifact_root"
chmod 0700 "$artifact_root"
run_root=$(mktemp -d "$artifact_root/run.XXXXXX")
chmod 0700 "$run_root"
log="$run_root/gate.log"
manifest="$run_root/manifest.txt"
modules="$run_root/production-modules.txt"
cross_builds="$run_root/cross-builds.txt"

run() {
	printf 'command=%s\n' "$*" >>"$log"
	"$@" >>"$log" 2>&1
	status=$?
	printf 'status=%s\n' "$status" >>"$log"
	return "$status"
}

cd "$repository_root"
: >"$log"
chmod 0600 "$log"

run make fmt-check vet lint test-arch scan-fixtures
run go test ./internal/secret ./internal/platform -count=1
run go test ./internal/secret -run 'Test(ValueValidation|NormalizeOneLineEnding|CatalogContainsNamesOnly|LockedFailsClosed|NoFallback)' -count=1
run go test ./internal/archtest -count=1

if rg -n 'WithSecurityCLI|/usr/bin/security' --glob '*.go' . >>"$log" 2>&1; then
	printf '%s\n' "prohibited keychain CLI fallback in repository Go source" >>"$log"
	exit 1
fi

: >"$modules.tmp"
for target in darwin/arm64 linux/amd64 windows/amd64; do
	goos=${target%/*}
	goarch=${target#*/}
	CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go list -deps \
		-f '{{if and .Module (ne .Module.Path "github.com/lokomotifai/permitmark")}}{{.Module.Path}} {{.Module.Version}}{{end}}' \
		./internal/secret | sed '/^$/d' >>"$modules.tmp"
done
sort -u "$modules.tmp" >"$modules"
rm -f "$modules.tmp"
chmod 0600 "$modules"
for license in keychain purego godbus-dbus golang-x-sys; do
	test -s "$repository_root/LICENSES/$license.txt"
done

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	goos=${target%/*}
	goarch=${target#*/}
	for package in secret platform; do
		output="$run_root/$package-$goos-$goarch.test"
		if test "$goos" = windows; then
			output="$output.exe"
		fi
		printf 'command=CGO_ENABLED=0 GOOS=%s GOARCH=%s go test -c ./internal/%s\n' "$goos" "$goarch" "$package" >>"$log"
		CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go test -c -o "$output" "./internal/$package" >>"$log" 2>&1
		printf '%s/%s sha256=%s\n' "$target" "$package" "$(shasum -a 256 "$output" | awk '{print $1}')" >>"$cross_builds"
		rm -f "$output"
	done
done
chmod 0600 "$cross_builds"

set +e
run "$repository_root/scripts/test-keychain-native.sh"
native_status=$?
set -e
native_root=$(ls -td "$artifact_root/native"/run.* | head -1)
native_manifest_sha256=$(shasum -a 256 "$native_root/manifest.txt" | awk '{print $1}')
native_log_sha256=$(shasum -a 256 "$native_root/native.log" | awk '{print $1}')
native_identity_sha256=$(shasum -a 256 "$native_root/code-identity.txt" | awk '{print $1}')
gate_log_sha256=$(shasum -a 256 "$log" | awk '{print $1}')

{
	printf 'kind=permitmark-wp03-gate-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'network=disabled\n'
	printf 'go_version=%s\n' "$(go version)"
	printf 'keychain_module=github.com/lexfrei/keychain@v1.1.1\n'
	printf 'keychain_zip_sha256=f08bd0d4712ab6a5c5fb886197237a24df8c862f3744c3911ae3b9464b754c63\n'
	printf 'purego_zip_sha256=3622fb940cb6c999b1e9d13145fcac79401d3a8bf2ca9af71de486533119a120\n'
	printf 'dbus_zip_sha256=5c6f37c725a481fb0f1e7866ae273429525d8cc6a6cace87da28e53370f5596a\n'
	printf 'x_sys_v0_42_0_zip_sha256=99df0ad90183debc80aee0b7489648574c6baa0c1cf5da37aaf591cf2e2d426a\n'
	printf 'module_graph_sha256=%s\n' "$(shasum -a 256 "$modules" | awk '{print $1}')"
	printf 'cross_builds_sha256=%s\n' "$(shasum -a 256 "$cross_builds" | awk '{print $1}')"
	printf 'gate_log_sha256=%s\n' "$gate_log_sha256"
	printf 'native_manifest_sha256=%s\n' "$native_manifest_sha256"
	printf 'native_log_sha256=%s\n' "$native_log_sha256"
	printf 'native_code_identity_sha256=%s\n' "$native_identity_sha256"
	printf 'native_status=%s\n' "$native_status"
	if test "$native_status" -eq 0; then
		printf 'verdict=WP-03 PASS\n'
	else
		printf 'verdict=WP-03 FAIL\n'
	fi
} >"$manifest"
chmod 0600 "$manifest"

if test "$native_status" -ne 0; then
	printf '%s\n' "WP-03 FAIL: native round trip did not pass" >&2
	printf '%s\n' "artifacts: $run_root" >&2
	exit 1
fi

printf '%s\n' "WP-03 PASS"
printf '%s\n' "artifacts: $run_root"
