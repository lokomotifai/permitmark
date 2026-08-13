# WP-11 independent verifier brief

> Historical Proofmark candidate brief. Its exact digests and verdict are not
> transferable to the PermitMark rename.

The verifier receives conditions and artifacts, not the maker's conclusions.
Use a remote-free clean local checkout of frozen commit
`988e07d2a2ab25831becaaa86721942a65d706de`, the exact private signed binary
whose SHA-256 is
`febe13ae45374b451bb5fde15f43d41b2faac4e1b0a197c0fbdcd46654e42f60`,
the reviewed module cache, the authorized local `file://` Go vulnerability
database, and a fresh private Go build cache. Do not contact Claude Code, a
package registry, a Git remote, Apple, or any other network service.

Run, on native Darwin arm64 outside filesystem sandboxing so Unix IPC and the
native Keychain can operate:

    make clean-test-cache
    make test-invariants COUNT=1
    make test-broker-kill-matrix
    make test-redaction-50mib
    make verify-no-egress
    make verify-no-secret-artifacts
    make verify-release-artifacts
    make gate-wp11-independent

`GOPROXY`, `GOSUMDB`, and cgo must remain off. `GOVULNDB` must be an absolute
`file://` URL for the reviewed official database. The randomized fixture uses
`proofmark-fixture-v1`; report only its SHA-256 digest. Reuse the immutable
Checkpoint A WP-07 independent live verdict by digest and make no new Claude
call.

The exit verdict requires exactly one executed PASS for INV-001 through
INV-011, separate PASS fields for INV-001, INV-002, INV-003, INV-005, INV-007,
INV-008, and INV-011, a candidate binary digest, zero unresolved findings, and
raw plus standard/Base64URL padded/unpadded artifact scans with zero matches.

Separately verify the supplied exact signed binary, without re-signing it:

    mkdir -m 0700 /absolute/private/verification
    scripts/verify-signed-candidate.sh \
      /absolute/private/proofmark \
      BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9 \
      FF83T227P2 \
      97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a \
      /absolute/private/verification

Require the candidate's `go version -m` revision to equal the frozen commit
with `vcs.modified=false`, its mode to be owner-executable and not group/world
writable, and its digest to match the signed WP-10 manifest. Repeat the native
clean-user install helper against that exact binary; independently confirm that
the Proofmark Keychain service, production state root, and broker process are
absent afterward. The final independent verdict must contain exact lines for
`commit=`, `candidate_binary_sha256=`, `identity_sha256=`, `team_id=`,
`unresolved_findings=0`, and `verdict=PASS`. It must not substitute the ad-hoc
binary rebuilt by the source gate for the supplied signed binary.

macOS arm64 remains preview until this signed supplement passes and update
continuity is observed. Darwin amd64, Linux amd64/arm64, and Windows amd64 remain
preview and native-unperformed.
