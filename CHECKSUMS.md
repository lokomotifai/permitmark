# Snapshot checksum reference

PermitMark snapshots are unpublished local artifacts. Verify an archive against
the adjacent `checksums.txt` before unpacking it:

    shasum -a 256 -c checksums.txt

The checksum list also covers each SPDX SBOM and the unsigned local provenance
statement. A checksum proves byte identity only; it is not a release signature,
notarization, publication record, or support claim. No public release exists.
