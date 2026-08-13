#!/bin/sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

ruby -e '
require "yaml"
value = YAML.safe_load(File.read(".goreleaser.yaml"))
abort "wrong config version" unless value.fetch("version") == 2
abort "release publishing enabled" unless value.fetch("release").fetch("disable") == true
build = value.fetch("builds").fetch(0)
abort "cgo enabled" unless build.fetch("env").include?("CGO_ENABLED=0")
abort "trimpath absent" unless build.fetch("flags").include?("-trimpath")
abort "buildvcs absent" unless build.fetch("flags").include?("-buildvcs=true")
abort "explicit source commit linker metadata absent" unless build.fetch("ldflags").any? { |flag| flag.include?("internal/app.Commit={{ index .Env \"PERMITMARK_SOURCE_COMMIT\" }}") }
abort "wrong OS matrix" unless build.fetch("goos") == ["darwin", "linux", "windows"]
abort "wrong architecture matrix" unless build.fetch("goarch") == ["amd64", "arm64"]
abort "windows arm64 not ignored" unless build.fetch("ignore").include?({"goos" => "windows", "goarch" => "arm64"})
archive = value.fetch("archives").fetch(0)
abort "archive name not deterministic" unless archive.fetch("name_template") == "permitmark_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
abort "archive documents wrong" unless archive.fetch("files") == ["LICENSE", "NOTICE", "README.md", "CHECKSUMS.md"]
abort "archive SBOM absent" unless value.fetch("sboms").fetch(0).fetch("artifacts") == "archive"
abort "checksum not sha256" unless value.fetch("checksum").fetch("algorithm") == "sha256"
' 

if rg -n '^\s*(brews|homebrew_casks|winget|publishers|dockers|nfpms|signs|announce):|disable:\s*false' .goreleaser.yaml; then
	printf '%s\n' 'publishing or registry surface found in GoReleaser config' >&2
	exit 1
fi

printf '%s\n' 'goreleaser_config=PASS publish_disabled=true targets=5 sbom=archive'
