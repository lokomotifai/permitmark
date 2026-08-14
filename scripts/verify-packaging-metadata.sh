#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

ruby -c packaging/homebrew/permitmark.rb >/dev/null
test "$(find packaging/winget -maxdepth 1 -type f -name '*.yaml' | wc -l | tr -d ' ')" -eq 3
for manifest in packaging/winget/*.yaml; do
	ruby -e 'require "yaml"; value = YAML.safe_load(File.read(ARGV.fetch(0))); abort "invalid manifest" unless value.is_a?(Hash)' "$manifest"
done

test "$(rg -l -F 'https://example.invalid/' packaging/winget | wc -l | tr -d ' ')" -eq 2
test "$(rg -l '0000000000000000000000000000000000000000000000000000000000000000' packaging/winget | wc -l | tr -d ' ')" -eq 1
if rg -n 'https://(github\.com|githubusercontent\.com|brew\.sh|winget\.run)/' packaging/winget; then
	printf '%s\n' 'publishable winget coordinate present while Windows is withheld' >&2
	exit 1
fi
rg -q '^cask "permitmark" do$' packaging/homebrew/permitmark.rb
rg -q -F 'version "0.1.0-preview.0"' packaging/homebrew/permitmark.rb
rg -q -F 'sha256 "2a011b2dae773cc38e86f48e177556eac575b5aca1ada4baa1b30b3a5a34bdf6"' packaging/homebrew/permitmark.rb
rg -q -F 'url "https://github.com/lokomotifai/permitmark/releases/download/v#{version}/permitmark_#{version}_darwin_arm64.tar.gz"' packaging/homebrew/permitmark.rb
rg -q -F 'homepage "https://github.com/lokomotifai/permitmark"' packaging/homebrew/permitmark.rb
rg -q -F 'depends_on arch: :arm64' packaging/homebrew/permitmark.rb
rg -q -F 'binary "permitmark"' packaging/homebrew/permitmark.rb
rg -q -F 'independent penetration test is temporarily deferred' packaging/homebrew/permitmark.rb
rg -q '^ManifestType: installer$' packaging/winget/LokomotifAI.PermitMark.installer.yaml
rg -q '^ManifestType: defaultLocale$' packaging/winget/LokomotifAI.PermitMark.locale.en-US.yaml
rg -q '^ManifestType: version$' packaging/winget/LokomotifAI.PermitMark.yaml

printf '%s\n' 'packaging_metadata=PASS homebrew_cask=published-and-pinned winget=withheld-non-installable'
