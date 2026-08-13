#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
build_root=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-cross-build.XXXXXXXX")
trap 'rm -rf "$build_root"' EXIT HUP INT TERM

targets=${TARGET:-"darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64"}
for target in $targets; do
	case "$target" in
		darwin/amd64|darwin/arm64|linux/amd64|linux/arm64|windows/amd64) ;;
		*) printf 'unsupported cross-build target: %s\n' "$target" >&2; exit 2 ;;
	esac
	target_os=${target%/*}
	target_arch=${target#*/}
	output="$build_root/permitmark-$target_os-$target_arch"
	if test "$target_os" = windows; then output="$output.exe"; fi
	CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arch" GOAMD64=v1 GOARM64=v8.0 go build -trimpath -buildvcs=true -o "$output" ./cmd/permitmark
	build_info="$output.buildinfo"
	go version -m "$output" >"$build_info"
	for setting in "CGO_ENABLED=0" "GOOS=$target_os" "GOARCH=$target_arch" "-trimpath=true"; do
		awk -v wanted="$setting" '$1=="build" && $2==wanted {found=1} END {exit !found}' "$build_info"
	done
	printf 'cross_build=%s sha256=%s\n' "$target" "$(shasum -a 256 "$output" | awk '{print $1}')"
done
