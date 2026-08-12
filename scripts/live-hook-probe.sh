#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

usage() {
	printf '%s\n' "usage: scripts/live-hook-probe.sh prepare OUTPUT_ROOT pre-allow|pre-ask|pre-deny" >&2
}

if test "$#" -ne 3 || test "$1" != "prepare"; then
	usage
	printf '%s\n' "live execution remains blocked until Checkpoint A is explicitly approved" >&2
	exit 9
fi

output_root=$2
pre_mode=$3
case "$pre_mode" in
	pre-allow|pre-ask|pre-deny) ;;
	*) usage; exit 2 ;;
esac
case "$output_root" in
	/*) ;;
	*) printf '%s\n' "OUTPUT_ROOT must be absolute" >&2; exit 2 ;;
esac

umask 077
mkdir -p "$output_root/bin" "$output_root/captures" "$output_root/project/.claude"
chmod 0700 "$output_root" "$output_root/bin" "$output_root/captures" "$output_root/project" "$output_root/project/.claude"

probe_binary="$output_root/bin/hookprobe"
settings_path="$output_root/project/.claude/settings.probe.json"

(
	cd "$repository_root"
	CGO_ENABLED=0 \
	GOTOOLCHAIN=local \
	GOPROXY=off \
	GOFLAGS=-mod=readonly \
	GOENV=off \
	GOTELEMETRY=off \
	GOCACHE="$repository_root/artifacts/cache/go-build" \
	GOMODCACHE="$repository_root/artifacts/cache/go-mod" \
	go build -trimpath -o "$probe_binary" ./test/integration/hookprobe
)
chmod 0700 "$probe_binary"

"$probe_binary" \
	--mode write-settings \
	--settings-output "$settings_path" \
	--probe-binary "$probe_binary" \
	--capture-dir "$output_root/captures" \
	--pre-mode "$pre_mode"

binary_digest=$(shasum -a 256 "$probe_binary" | awk '{print $1}')
manifest_path="$output_root/manifest.txt"
{
	printf 'kind=proofmark-synthetic-hook-probe-preparation-v1\n'
	printf 'prepared_utc=%s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
	printf 'pre_mode=%s\n' "$pre_mode"
	printf 'probe_binary=%s\n' "$probe_binary"
	printf 'probe_binary_sha256=%s\n' "$binary_digest"
	printf 'settings=%s\n' "$settings_path"
	printf 'capture_dir=%s\n' "$output_root/captures"
	printf 'network_activity=none\n'
	printf 'live_execution=not_performed_checkpoint_A_pending\n'
} >"$manifest_path"
chmod 0600 "$manifest_path"

printf '%s\n' "synthetic probe prepared without launching Claude Code"
printf '%s\n' "manifest: $manifest_path"
printf '%s\n' "settings: $settings_path"
