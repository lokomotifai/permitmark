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
abort "workflow permissions unsafe" unless value.fetch("permissions") == {"contents" => "read"}
jobs = value.fetch("jobs")
abort "workflow has no jobs" unless jobs.is_a?(Hash) && !jobs.empty?
if File.basename(ARGV.fetch(0)) == "ci.yml"
  abort "ci triggers unsafe" unless value.fetch("on").keys.sort == ["pull_request", "push", "workflow_dispatch"]
  abort "ci main branch missing" unless value.fetch("on").fetch("push") == {"branches" => ["main"]}
  abort "ci job disabled" unless jobs.values.none? { |job| job["if"] == "${{ false }}" }
else
  abort "workflow not manual-only" unless value.fetch("on").keys == ["workflow_dispatch"]
  abort "manual workflow job enabled" unless jobs.values.all? { |job| job.fetch("if") == "${{ false }}" }
end
' "$workflow"
done

if rg -n '^\s*schedule:|contents:\s*write|packages:\s*write|id-token:|gh release|upload-release|goreleaser.*--release' .github/workflows; then
	printf '%s\n' 'scheduled or publishing workflow surface found' >&2
	exit 1
fi
if rg -n '^\s*(push|pull_request):' .github/workflows/hook-drift.yml .github/workflows/nightly.yml .github/workflows/release.yml; then
	printf '%s\n' 'non-CI workflow unexpectedly active' >&2
	exit 1
fi
rg -q -F 'go-version: 1.26.x' .github/workflows/ci.yml
rg -q -F 'GOMODCACHE="${RUNNER_TEMP}/permitmark-golangci-mod" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2' .github/workflows/ci.yml
rg -q -F 'GOMODCACHE: ${{ github.workspace }}/artifacts/cache/go-mod' .github/workflows/ci.yml
rg -q -F 'run: make verify-change' .github/workflows/ci.yml
rg -q -F 'run: make verify-cross-build' .github/workflows/ci.yml
if rg -n -F 'go-version: 1.25' .github/workflows; then
	printf '%s\n' 'superseded Go 1.25 workflow entry found' >&2
	exit 1
fi

printf '%s\n' 'workflow_definitions=PASS ci_active=true scheduled=false publishing=false permissions=contents_read go_floor=1.26.4'
