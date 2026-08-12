#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

case "${CGO_ENABLED:-0}" in
    0) ;;
    *) printf '%s\n' 'CGO_ENABLED must be 0' >&2; exit 1 ;;
esac

output="$root/artifacts/wp04/cross-build"
mkdir -p "$output"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
    goos=${target%/*}
    goarch=${target#*/}
    suffix=
    if test "$goos" = windows; then suffix=.exe; fi
    printf 'cross-building evidence test %s/%s\n' "$goos" "$goarch"
    GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 go test -c ./internal/evidence -o "$output/evidence-$goos-$goarch$suffix"
    GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 go test -c ./test/consumer -o "$output/consumer-$goos-$goarch$suffix"
done

if CGO_ENABLED=0 go list -deps -f '{{if .CgoFiles}}{{.ImportPath}} {{.CgoFiles}}{{end}}' ./internal/evidence | grep -v '^$'; then
    printf '%s\n' 'cgo files found in evidence dependency graph' >&2
    exit 1
fi
