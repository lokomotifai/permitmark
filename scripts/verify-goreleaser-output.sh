#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
output_relative=$1
case "$output_relative" in artifacts/gates/WP-10/*) ;; *) exit 2 ;; esac
case "/$output_relative/" in *'/../'*|*'/./'*|*'//'*) exit 2 ;; esac
output_root="$repository_root/$output_relative"
version=0.1.0-preview.0
test -f "$output_root/checksums.txt"
(
	cd "$output_root"
	shasum -a 256 -c checksums.txt
)
test "$(find "$output_root" -maxdepth 1 -type f -name '*.tar.gz' | wc -l | tr -d ' ')" -eq 4
test "$(find "$output_root" -maxdepth 1 -type f -name '*.zip' | wc -l | tr -d ' ')" -eq 1
test "$(find "$output_root" -maxdepth 1 -type f -name '*.spdx.json' | wc -l | tr -d ' ')" -eq 5

inspection_root=$(mktemp -d "${TMPDIR:-/tmp}/proofmark-goreleaser-output.XXXXXXXX")
trap 'rm -rf "$inspection_root"' EXIT HUP INT TERM
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	target_os=${target%/*}
	target_arch=${target#*/}
	name="proofmark_${version}_${target_os}_${target_arch}"
	archive="$output_root/$name.tar.gz"
	binary=proofmark
	if test "$target_os" = windows; then archive="$output_root/$name.zip"; binary=proofmark.exe; fi
	test -f "$archive"
	destination="$inspection_root/$name"
	mkdir -p "$destination"
	if test "$target_os" = windows; then unzip -qq "$archive" -d "$destination"; else tar -xzf "$archive" -C "$destination"; fi
	test "$(find "$destination" -mindepth 1 -maxdepth 1 -type f | wc -l | tr -d ' ')" -eq 5
	for required in "$binary" LICENSE NOTICE README.md CHECKSUMS.md; do test -f "$destination/$required"; done
	go version -m "$destination/$binary" | awk -v target_os="$target_os" -v target_arch="$target_arch" '
		$1=="build" && $2=="CGO_ENABLED=0" {cgo=1}
		$1=="build" && $2==("GOOS=" target_os) {os=1}
		$1=="build" && $2==("GOARCH=" target_arch) {arch=1}
		END {exit !(cgo && os && arch)}'
done
printf '%s\n' 'goreleaser_snapshot_output=PASS archives=5 sboms=5 published=false'
