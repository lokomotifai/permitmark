#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
output=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-wp05-cross.XXXXXXXX")
trap 'rm -rf "$output"' EXIT HUP INT TERM
cd "$root"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	goos=${target%/*}
	goarch=${target#*/}
	suffix=
	if test "$goos" = windows; then suffix=.exe; fi
	printf 'cross-building broker %s\n' "$target"
	CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -o "$output/permitmark-$goos-$goarch$suffix" ./cmd/permitmark
	CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go test -c -trimpath -o "$output/ipc-$goos-$goarch.test$suffix" ./internal/ipc
	CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go test -c -trimpath -o "$output/execbroker-$goos-$goarch.test$suffix" ./internal/execbroker
done
