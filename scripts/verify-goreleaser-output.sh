#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
output_relative=$1
case "$output_relative" in artifacts/gates/WP-10/*) ;; *) exit 2 ;; esac
case "/$output_relative/" in *'/../'*|*'/./'*|*'//'*) exit 2 ;; esac
output_root="$repository_root/$output_relative"
version=$(jq -er '.version' "$output_root/metadata.json")
source_commit=$(git rev-parse HEAD)
test -f "$output_root/checksums.txt"
(
	cd "$output_root"
	shasum -a 256 -c checksums.txt
)
test "$(find "$output_root" -maxdepth 1 -type f -name '*.tar.gz' | wc -l | tr -d ' ')" -eq 4
test "$(find "$output_root" -maxdepth 1 -type f -name '*.zip' | wc -l | tr -d ' ')" -eq 1
test "$(wc -l <"$output_root/checksums.txt" | tr -d ' ')" -eq 10
test "$(find "$output_root" -maxdepth 1 -type f -name '*.sbom.json' | wc -l | tr -d ' ')" -eq 5

inspection_root=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-goreleaser-output.XXXXXXXX")
trap 'rm -rf "$inspection_root"' EXIT HUP INT TERM
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	target_os=${target%/*}
	target_arch=${target#*/}
	name="permitmark_${version}_${target_os}_${target_arch}"
	archive="$output_root/$name.tar.gz"
	binary=permitmark
	if test "$target_os" = windows; then archive="$output_root/$name.zip"; binary=permitmark.exe; fi
	test -f "$archive"
	sbom="$archive.sbom.json"
	test -f "$sbom"
	destination="$inspection_root/$name"
	mkdir -p "$destination"
	if test "$target_os" = windows; then unzip -qq "$archive" -d "$destination"; else tar -xzf "$archive" -C "$destination"; fi
	test "$(find "$destination" -mindepth 1 -maxdepth 1 -type f | wc -l | tr -d ' ')" -eq 5
	for required in "$binary" LICENSE NOTICE README.md CHECKSUMS.md; do test -f "$destination/$required"; done
	build_info="$destination/build-info.txt"
	go version -m "$destination/$binary" >"$build_info"
	awk -v target_os="$target_os" -v target_arch="$target_arch" -v source_commit="$source_commit" '
		$1=="build" && $2=="CGO_ENABLED=0" {cgo=1}
		$1=="build" && $2==("GOOS=" target_os) {os=1}
		$1=="build" && $2==("GOARCH=" target_arch) {arch=1}
		$1=="build" && $2=="-trimpath=true" {trimpath=1}
		$1=="build" && $2==("vcs.revision=" source_commit) {revision=1}
		$1=="build" && $2=="vcs.modified=false" {clean=1}
		END {exit !(cgo && os && arch && trimpath && revision && clean)}' "$build_info"

	jq -e --arg archive "${archive##*/}" '
		.spdxVersion == "SPDX-2.3" and .dataLicense == "CC0-1.0" and
		.name == $archive and (.packages | length > 1)
	' "$sbom" >/dev/null
	awk '$1=="dep" {print $2" "$3}' "$build_info" | sort >"$destination/build-dependencies.txt"
	jq -r --arg archive "${archive##*/}" '
		.packages[] |
		select(any(.externalRefs[]?; .referenceCategory == "PACKAGE-MANAGER" and (.referenceLocator | startswith("pkg:golang/")))) |
		select(.name != "stdlib" and .name != "github.com/lokomotifai/permitmark" and .name != $archive) |
		.name + " " + .versionInfo
	' "$sbom" | sort >"$destination/sbom-dependencies.txt"
	cmp "$destination/build-dependencies.txt" "$destination/sbom-dependencies.txt"
	while IFS=' ' read -r module_name module_version; do
		test -n "$module_name"
		test -n "$module_version"
		rg -F -q "$module_name" NOTICE LICENSES
	done <"$destination/sbom-dependencies.txt"
	strings "$destination/$binary" >"$destination/strings.txt"
	if rg -n -F "$repository_root" "$destination/strings.txt" || rg -n '/private/tmp/permitmark|artifacts/cache|AKIA[A-Z0-9]{16}|ASIA[A-Z0-9]{16}|sk-[A-Za-z0-9_-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----' "$destination/strings.txt"; then
		printf 'debug path or credential-like literal found in %s\n' "$archive" >&2
		exit 1
	fi
	if test "$target_os" = "$(go env GOOS)" && test "$target_arch" = "$(go env GOARCH)"; then
		"$destination/$binary" --version | grep -F "permitmark $version ($source_commit," >/dev/null
	fi
done
printf '%s\n' 'goreleaser_snapshot_output=PASS archives=5 sboms=5 published=false'
