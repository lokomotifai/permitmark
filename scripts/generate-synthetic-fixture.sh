#!/bin/sh
set -eu

seed=${1:-default}
case "$seed" in
	*[!A-Za-z0-9._-]*|'')
		printf '%s\n' "fixture seed must use only ASCII letters, digits, dot, underscore, or hyphen" >&2
		exit 2
		;;
esac

digest=$(printf 'permitmark-fixture-v1:%s' "$seed" | shasum -a 256 | awk '{print $1}')
printf 'PERMITMARK_SYNTHETIC_ONLY_V1_%s\n' "$digest"
