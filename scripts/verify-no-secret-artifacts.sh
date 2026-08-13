#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test "$#" -lt 1; then
	printf '%s\n' 'usage: scripts/verify-no-secret-artifacts.sh ROOT...' >&2
	exit 2
fi
seed_file=$(mktemp "${TMPDIR:-/tmp}/permitmark-wp11-seeds.XXXXXXXX")
trap 'rm -f "$seed_file"' EXIT HUP INT TERM
{
	rg -o 'SyntheticValue\("[A-Za-z0-9._-]+"' --glob '*.go' internal test | sed 's/.*SyntheticValue("//; s/"$//'
	printf '%s\n' "${PERMITMARK_WP11_RANDOM_SEED:-wp11-default-scan}"
} | sort -u >"$seed_file"
chmod 0600 "$seed_file"

arguments=
for scan_root in "$@"; do
	case "$scan_root" in
		artifacts/*|dist) ;;
		*) printf 'refusing secret scan root outside generated trees: %s\n' "$scan_root" >&2; exit 2 ;;
	esac
	arguments="$arguments -root $scan_root"
done
# Roots are constrained above and repository paths may not contain whitespace.
# shellcheck disable=SC2086
go run ./test/artifactscan -seed-file "$seed_file" $arguments
