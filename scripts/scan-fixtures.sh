#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

failure=0

if rg -n -i \
	--glob '!PLAN.md' \
	--glob '!PROOFMARK-PLAN-PROMPT.md' \
	--glob '!proofmark-acik-kaynak-dokumani.md' \
	--glob '!proofmark-ticari-katman-dokumani.md' \
	--glob '!scripts/scan-fixtures.sh' \
	--glob '!artifacts/**' \
	--glob '!dist/**' \
	--glob '!.git/**' \
	'\b(TODO|TBD|FIXME|XXX|HACK)\b|t\.Skip\(' .; then
	printf '%s\n' "unfinished implementation marker found" >&2
	failure=1
fi

if rg -n -F \
	--glob '*.go' \
	--glob '!scripts/scan-fixtures.sh' \
	'panic("not implemented' . ; then
	printf '%s\n' "unimplemented panic found" >&2
	failure=1
fi

if rg -n \
	--glob '!scripts/scan-fixtures.sh' \
	--glob '!artifacts/**' \
	--glob '!dist/**' \
	--glob '!.git/**' \
	'AKIA[A-Z0-9]{16}|ASIA[A-Z0-9]{16}|sk-[A-Za-z0-9_-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.' . ; then
	printf '%s\n' "credential-like static content found" >&2
	failure=1
fi

if find internal -type d \( -iname '*commercial*' -o -iname '*enterprise*' \) -print | grep -q .; then
	printf '%s\n' "commercial implementation directory found in the open-source core" >&2
	failure=1
fi

if find internal -path '*/adapter/*' -type d ! -name claudecode -print | grep -q .; then
	printf '%s\n' "non-Claude adapter implementation found" >&2
	failure=1
fi

if rg -n -i \
	--glob '*.go' \
	--glob 'go.mod' \
	'go\.opentelemetry|sentry|datadog|segmentio/analytics|amplitude|mixpanel' . ; then
	printf '%s\n' "telemetry dependency or import found" >&2
	failure=1
fi

if rg -n \
	--glob '*.go' \
	--glob '!internal/archtest/**' \
	--glob '!internal/ipc/**' \
	--glob '!internal/dashboard/**' \
	--glob '!test/integration/wp09native/**' \
	'"net"|"net/http"|"net/rpc"|"net/smtp"' . ; then
	printf '%s\n' "network surface found outside approved IPC or loopback-dashboard packages" >&2
	failure=1
fi

test "$failure" -eq 0
printf '%s\n' "fixture and implementation scan passed"
