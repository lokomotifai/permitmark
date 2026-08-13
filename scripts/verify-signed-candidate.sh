#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test "$#" -ne 5; then
	printf '%s\n' 'usage: verify-signed-candidate.sh BINARY IDENTITY_SHA1 TEAM_ID CERT_SHA256 OUTPUT_DIR' >&2
	exit 2
fi
binary=$1
identity_sha1=$2
team_id=$3
certificate_sha256=$4
output_directory=$5

case "$identity_sha1" in
	*[!0-9A-F]*|'') printf '%s\n' 'identity SHA-1 must be uppercase hexadecimal' >&2; exit 2 ;;
esac
case "$certificate_sha256" in
	*[!0-9a-f]*|'') printf '%s\n' 'certificate SHA-256 must be lowercase hexadecimal' >&2; exit 2 ;;
esac
test "${#identity_sha1}" -eq 40
test "${#certificate_sha256}" -eq 64
case "$team_id" in
	*[!0-9A-Z]*|'') printf '%s\n' 'Team ID must be uppercase alphanumeric' >&2; exit 2 ;;
esac
test "${#team_id}" -eq 10
test -f "$binary"
test -x "$binary"
test -d "$output_directory"
test "$(stat -f '%Lp' "$output_directory")" = 700

signature="$output_directory/codesign.txt"
requirements="$output_directory/designated-requirement.txt"
: >"$signature"
: >"$requirements"
chmod 0600 "$signature" "$requirements"
codesign --verify --strict --verbose=4 "$binary" 2>>"$signature"
codesign --display --verbose=4 --extract-certificates="$output_directory/signing-certificate-" "$binary" 2>>"$signature"
codesign --display --requirements - "$binary" >"$requirements" 2>&1

leaf="$output_directory/signing-certificate-0"
test -f "$leaf"
chmod 0600 "$output_directory"/signing-certificate-*
observed_leaf_sha1=$(shasum -a 1 "$leaf" | awk '{print toupper($1)}')
observed_leaf_sha256=$(shasum -a 256 "$leaf" | awk '{print $1}')
observed_team_id=$(sed -n 's/^TeamIdentifier=//p' "$signature")
test "$(printf '%s\n' "$observed_team_id" | wc -l | tr -d ' ')" -eq 1
test "$observed_leaf_sha1" = "$identity_sha1"
test "$observed_leaf_sha256" = "$certificate_sha256"
test "$observed_team_id" = "$team_id"
grep -Eq "^Authority=Developer ID Application: .+ \($team_id\)$" "$signature"
grep -Fx 'Authority=Developer ID Certification Authority' "$signature" >/dev/null
grep -Fx 'Authority=Apple Root CA' "$signature" >/dev/null
grep -Eq '^CodeDirectory .*flags=0x10000\(runtime\)' "$signature"
grep -Fx 'Hash type=sha256 size=32' "$signature" >/dev/null
grep -Eq "certificate leaf\[subject\.OU\] = \"?$team_id\"?" "$requirements"

binary_sha256=$(shasum -a 256 "$binary" | awk '{print $1}')
cdhash=$(sed -n 's/^CDHash=//p' "$signature")
test -n "$cdhash"
{
	printf 'kind=permitmark-signed-candidate-observation-v1\n'
	printf 'binary_sha256=%s\n' "$binary_sha256"
	printf 'identity_sha1=%s\n' "$observed_leaf_sha1"
	printf 'identity_sha256=%s\n' "$observed_leaf_sha256"
	printf 'team_id=%s\n' "$observed_team_id"
	printf 'cdhash=%s\n' "$cdhash"
	printf 'authority=Developer ID Application\n'
	printf 'hardened_runtime=PASS\n'
	printf 'signature_hash=sha256\n'
	printf 'timestamp=none;local_signed_candidate\n'
	printf 'notarization=UNPERFORMED\n'
	printf 'verdict=SIGNED CANDIDATE OBSERVATION PASS\n'
} >"$output_directory/signed-candidate-observation.txt"
chmod 0600 "$output_directory/signed-candidate-observation.txt"
printf 'SIGNED CANDIDATE OBSERVATION PASS binary_sha256=%s team_id=%s identity_sha256=%s\n' "$binary_sha256" "$team_id" "$certificate_sha256"
