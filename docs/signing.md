# Developer ID signing and notarization

The current post-rename PermitMark candidate comes from exact source commit
`6210186e73794e306d990b7b66fffdf728e40410`. Its hardened-runtime,
secure-timestamp Developer ID macOS arm64 binary SHA-256 is
`0a248b7238bf5cabf77652bce5ea21fcf669534075c672e9b312afbcc83a80ad`.
Apple's notarization service accepted the exact submission
`8d8eed1e-6c13-4bd6-af0b-2fa30c0a0e92` with status code zero and no reported
issues. The private notarized WP-10 manifest SHA-256 is
`313522556d6436dcbbfe1e88a0b22c0247e939a637717edc7f33ab9cbdc85560`.

Independent notarized-WP11 requalification passed with zero unresolved
findings. Its private mode-0600 verdict SHA-256 is
`397449ac75099986e7420f1142db851e9cfe4a4068d1f73686e1a5e7626cd0de`;
the independent source-gate manifest SHA-256 is
`8b928e6e7aa33f539da53ca960b20a8eee47fba38cd4a30e2155a3b5272ad468`;
and its clean-user observation SHA-256 is
`214efc6591d1531651fa925c3b12e787751f069b8a2522c0e9e67259b4eafdea`.
Revised synthetic WP-12 then passed against the same exact bytes; its private
manifest SHA-256 is
`4ba6a1f1cbd27902a7706f6fc3002dfa5f5079a3aecd02d7df3f863056686f70`.
Package-specific independent WP-13 passed at exact gate/packaging commit
`593c39a0e00332d042342b6fb6aea628c9bc38c5`. The notarized-release manifest
SHA-256 is
`f7985816fcb035a55e8579bc6bcfc05e22809a2123e4fd9ddfad8bdddb73fe92`;
the independent verdict SHA-256 is
`27fceed502937dc8c39ebb467bf6d7cebf0ee80d792663df8c492fc0f306a8ad`.
None of this publishes a release or creates public support.

The signing identity is selected by its SHA-1 identity hash because the login
Keychain contains two certificates with the same display name. Every gate also
binds the embedded leaf certificate SHA-256 and Team ID; SHA-1 is only the
unambiguous `codesign` selector.

For a new local, timestamp-free rehearsal candidate, run:

```sh
PERMITMARK_SIGNING_IDENTITY_SHA1=BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9 \
PERMITMARK_SIGNING_TEAM_ID=FF83T227P2 \
PERMITMARK_SIGNING_CERT_SHA256=97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a \
GOVULNDB=file:///absolute/authorized/local/vulnerability/database \
make gate-wp10-signed-candidate
```

`gate-wp10-signed-candidate` deliberately performs no publication, upload,
notarization, or timestamp-network request. It is not the current notarized
candidate. The notarized gate instead consumes an already timestamped exact
binary plus its ZIP, Apple submission info, and notarization log, then verifies
the ticket binding, strict signature, Team ID, leaf digest, archive equality,
native Keychain/IPC/hook behavior, and cleanup. A standalone Mach-O receives a
notarization ticket but is not an app bundle: Gatekeeper app assessment and
ticket stapling are recorded as `NOT_APPLICABLE`, never as PASS.

## Historical Proofmark evidence

The former Proofmark exact clean-commit observation passed at commit
`988e07d2a2ab25831becaaa86721942a65d706de`. The signed binary SHA-256 is
`febe13ae45374b451bb5fde15f43d41b2faac4e1b0a197c0fbdcd46654e42f60`
and the private gate manifest SHA-256 is
`6e311bb12ab8295039059841a94f34b263eea22f3f7d83e038091d82e4a19995`.
The signed-candidate independent WP-11 supplement subsequently passed with zero
unresolved findings. Its mode-0600 verdict is retained privately at
`/private/tmp/proofmark-wp11-independent.KtUYneVl/verdict/wp11-signed-independent-verdict.txt`;
SHA-256 is
`24be790a4f0e089b6b16cc7441ef4f06e8cd65483a91f99d61cda4f298fab21f`.
The product owner subsequently removed the real-work clock under D-062. Revised
WP-12 binds this exact candidate to twenty native synthetic cycles; real-work
dogfood remains permanently waived and unperformed with zero qualifying hours.

## Historical WP-13 technical-candidate replay

The independent WP-13 verdict passed at gate-source commit
`eceb4ec7c7361e3efadd130b2f2e6b3a1e0ea1c6`. A cold replay requires five
private absolute input paths; select files only when their SHA-256 values match:

- exact candidate: `febe13ae45374b451bb5fde15f43d41b2faac4e1b0a197c0fbdcd46654e42f60`;
- signed WP-10 manifest: `6e311bb12ab8295039059841a94f34b263eea22f3f7d83e038091d82e4a19995`;
- independent signed-WP11 verdict: `24be790a4f0e089b6b16cc7441ef4f06e8cd65483a91f99d61cda4f298fab21f`;
- revised WP-12 manifest: `868f3aa796be370e2ee879d8e63366ccf0f147bf0cf91e3462cb88a39ea59731`;
- signed-release manifest: `0cf66e3bfa679e5ae128418bf1b06741a595dafd6ae12c96c13cf4d1eec36893`.

With the reviewed offline module cache and vulnerability database available,
the replay command shape is:

```sh
GOMODCACHE=/absolute/reviewed/module-cache \
GOVULNDB=file:///absolute/reviewed/vulnerability/database \
WP12_SYNTHETIC_MANIFEST=/absolute/wp12/manifest.txt \
WP12_CANDIDATE_BINARY=/absolute/proofmark \
WP12_WP10_MANIFEST=/absolute/wp10/manifest.txt \
WP12_WP11_VERDICT=/absolute/wp11/verdict.txt \
WP13_SIGNED_RELEASE_MANIFEST=/absolute/wp13/signed-release/manifest.txt \
make gate-release-candidate
```

That replay command is retained only to reproduce the former-name evidence; it
must fail source/candidate binding against renamed PermitMark source. A new
PermitMark replay will replace every private input digest. The gate is
network-disabled and must start from a clean remote-free tree. It
does not notarize, publish, submit a package, contact a penetration-test vendor,
or turn the unsigned cross-built targets into supported platforms. The
independent verdict SHA-256 is
`68029557cee3516d03e7a82edc1051cac4c990dc8d8ac7cea7e0eb893c5bac93`.
