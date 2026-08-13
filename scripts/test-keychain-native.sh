#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
artifact_root="$repository_root/artifacts/gates/WP-03/native"
mkdir -p "$artifact_root"
chmod 0700 "$artifact_root"
run_root=$(mktemp -d "$artifact_root/run.XXXXXX")
chmod 0700 "$run_root"
log="$run_root/native.log"
identity_log="$run_root/code-identity.txt"
manifest="$run_root/manifest.txt"
binary="$run_root/native-keychain.test"
seed="wp03-native-$(date -u '+%Y%m%dT%H%M%SZ')-$$"

value=$($repository_root/scripts/generate-synthetic-fixture.sh "$seed")
fixture_digest=$(printf '%s' "$value" | shasum -a 256 | awk '{print $1}')
standard_padded=$(printf '%s' "$value" | base64 | tr -d '\n')
standard_raw=$(printf '%s' "$standard_padded" | sed 's/=*$//')
url_padded=$(printf '%s' "$standard_padded" | tr '+/' '-_')
url_raw=$(printf '%s' "$url_padded" | sed 's/=*$//')

cd "$repository_root"
go test -tags=permitmark_native_keychain -c -o "$binary" ./test/platform
chmod 0700 "$binary"
binary_digest=$(shasum -a 256 "$binary" | awk '{print $1}')

{
	printf 'platform=%s\n' "$(uname -s)"
	printf 'platform_version=%s\n' "$(uname -r)"
	printf 'architecture=%s\n' "$(uname -m)"
	if command -v codesign >/dev/null 2>&1; then
		codesign -dv --verbose=4 "$binary" 2>&1 || true
	else
		printf 'code_identity=not_applicable\n'
	fi
} >"$identity_log"
chmod 0600 "$identity_log"

set +e
PERMITMARK_NATIVE_TEST_SEED="$seed" "$binary" \
	-test.v -test.run '^TestNativeKeychainRoundTrip$' -test.count=1 >"$log" 2>&1
native_status=$?
set -e
chmod 0600 "$log"

backend_diagnostic="$run_root/backend-diagnostic.log"
backend_diagnostic_status=not-run
if test "$(go env GOOS)" = darwin && test "$native_status" -ne 0; then
	set +e
	go test -tags=keychain_integration github.com/lexfrei/keychain \
		-run '^TestDarwinContract/round_trip_returns_exact_bytes$' -count=1 -v >"$backend_diagnostic" 2>&1
	backend_diagnostic_status=$?
	set -e
	chmod 0600 "$backend_diagnostic"
fi

scan_status=0
if printf '%s\n%s\n%s\n%s\n%s\n' \
	"$value" "$standard_padded" "$standard_raw" "$url_padded" "$url_raw" |
	rg -l -F -f - "$run_root"; then
	scan_status=1
fi
rm -f "$binary"

{
	printf 'kind=permitmark-wp03-native-v1\n'
	printf 'completed_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'commit=%s\n' "$(git rev-parse HEAD)"
	printf 'go_version=%s\n' "$(go version)"
	printf 'backend=%s-native-default\n' "$(go env GOOS)"
	printf 'fixture_sha256=%s\n' "$fixture_digest"
	printf 'native_test_binary_sha256=%s\n' "$binary_digest"
	printf 'native_test_status=%s\n' "$native_status"
	printf 'artifact_scan_status=%s\n' "$scan_status"
	printf 'backend_diagnostic_status=%s\n' "$backend_diagnostic_status"
	if test -f "$backend_diagnostic"; then
		printf 'backend_diagnostic_sha256=%s\n' "$(shasum -a 256 "$backend_diagnostic" | awk '{print $1}')"
	fi
	if test "$native_status" -eq 0 && test "$scan_status" -eq 0; then
		printf 'cleanup=confirmed-absent\n'
		printf 'verdict=WP-03 NATIVE PASS\n'
	else
		printf 'cleanup=see-native-log\n'
		printf 'verdict=WP-03 NATIVE FAIL\n'
	fi
} >"$manifest"
chmod 0600 "$manifest"

value=
standard_padded=
standard_raw=
url_padded=
url_raw=

if test "$native_status" -ne 0 || test "$scan_status" -ne 0; then
	printf '%s\n' "WP-03 native gate failed" >&2
	printf '%s\n' "artifacts: $run_root" >&2
	exit 1
fi

printf '%s\n' "WP-03 NATIVE PASS"
printf '%s\n' "artifacts: $run_root"
