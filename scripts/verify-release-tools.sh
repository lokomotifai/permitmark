#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

missing=0
for tool in goreleaser govulncheck syft; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		printf 'release_tool_%s=missing_checkpoint_N\n' "$tool" >&2
		missing=1
	fi
done
test "$missing" -eq 0

vulnerability_database=${GOVULNDB:?GOVULNDB must name an authorized local file:// vulnerability database}
case "$vulnerability_database" in
	file:///*) ;;
	*) printf '%s\n' 'GOVULNDB must use an absolute file:// URL; network databases are prohibited inside the gate' >&2; exit 2 ;;
esac
database_root=${vulnerability_database#file://}
test -f "$database_root/index/db.json"
database_modified=$(jq -er '.modified' "$database_root/index/db.json")
database_digest=$(shasum -a 256 "$database_root/index/db.json" | awk '{print $1}')

goreleaser --version
govulncheck -version
syft version
goreleaser check --config .goreleaser.yaml
govulncheck -db "$vulnerability_database" ./...
printf 'release_tools=PASS goreleaser_config_checked=true govulncheck=true database_modified=%s database_index_sha256=%s\n' "$database_modified" "$database_digest"
