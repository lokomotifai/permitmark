#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

test "$(find .github/workflows -maxdepth 1 -type f -name '*.yml' | wc -l | tr -d ' ')" -eq 4
for workflow in .github/workflows/*.yml; do
	ruby -e '
require "yaml"
value = YAML.safe_load(File.read(ARGV.fetch(0)))
abort "invalid workflow" unless value.is_a?(Hash)
abort "workflow not manual-only" unless value.fetch("on").keys == ["workflow_dispatch"]
abort "workflow permissions unsafe" unless value.fetch("permissions") == {"contents" => "read"}
jobs = value.fetch("jobs")
abort "workflow has no jobs" unless jobs.is_a?(Hash) && !jobs.empty?
abort "workflow job enabled" unless jobs.values.all? { |job| job.fetch("if") == "${{ false }}" }
' "$workflow"
done

if rg -n '^\s*(push|pull_request|schedule):|contents:\s*write|packages:\s*write|id-token:|gh release|upload-release|goreleaser.*--release' .github/workflows; then
	printf '%s\n' 'externally active or publishing workflow surface found' >&2
	exit 1
fi
rg -q -F 'go-version: 1.26.x' .github/workflows/ci.yml
if rg -n -F 'go-version: 1.25' .github/workflows; then
	printf '%s\n' 'superseded Go 1.25 workflow entry found' >&2
	exit 1
fi

printf '%s\n' 'workflow_definitions=PASS manual_only=true jobs_disabled=true publish_permissions=false go_floor=1.26.4'
