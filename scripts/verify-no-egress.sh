#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
test "$(go env GOOS)" = darwin
test -x /usr/bin/sandbox-exec
test -x /usr/sbin/lsof

go test ./internal/archtest -run '^TestINV008ZeroOutboundNetwork$' -count=1 -v
version=$(jq -er '.version' dist/snapshot.json)
binary="dist/permitmark_${version}_darwin_$(go env GOARCH)/permitmark"
test -x "$binary"
profile='(version 1) (allow default) (deny network*)'
/usr/bin/sandbox-exec -p "$profile" "$binary" --version
/usr/bin/sandbox-exec -p "$profile" "$binary" --help >/dev/null

go test ./internal/dashboard -run '^TestRealListenerIsIPv4LoopbackAndShutsDown$' -count=1 -v
native_root=$(ls -td artifacts/gates/WP-10/native/run.* | head -1)
test -n "$native_root"
grep -F 'runtime_observation=keychain_ipc_direct_run_verify_dashboard_cleanup_pass' "$native_root/manifest.txt" >/dev/null
grep -F 'support_label=preview' "$native_root/manifest.txt" >/dev/null
grep -E 'loopback=tcp4 .*artifact_scan=0' "$native_root/native.log" >/dev/null

if /usr/sbin/dtrace -l -n 'syscall::connect*:entry' >/dev/null 2>&1; then
	dtrace_observation=available_not_required
else
	dtrace_observation=unavailable_sip_operation_not_permitted
fi
printf 'zero_egress=PASS static_client_surface=absent sandbox_network_deny=PASS native_listener=ipv4_loopback_only dtrace=%s\n' "$dtrace_observation"
