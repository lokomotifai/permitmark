# Checksum reference

Verify any PermitMark archive against the adjacent `checksums.txt` before
unpacking it:

    shasum -a 256 -c checksums.txt

The checksum list also covers each SPDX SBOM and the local provenance statement.

The published macOS arm64 technical preview additionally carries a Developer ID
signature with a secure timestamp and Apple notarization, and the Homebrew cask
pins the published archive's SHA-256. Verify the installed binary's signature
with:

    codesign --verify --strict --verbose=2 "$(command -v permitmark)"

Local snapshots built from source are unpublished artifacts and carry none of
that: a checksum proves byte identity only. It is not a signature, a notarization
record, a publication record, or a support claim.
