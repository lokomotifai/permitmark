#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

ruby -c packaging/homebrew/permitmark.rb >/dev/null
test "$(find packaging/winget -maxdepth 1 -type f -name '*.yaml' | wc -l | tr -d ' ')" -eq 3
for manifest in packaging/winget/*.yaml; do
	ruby -e 'require "yaml"; value = YAML.safe_load(File.read(ARGV.fetch(0))); abort "invalid manifest" unless value.is_a?(Hash)' "$manifest"
done

test "$(rg -l -F 'https://example.invalid/' packaging/homebrew packaging/winget | wc -l | tr -d ' ')" -eq 3
test "$(rg -l '0000000000000000000000000000000000000000000000000000000000000000' packaging/homebrew packaging/winget | wc -l | tr -d ' ')" -eq 2
if rg -n 'https://(github\.com|githubusercontent\.com|brew\.sh|winget\.run)/' packaging/homebrew packaging/winget; then
	printf '%s\n' 'publishable packaging coordinate present before Checkpoint C' >&2
	exit 1
fi
rg -q -F 'odie "unpublished PermitMark preview metadata cannot install"' packaging/homebrew/permitmark.rb
rg -q '^ManifestType: installer$' packaging/winget/LokomotifAI.PermitMark.installer.yaml
rg -q '^ManifestType: defaultLocale$' packaging/winget/LokomotifAI.PermitMark.locale.en-US.yaml
rg -q '^ManifestType: version$' packaging/winget/LokomotifAI.PermitMark.yaml

printf '%s\n' 'packaging_metadata=PASS non_installable=true published=false'
