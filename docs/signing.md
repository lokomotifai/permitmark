# Local Developer ID candidate signing

The current post-rename PermitMark maker candidate passed on 2026-08-14 at exact
source commit `6210186e73794e306d990b7b66fffdf728e40410`. Its hardened-runtime
Developer ID macOS arm64 binary SHA-256 is
`ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`;
the private WP-10 manifest SHA-256 is
`318f59c2d882fc8648a90f096c3a971010f79d1f14b7303146f22494f4b7d810`.
This is maker evidence, not an independent verdict, public release, or
notarized artifact.

Independent signed-WP11 requalification passed on 2026-08-14 with zero
unresolved findings. Its private mode-0600 verdict SHA-256 is
`f9fd788e6945e714a3050db223b5694ae68372de6ca114b14a4234469bf464b2`.
The independent source-gate manifest SHA-256 is
`6d2cdbb8ecdebae17a524766d4e1bed945619339530f39c7e187274d57ba4194`;
the exact signed clean-user install observation SHA-256 is
`e4443ab9ccaa1dbd6f8fd05f1c851e72701c4e81ed98e9cb674219efafb20ec2`.
Revised synthetic WP-12 subsequently passed against the same exact candidate;
its private manifest SHA-256 is
`cbc1d1bdbeeee409114bc1c51810ab641b4ca9a459b0bfebe773e79bb2f19638`.
Independent WP-13 subsequently passed at exact gate-source commit
`8531b89d7d0d1b9d644ec04fab0b7e435a12aad9`. Its private mode-0600 verdict
SHA-256 is
`de51d798a0455c0cdc4cc8f831f28dfd01d5752ec58b845c6ccb11fc0fdd36e7`.
The signed-release manifest SHA-256 is
`5f6058dedcd968a33a667f10ccf664178630225af1b6899da8695708184b2b63`;
the exact signed macOS arm64 archive SHA-256 is
`c65343402ea892ef8a10b689bc9600dfaed4ba79c32b2926868340fd2dc14aa9`.
This is an independently verified private technical candidate, not a
notarized, published, or supported release.

The signing gate uses the exact explicitly approved
Developer ID Application identity, selected by its SHA-1 identity hash because
the login Keychain currently contains two certificates with the same display
name. The gate additionally binds the embedded leaf certificate's SHA-256 and
Team ID, so the SHA-1 value is only an unambiguous `codesign` selector.

Run the signed WP-10 candidate gate only with the approved values:

```sh
PERMITMARK_SIGNING_IDENTITY_SHA1=BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9 \
PERMITMARK_SIGNING_TEAM_ID=FF83T227P2 \
PERMITMARK_SIGNING_CERT_SHA256=97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a \
GOVULNDB=file:///absolute/authorized/local/vulnerability/database \
make gate-wp10-signed-candidate
```

The command performs no publication, upload, notarization, or timestamp-network
request. It creates a hardened-runtime Developer ID signed macOS arm64 binary
under the private ignored gate directory, verifies the embedded Apple chain,
Team ID and leaf digest, and runs the exact binary through the synthetic native
Keychain/IPC/hook/verify/dashboard/cleanup harness. The ordinary five-target
snapshot remains an unsigned/ad-hoc local preview; final signed archives and
notarization remain separate release operations.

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
