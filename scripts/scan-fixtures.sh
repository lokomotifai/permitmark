#!/bin/sh
set -eu
export LC_ALL=C

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

command -v git >/dev/null 2>&1 || {
	printf '%s\n' 'git is required for the source and fixture scan' >&2
	exit 2
}

failure=0

reject_matches() {
	message=$1
	shift
	set +e
	git grep "$@"
	status=$?
	set -e
	case "$status" in
		0)
			printf '%s\n' "$message" >&2
			failure=1
			;;
		1) ;;
		*)
			printf 'source scan command failed with status %s\n' "$status" >&2
			exit "$status"
			;;
	esac
}

reject_matches 'unfinished implementation marker found' \
	-n -I -E -i \
	'(^|[^[:alnum:]_])(TODO|TBD|FIXME|XXX|HACK)([^[:alnum:]_]|$)|t\.Skip\(' \
	-- ':!scripts/scan-fixtures.sh'

reject_matches 'unimplemented panic found' \
	-n -I -F 'panic("not implemented' \
	-- '*.go' ':!scripts/scan-fixtures.sh'

reject_matches 'credential-like static content found' \
	-n -I -E \
	'AKIA[A-Z0-9]{16}|ASIA[A-Z0-9]{16}|sk-[A-Za-z0-9_-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.' \
	-- ':!scripts/scan-fixtures.sh'

if test -n "$(find internal -type d \( -iname '*commercial*' -o -iname '*enterprise*' \) -print -quit)"; then
	printf '%s\n' "commercial implementation directory found in the open-source core" >&2
	failure=1
fi

if test -n "$(find internal -path '*/adapter/*' -type d ! -name claudecode -print -quit)"; then
	printf '%s\n' "non-Claude adapter implementation found" >&2
	failure=1
fi

reject_matches 'telemetry dependency or import found' \
	-n -I -E -i \
	'go\.opentelemetry|sentry|datadog|segmentio/analytics|amplitude|mixpanel' \
	-- '*.go' go.mod

reject_matches 'network surface found outside approved IPC or loopback-dashboard packages' \
	-n -I -E \
	'"net"|"net/http"|"net/rpc"|"net/smtp"' \
	-- '*.go' \
	':!internal/archtest/**' \
	':!internal/ipc/**' \
	':!internal/dashboard/**' \
	':!test/integration/wp09native/**'

test "$failure" -eq 0
printf '%s\n' "fixture and implementation scan passed"
