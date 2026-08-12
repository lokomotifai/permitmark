#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

missing=0
for tool in goreleaser govulncheck; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		printf 'release_tool_%s=missing_checkpoint_N\n' "$tool" >&2
		missing=1
	fi
done
test "$missing" -eq 0

goreleaser --version
govulncheck -version
goreleaser check --config .goreleaser.yaml
GOVULNDB=${GOVULNDB:?GOVULNDB must name an authorized local vulnerability database} govulncheck ./...
printf '%s\n' 'release_tools=PASS goreleaser_config_checked=true govulncheck=true'
