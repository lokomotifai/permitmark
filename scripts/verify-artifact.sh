#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"

snapshot_relative=${1:-dist}
case "$snapshot_relative" in
	dist|artifacts/gates/WP-10/*|artifacts/gates/WP-13/signed-release/*/release) ;;
	*) printf '%s\n' 'artifact root must be dist or an approved WP-10/WP-13 gate path' >&2; exit 2 ;;
esac
case "/$snapshot_relative/" in
	*'/../'*|*'/./'*|*'//'*) printf '%s\n' 'artifact root contains an unsafe path segment' >&2; exit 2 ;;
esac
snapshot_root="$repository_root/$snapshot_relative"
for tool in go jq shasum strings file tar unzip objdump otool rg; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		printf 'required artifact verifier tool missing: %s\n' "$tool" >&2
		exit 2
	fi
done
for required in checksums.txt snapshot.json provenance.intoto.jsonl; do
	test -f "$snapshot_root/$required"
done

snapshot_version=$(jq -er '.version' "$snapshot_root/snapshot.json")
source_commit=$(jq -er '.commit' "$snapshot_root/snapshot.json")
source_time=$(jq -er '.source_time' "$snapshot_root/snapshot.json")
test "${#source_commit}" -eq 40
test "$(jq -r '.published' "$snapshot_root/snapshot.json")" = false
expect_signed_arm64=${PERMITMARK_EXPECT_SIGNED_ARM64:-0}
expect_notarized_arm64=${PERMITMARK_EXPECT_NOTARIZED_ARM64:-0}
case "$expect_signed_arm64" in
	0) test "$(jq -r '.signed' "$snapshot_root/snapshot.json")" = false ;;
	1) test "$(jq -r '.signed' "$snapshot_root/snapshot.json")" = true ;;
	*) printf '%s\n' 'PERMITMARK_EXPECT_SIGNED_ARM64 must be 0 or 1' >&2; exit 2 ;;
esac
case "$expect_notarized_arm64" in
	0) ;;
	1)
		test "$expect_signed_arm64" -eq 1
		test "$(jq -r '.notarized' "$snapshot_root/snapshot.json")" = true
		;;
	*) printf '%s\n' 'PERMITMARK_EXPECT_NOTARIZED_ARM64 must be 0 or 1' >&2; exit 2 ;;
esac

(
	cd "$snapshot_root"
	shasum -a 256 -c checksums.txt
)
test "$(wc -l <"$snapshot_root/checksums.txt" | tr -d ' ')" -eq 12
test "$(find "$snapshot_root" -maxdepth 1 -type f -name '*.tar.gz' | wc -l | tr -d ' ')" -eq 4
test "$(find "$snapshot_root" -maxdepth 1 -type f -name '*.zip' | wc -l | tr -d ' ')" -eq 1
test "$(find "$snapshot_root" -maxdepth 1 -type f -name '*.spdx.json' | wc -l | tr -d ' ')" -eq 5

expected_contents=$(mktemp "${TMPDIR:-/tmp}/permitmark-archive-contents.XXXXXXXX")
verification_root=$(mktemp -d "${TMPDIR:-/tmp}/permitmark-artifact-verify.XXXXXXXX")
trap 'rm -f "$expected_contents"; rm -rf "$verification_root"' EXIT HUP INT TERM
printf '%s\n' CHECKSUMS.md LICENSE NOTICE README.md permitmark >"$expected_contents"

if test "$expect_signed_arm64" -eq 1; then
	: "${PERMITMARK_SIGNED_CANDIDATE:?PERMITMARK_SIGNED_CANDIDATE is required for signed artifact verification}"
	test "$(shasum -a 256 "$PERMITMARK_SIGNED_CANDIDATE" | awk '{print $1}')" = "$(jq -er '.signed_candidate_sha256' "$snapshot_root/snapshot.json")"
	signed_verification="$verification_root/signed-verification"
	mkdir -p "$signed_verification"
	chmod 0700 "$signed_verification"
	if test "$expect_notarized_arm64" -eq 1; then
		: "${PERMITMARK_NOTARIZATION_ARCHIVE:?PERMITMARK_NOTARIZATION_ARCHIVE is required for notarized artifact verification}"
		: "${PERMITMARK_NOTARIZATION_INFO:?PERMITMARK_NOTARIZATION_INFO is required for notarized artifact verification}"
		: "${PERMITMARK_NOTARIZATION_LOG:?PERMITMARK_NOTARIZATION_LOG is required for notarized artifact verification}"
		scripts/verify-notarized-candidate.sh \
			"$PERMITMARK_SIGNED_CANDIDATE" \
			"$PERMITMARK_NOTARIZATION_ARCHIVE" \
			"$PERMITMARK_NOTARIZATION_INFO" \
			"$PERMITMARK_NOTARIZATION_LOG" \
			"$(jq -er '.identity_sha1' "$snapshot_root/snapshot.json")" \
			"$(jq -er '.team_id' "$snapshot_root/snapshot.json")" \
			"$(jq -er '.identity_sha256' "$snapshot_root/snapshot.json")" \
			"$signed_verification"
	else
		scripts/verify-signed-candidate.sh \
			"$PERMITMARK_SIGNED_CANDIDATE" \
			"$(jq -er '.identity_sha1' "$snapshot_root/snapshot.json")" \
			"$(jq -er '.team_id' "$snapshot_root/snapshot.json")" \
			"$(jq -er '.identity_sha256' "$snapshot_root/snapshot.json")" \
			"$signed_verification"
	fi
fi

native_os=$(go env GOOS)
native_arch=$(go env GOARCH)
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
	target_os=${target%/*}
	target_arch=${target#*/}
	target_name="permitmark_${snapshot_version}_${target_os}_${target_arch}"
	binary_name=permitmark
	archive="$snapshot_root/$target_name.tar.gz"
	if test "$target_os" = windows; then
		binary_name=permitmark.exe
		archive="$snapshot_root/$target_name.zip"
		printf '%s\n' CHECKSUMS.md LICENSE NOTICE README.md permitmark.exe >"$expected_contents"
	else
		printf '%s\n' CHECKSUMS.md LICENSE NOTICE README.md permitmark >"$expected_contents"
	fi
	test -f "$archive"
	test -f "$archive.spdx.json"
	destination="$verification_root/$target_name"
	mkdir -p "$destination"
	chmod 0700 "$destination"
	archive_names="$destination/archive-names.txt"
	if test "$target_os" = windows; then
		unzip -Z1 "$archive" | sort >"$archive_names"
	else
		tar -tzf "$archive" | sort >"$archive_names"
	fi
	cmp "$expected_contents" "$archive_names"
	if rg -n '(^/|(^|/)\.\.(/|$)|\\)' "$archive_names"; then
		printf 'unsafe archive path in %s\n' "$archive" >&2
		exit 1
	fi
	if test "$target_os" = windows; then
		unzip -qq "$archive" -d "$destination/unpacked"
	else
		mkdir -p "$destination/unpacked"
		tar -xzf "$archive" -C "$destination/unpacked"
	fi
	test "$(find "$destination/unpacked" -mindepth 1 -maxdepth 1 -type f | wc -l | tr -d ' ')" -eq 5
	test "$(find "$destination/unpacked" -mindepth 1 -maxdepth 1 ! -type f | wc -l | tr -d ' ')" -eq 0
	cmp "$destination/unpacked/$binary_name" "$snapshot_root/$target_name/$binary_name"
	if test "$expect_signed_arm64" -eq 1 && test "$target" = darwin/arm64; then
		cmp "$destination/unpacked/$binary_name" "$PERMITMARK_SIGNED_CANDIDATE"
	fi
	cmp "$destination/unpacked/LICENSE" LICENSE
	cmp "$destination/unpacked/NOTICE" NOTICE
	cmp "$destination/unpacked/README.md" README.md
	cmp "$destination/unpacked/CHECKSUMS.md" CHECKSUMS.md

	binary="$destination/unpacked/$binary_name"
	build_info="$destination/build-info.txt"
	go version -m "$binary" >"$build_info"
	awk '$1=="path" && $2=="github.com/lokomotifai/permitmark/cmd/permitmark" {found=1} END {exit !found}' "$build_info"
	for setting in "CGO_ENABLED=0" "GOOS=$target_os" "GOARCH=$target_arch" "vcs.revision=$source_commit" "vcs.modified=false" "-trimpath=true"; do
		awk -v wanted="$setting" '$1=="build" && $2==wanted {found=1} END {exit !found}' "$build_info"
	done
	file "$binary" >"$destination/file.txt"
	strings "$binary" >"$destination/strings.txt"
	if rg -n -F "$repository_root" "$destination/strings.txt" || rg -n '/private/tmp/permitmark|artifacts/cache|AKIA[A-Z0-9]{16}|ASIA[A-Z0-9]{16}|sk-[A-Za-z0-9_-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----' "$destination/strings.txt"; then
		printf 'debug path or credential-like literal found in %s\n' "$archive" >&2
		exit 1
	fi
	if rg -n -i 'googletagmanager|google-analytics|fonts\.googleapis|cdn\.jsdelivr|unpkg\.com|segment\.com|mixpanel|sentry\.io|datadog' "$destination/strings.txt"; then
		printf 'unexpected endpoint/telemetry marker found in %s\n' "$archive" >&2
		exit 1
	fi

	case "$target_os" in
		darwin)
			otool -L "$binary" >"$destination/imports.txt"
			if awk 'NR>1 && $1 != "/usr/lib/libSystem.B.dylib" && $1 != "/usr/lib/libresolv.9.dylib" && $1 != "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation" && $1 != "/System/Library/Frameworks/Security.framework/Versions/A/Security" {bad=1} END {exit !bad}' "$destination/imports.txt"; then
				printf 'unexpected Darwin dynamic dependency in %s\n' "$archive" >&2
				exit 1
			fi
			;;
		linux)
			objdump -p "$binary" >"$destination/imports.txt"
			if awk '$1=="NEEDED" {bad=1} END {exit !bad}' "$destination/imports.txt"; then
				printf 'unexpected Linux dynamic dependency in %s\n' "$archive" >&2
				exit 1
			fi
			;;
		windows)
			objdump -p "$binary" >"$destination/imports.txt"
			if awk '/DLL Name:/ {name=toupper($3); if (name!="KERNEL32.DLL" && name!="ADVAPI32.DLL" && name!="NTDLL.DLL" && name!="USER32.DLL") bad=1} END {exit !bad}' "$destination/imports.txt"; then
				printf 'unexpected Windows dynamic dependency in %s\n' "$archive" >&2
				exit 1
			fi
			;;
	esac

	if test "$target_os" = "$native_os" && test "$target_arch" = "$native_arch"; then
		native_version=$($binary --version)
		printf '%s\n' "$native_version" | grep -F "permitmark $snapshot_version ($source_commit," >/dev/null
		printf '%s\n' "$native_version" | grep -F "$target_os/$target_arch" >/dev/null
	fi

	sbom="$archive.spdx.json"
	binary_digest=$(shasum -a 256 "$binary" | awk '{print $1}')
	jq -e --arg artifact "${archive##*/}" --arg commit "$source_commit" --arg created "$source_time" '
		.spdxVersion == "SPDX-2.3" and
		.dataLicense == "CC0-1.0" and
		(.name == ("permitmark-" + $artifact)) and
		(.comment == ("source_commit=" + $commit + "; artifact=" + $artifact)) and
		(.creationInfo.created == $created) and
		(.documentDescribes | length == 1) and
		(.packages | length > 1)
	' "$sbom" >/dev/null
	jq -e --arg digest "$binary_digest" '
		.documentDescribes[0] as $root |
		any(.packages[]; .SPDXID == $root and any(.checksums[]?; .algorithm == "SHA256" and .checksumValue == $digest))
	' "$sbom" >/dev/null
	awk '$1=="dep" {print $2" "$3}' "$build_info" | sort >"$destination/build-dependencies.txt"
	jq -r '.documentDescribes[0] as $root | .packages[] | select(.SPDXID != $root) | .name + " " + .versionInfo' "$sbom" | sort >"$destination/sbom-dependencies.txt"
	cmp "$destination/build-dependencies.txt" "$destination/sbom-dependencies.txt"
	while IFS=' ' read -r module_name module_version; do
		test -n "$module_name"
		test -n "$module_version"
		rg -F -q "$module_name" NOTICE LICENSES
	done <"$destination/sbom-dependencies.txt"
done

jq -e '
	.schema_version == 1 and .publication_status == "unpublished-local-preview" and
	(.targets | length == 5) and
	(all(.targets[]; .artifact == "preview" and (.runtime == "unperformed" or .runtime == "unperformed-on-native-architecture" or .runtime == "native-observed-on-current-host")))
' packaging/platform-support.json >/dev/null

jq -e --arg commit "$source_commit" '
	._type == "https://in-toto.io/Statement/v1" and
	.predicateType == "https://slsa.dev/provenance/v1" and
	(.subject | length == 11) and
	(.predicate.buildDefinition.resolvedDependencies[] | select(.digest.gitCommit == $commit))
' "$snapshot_root/provenance.intoto.jsonl" >/dev/null
jq -r '.subject[] | .name + " " + .digest.sha256' "$snapshot_root/provenance.intoto.jsonl" | while IFS=' ' read -r subject_name subject_digest; do
	test "$(shasum -a 256 "$snapshot_root/$subject_name" | awk '{print $1}')" = "$subject_digest"
done

printf 'release_artifacts=PASS version=%s commit=%s targets=5 archives=5 sboms=5\n' "$snapshot_version" "$source_commit"
