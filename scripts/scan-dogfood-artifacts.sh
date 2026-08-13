#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
export CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOFLAGS=-mod=readonly GOENV=off GOTELEMETRY=off
unset GOEXPERIMENT
if test "$#" -lt 3; then
	printf '%s\n' 'usage: scan-dogfood-artifacts.sh OUTPUT CATALOG ROOT [ROOT...]' >&2
	exit 2
fi
output=$1
catalog=$2
shift 2
case "$output" in
	/*) ;;
	*) printf '%s\n' 'scan output must be absolute' >&2; exit 2 ;;
esac
if test -e "$output"; then
	printf '%s\n' 'refusing to overwrite existing scan output' >&2
	exit 2
fi
output_directory=$(dirname -- "$output")
test -d "$output_directory"
temporary=$(mktemp "$output_directory/.permitmark-dogfood-scan.XXXXXXXX")
chmod 0600 "$temporary"
trap 'rm -f "$temporary"' EXIT HUP INT TERM

go run ./test/dogfoodscan -catalog "$catalog" "$@" >"$temporary"
mv "$temporary" "$output"
trap - EXIT HUP INT TERM
printf 'dogfood scan log: %s\n' "$output"
