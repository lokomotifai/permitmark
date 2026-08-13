#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

required='go build -trimpath -o ./permitmark ./cmd/permitmark
mkdir -p .permitmark
cp .permitmark/policy.example.yaml .permitmark/policy.yaml
./permitmark init
./permitmark set EXAMPLE_API_KEY
./permitmark run -- printf
./permitmark verify
./permitmark verify --json'

printf '%s\n' "$required" | while IFS= read -r fragment; do
	rg -q -F -- "$fragment" README.md || {
		printf 'README quick start is missing: %s\n' "$fragment" >&2
		exit 1
	}
done

for command in init set run verify dashboard; do
	rg -q -F -- "permitmark $command" contracts/cli/v1/help.txt || {
		printf 'CLI help is missing public command: %s\n' "$command" >&2
		exit 1
	}
done

if rg -q -F 'implements only `--help`' README.md; then
	printf '%s\n' 'README contains obsolete CLI milestone text' >&2
	exit 1
fi

go test ./internal/app -run '^TestCLIGoldenHelpErrorAndVerificationJSON$' -count=1
printf '%s\n' 'README QUICK START PASS'
