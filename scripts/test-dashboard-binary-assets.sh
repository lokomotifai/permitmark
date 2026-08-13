#!/bin/sh
set -eu
umask 077

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
audit_root=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-wp09-assets.XXXXXXXX")
trap 'rm -rf "$audit_root"' EXIT HUP INT TERM
binary="$audit_root/permitmark"

go test ./internal/dashboard -run '^TestEmbeddedAssetsHaveNoRemoteOrMutatingSurface$' -count=1
go build -trimpath -o "$binary" ./cmd/permitmark
chmod 0600 "$binary"

forbidden='googletagmanager|google-analytics|fonts\.googleapis|cdn\.jsdelivr|unpkg\.com|cdnjs\.cloudflare|segment\.com|mixpanel|EventSource|WebSocket|<form|method="(post|put|patch|delete)"'
if strings "$binary" | grep -E -i "$forbidden"; then
	printf '%s\n' 'forbidden dashboard asset marker found in binary' >&2
	exit 1
fi

printf 'dashboard_binary_sha256=%s\n' "$(shasum -a 256 "$binary" | awk '{print $1}')"
printf '%s\n' 'dashboard_embedded_asset_scan=PASS'
