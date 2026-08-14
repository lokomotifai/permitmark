#!/bin/sh
set -eu
umask 077

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$repository_root"
if test "$#" -ne 8; then
	printf '%s\n' 'usage: verify-notarized-candidate.sh BINARY ARCHIVE SUBMISSION_INFO NOTARY_LOG IDENTITY_SHA1 TEAM_ID CERT_SHA256 OUTPUT_DIR' >&2
	exit 2
fi

binary=$1
archive=$2
submission_info=$3
notary_log=$4
identity_sha1=$5
team_id=$6
certificate_sha256=$7
output_directory=$8

case "$identity_sha1" in
	*[!0-9A-F]*|'') printf '%s\n' 'identity SHA-1 must be uppercase hexadecimal' >&2; exit 2 ;;
esac
case "$certificate_sha256" in
	*[!0-9a-f]*|'') printf '%s\n' 'certificate SHA-256 must be lowercase hexadecimal' >&2; exit 2 ;;
esac
case "$team_id" in
	*[!0-9A-Z]*|'') printf '%s\n' 'Team ID must be uppercase alphanumeric' >&2; exit 2 ;;
esac
test "${#identity_sha1}" -eq 40
test "${#certificate_sha256}" -eq 64
test "${#team_id}" -eq 10
test -f "$binary"
test -x "$binary"
test -f "$archive"
test -f "$submission_info"
test -f "$notary_log"
test -d "$output_directory"
test "$(stat -f '%Lp' "$output_directory")" = 700

submission_id=$(jq -er 'select(.status == "Accepted") | .id' "$submission_info")
case "$submission_id" in
	????????-????-????-????-????????????) ;;
	*) printf '%s\n' 'notarization submission ID is not a UUID' >&2; exit 2 ;;
esac
log_submission_id=$(jq -er 'select(.status == "Accepted") | .jobId' "$notary_log")
test "$(printf '%s' "$submission_id" | tr '[:lower:]' '[:upper:]')" = "$(printf '%s' "$log_submission_id" | tr '[:lower:]' '[:upper:]')"
jq -e '(.issues == null) or (.issues | type == "array" and length == 0)' "$notary_log" >/dev/null
jq -e '.ticketContents != null' "$notary_log" >/dev/null

archive_sha256=$(shasum -a 256 "$archive" | awk '{print $1}')
log_archive_sha256=$(jq -er '.sha256' "$notary_log")
test "$archive_sha256" = "$log_archive_sha256"

signature="$output_directory/codesign.txt"
requirements="$output_directory/designated-requirement.txt"
gatekeeper="$output_directory/gatekeeper.txt"
archive_listing="$output_directory/archive-listing.txt"
: >"$signature"
: >"$requirements"
: >"$gatekeeper"
: >"$archive_listing"
chmod 0600 "$signature" "$requirements" "$gatekeeper" "$archive_listing"

codesign --verify --strict --verbose=4 "$binary" 2>>"$signature"
codesign --display --verbose=4 --extract-certificates="$output_directory/signing-certificate-" "$binary" 2>>"$signature"
codesign --display --requirements - "$binary" >"$requirements" 2>&1

leaf="$output_directory/signing-certificate-0"
test -f "$leaf"
chmod 0600 "$output_directory"/signing-certificate-*
observed_leaf_sha1=$(shasum -a 1 "$leaf" | awk '{print toupper($1)}')
observed_leaf_sha256=$(shasum -a 256 "$leaf" | awk '{print $1}')
observed_team_id=$(sed -n 's/^TeamIdentifier=//p' "$signature")
timestamp=$(sed -n 's/^Timestamp=//p' "$signature")
test "$(printf '%s\n' "$observed_team_id" | wc -l | tr -d ' ')" -eq 1
test "$(printf '%s\n' "$timestamp" | wc -l | tr -d ' ')" -eq 1
test -n "$timestamp"
test "$observed_leaf_sha1" = "$identity_sha1"
test "$observed_leaf_sha256" = "$certificate_sha256"
test "$observed_team_id" = "$team_id"
grep -Eq "^Authority=Developer ID Application: .+ \($team_id\)$" "$signature"
grep -Fx 'Authority=Developer ID Certification Authority' "$signature" >/dev/null
grep -Fx 'Authority=Apple Root CA' "$signature" >/dev/null
grep -Eq '^CodeDirectory .*flags=0x10000\(runtime\)' "$signature"
grep -Fx 'Hash type=sha256 size=32' "$signature" >/dev/null
grep -Eq "certificate leaf\[subject\.OU\] = \"?$team_id\"?" "$requirements"
cdhash=$(sed -n 's/^CDHash=//p' "$signature")
test -n "$cdhash"
jq -e --arg cdhash "$cdhash" '
  (.ticketContents | type == "array" and length == 1) and
  (.ticketContents[0].cdhash == $cdhash) and
  (.ticketContents[0].digestAlgorithm == "SHA-256") and
  (.ticketContents[0].arch == "arm64")
' "$notary_log" >/dev/null

if spctl --assess --type execute --verbose=4 "$binary" >"$gatekeeper" 2>&1; then
	grep -F 'source=Notarized Developer ID' "$gatekeeper" >/dev/null
	gatekeeper_assessment='PASS;Notarized Developer ID'
elif grep -F 'the code is valid but does not seem to be an app' "$gatekeeper" >/dev/null; then
	gatekeeper_assessment='NOT_APPLICABLE;standalone_Mach-O_is_not_an_app'
else
	cat "$gatekeeper" >&2
	exit 1
fi

extract_root=$(mktemp -d /private/tmp/permitmark-notary-archive.XXXXXXXX)
trap 'rm -rf "$extract_root"' EXIT HUP INT TERM
ditto -x -k "$archive" "$extract_root"
find "$extract_root" -type l -print >"$output_directory/archive-symlinks.txt"
chmod 0600 "$output_directory/archive-symlinks.txt"
test ! -s "$output_directory/archive-symlinks.txt"
find "$extract_root" -type f -print | sort >"$archive_listing"
archived_binary_count=$(find "$extract_root" -type f -name permitmark ! -name '._*' | wc -l | tr -d ' ')
test "$archived_binary_count" -eq 1
archived_binary=$(find "$extract_root" -type f -name permitmark ! -name '._*' -print)
cmp "$binary" "$archived_binary"

binary_sha256=$(shasum -a 256 "$binary" | awk '{print $1}')
ticket_contents_sha256=$(jq -cS '.ticketContents' "$notary_log" | shasum -a 256 | awk '{print $1}')
{
	printf 'kind=permitmark-notarized-candidate-observation-v1\n'
	printf 'binary_sha256=%s\n' "$binary_sha256"
	printf 'archive_sha256=%s\n' "$archive_sha256"
	printf 'submission_id=%s\n' "$submission_id"
	printf 'submission_status=Accepted\n'
	printf 'notary_issues=0\n'
	printf 'ticket_contents_sha256=%s\n' "$ticket_contents_sha256"
	printf 'identity_sha1=%s\n' "$observed_leaf_sha1"
	printf 'identity_sha256=%s\n' "$observed_leaf_sha256"
	printf 'team_id=%s\n' "$observed_team_id"
	printf 'cdhash=%s\n' "$cdhash"
	printf 'authority=Developer ID Application\n'
	printf 'hardened_runtime=PASS\n'
	printf 'signature_hash=sha256\n'
	printf 'secure_timestamp=%s\n' "$timestamp"
	printf 'notary_ticket_binding=PASS;exact_binary_cdhash_and_arm64\n'
	printf 'gatekeeper_assessment=%s\n' "$gatekeeper_assessment"
	printf 'archive_exact_binary=PASS\n'
	printf 'stapling=NOT_APPLICABLE;standalone_binary_ticket_cannot_be_stapled\n'
	printf 'verdict=NOTARIZED CANDIDATE OBSERVATION PASS\n'
} >"$output_directory/notarized-candidate-observation.txt"
chmod 0600 "$output_directory/notarized-candidate-observation.txt"

trap - EXIT HUP INT TERM
rm -rf "$extract_root"
printf 'NOTARIZED CANDIDATE OBSERVATION PASS binary_sha256=%s submission_id=%s\n' "$binary_sha256" "$submission_id"
