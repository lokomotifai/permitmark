#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

output_relative=${1:-dist}
case "$output_relative" in
	dist|artifacts/gates/WP-10/*) ;;
	*) printf '%s\n' 'snapshot output must be dist or artifacts/gates/WP-10/*' >&2; exit 2 ;;
esac
case "/$output_relative/" in
	*'/../'*|*'/./'*|*'//'*) printf '%s\n' 'snapshot output contains an unsafe path segment' >&2; exit 2 ;;
esac
output_root="$repository_root/$output_relative"
snapshot_version=${PERMITMARK_SNAPSHOT_VERSION:-0.1.0-preview.0}
if ! printf '%s\n' "$snapshot_version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+-[0-9A-Za-z.-]+$'; then
	printf '%s\n' 'invalid snapshot version' >&2
	exit 2
fi
if test -n "$(git status --porcelain --untracked-files=all)"; then
	printf '%s\n' 'snapshot build requires a clean tracked and untracked tree' >&2
	exit 2
fi

source_commit=$(git rev-parse HEAD)
source_epoch=$(git show -s --format=%ct HEAD)
if source_time=$(date -u -r "$source_epoch" '+%Y-%m-%dT%H:%M:%SZ' 2>/dev/null); then
	:
else
	source_time=$(date -u -d "@$source_epoch" '+%Y-%m-%dT%H:%M:%SZ')
fi
go_version=$(go env GOVERSION)
module_graph_file=$(mktemp "${TMPDIR:-/tmp}/permitmark-module-graph.XXXXXXXX")
stage_root=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-snapshot-stage.XXXXXXXX")
trap 'rm -f "$module_graph_file"; rm -rf "$stage_root"' EXIT HUP INT TERM

go mod graph >"$module_graph_file"
module_graph_digest=$(shasum -a 256 "$module_graph_file" | awk '{print $1}')
go_mod_digest=$(shasum -a 256 go.mod | awk '{print $1}')
go_sum_digest=$(shasum -a 256 go.sum | awk '{print $1}')

rm -rf "$output_root"
mkdir -p "$output_root"
chmod 0700 "$output_root"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	target_os=${target%/*}
	target_arch=${target#*/}
	target_name="permitmark_${snapshot_version}_${target_os}_${target_arch}"
	binary_name=permitmark
	archive_format=tar.gz
	archive_name="$target_name.tar.gz"
	if test "$target_os" = windows; then
		binary_name=permitmark.exe
		archive_format=zip
		archive_name="$target_name.zip"
	fi
	binary_root="$output_root/$target_name"
	stage="$stage_root/$target_name"
	mkdir -p "$binary_root" "$stage"
	chmod 0700 "$binary_root" "$stage"
	CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arch" GOAMD64=v1 GOARM64=v8.0 \
		go build -trimpath -buildvcs=true \
		-ldflags "-s -w -X github.com/lokomotifai/permitmark/internal/app.Version=$snapshot_version -X github.com/lokomotifai/permitmark/internal/app.Commit=$source_commit" \
		-o "$binary_root/$binary_name" ./cmd/permitmark
	chmod 0700 "$binary_root/$binary_name"
	cp "$binary_root/$binary_name" "$stage/$binary_name"
	cp LICENSE NOTICE README.md CHECKSUMS.md "$stage/"
	chmod 0700 "$stage/$binary_name"
	chmod 0600 "$stage/LICENSE" "$stage/NOTICE" "$stage/README.md" "$stage/CHECKSUMS.md"
	go run ./test/releasearchive -format "$archive_format" -output "$output_root/$archive_name" -root "$stage" -epoch "$source_epoch"
	go run ./test/releasesbom -binary "$binary_root/$binary_name" -output "$output_root/$archive_name.spdx.json" -artifact "$archive_name" -version "$snapshot_version" -commit "$source_commit" -created "$source_time"
done

support_digest=$(shasum -a 256 packaging/platform-support.json | awk '{print $1}')
{
	printf '{\n'
	printf '  "schema_version": 1,\n'
	printf '  "kind": "permitmark-local-unpublished-snapshot",\n'
	printf '  "version": "%s",\n' "$snapshot_version"
	printf '  "commit": "%s",\n' "$source_commit"
	printf '  "source_time": "%s",\n' "$source_time"
	printf '  "go_version": "%s",\n' "$go_version"
	printf '  "cgo_enabled": false,\n'
	printf '  "trimpath": true,\n'
	printf '  "published": false,\n'
	printf '  "signed": false,\n'
	printf '  "platform_support_sha256": "%s"\n' "$support_digest"
	printf '}\n'
} >"$output_root/snapshot.json"
chmod 0600 "$output_root/snapshot.json"

subject_files=$(find "$output_root" -maxdepth 1 -type f \( -name '*.tar.gz' -o -name '*.zip' -o -name '*.spdx.json' -o -name 'snapshot.json' \) -print | sort)
{
	printf '{"_type":"https://in-toto.io/Statement/v1","subject":['
	first=1
	for subject_file in $subject_files; do
		subject_name=${subject_file##*/}
		subject_digest=$(shasum -a 256 "$subject_file" | awk '{print $1}')
		if test "$first" -eq 0; then printf ','; fi
		first=0
		printf '{"name":"%s","digest":{"sha256":"%s"}}' "$subject_name" "$subject_digest"
	done
	printf '],"predicateType":"https://slsa.dev/provenance/v1","predicate":{'
	printf '"buildDefinition":{"buildType":"urn:permitmark:local-snapshot:v1","externalParameters":{"version":"%s","cgoEnabled":false,"trimpath":true},' "$snapshot_version"
	printf '"internalParameters":{"goVersion":"%s"},"resolvedDependencies":[' "$go_version"
	printf '{"uri":"git+local:permitmark","digest":{"gitCommit":"%s"}},' "$source_commit"
	printf '{"uri":"file:go.mod","digest":{"sha256":"%s"}},' "$go_mod_digest"
	printf '{"uri":"file:go.sum","digest":{"sha256":"%s"}},' "$go_sum_digest"
	printf '{"uri":"urn:permitmark:go-module-graph","digest":{"sha256":"%s"}}' "$module_graph_digest"
	printf ']},"runDetails":{"builder":{"id":"urn:permitmark:builder:local-snapshot-v1"},'
	printf '"metadata":{"invocationId":"%s","startedOn":"%s","finishedOn":"%s"}}}}\n' "$source_commit" "$source_time" "$source_time"
} >"$output_root/provenance.intoto.jsonl"
chmod 0600 "$output_root/provenance.intoto.jsonl"

(
	cd "$output_root"
	find . -maxdepth 1 -type f ! -name checksums.txt -print | sed 's#^./##' | sort | while IFS= read -r artifact; do
		shasum -a 256 "$artifact"
	done >checksums.txt
	chmod 0600 checksums.txt
)

printf 'snapshot_version=%s\n' "$snapshot_version"
printf 'snapshot_commit=%s\n' "$source_commit"
printf 'snapshot_output=%s\n' "$output_relative"
