# WP-11 independent verifier brief

The verifier receives conditions and artifacts, not the maker's conclusions.
Use a clean local checkout of the frozen candidate, the reviewed module cache,
the authorized local `file://` Go vulnerability database, and a fresh private
Go build cache. Do not contact Claude Code, a package registry, a Git remote, or
any other network service.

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
macOS arm64 remains preview because signing is ad-hoc. Darwin amd64, Linux
amd64/arm64, and Windows amd64 remain preview and native-unperformed.
