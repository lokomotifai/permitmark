# WP-13 independent verifier brief

> Current PermitMark release-candidate brief. A verdict for another source,
> binary, package, or product name is not transferable.

The exact verification inputs are:

- gate-source commit `8531b89d7d0d1b9d644ec04fab0b7e435a12aad9`;
- candidate-source commit `6210186e73794e306d990b7b66fffdf728e40410`;
- exact Developer ID macOS arm64 candidate SHA-256
  `ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`;
- signed WP-10 manifest SHA-256
  `318f59c2d882fc8648a90f096c3a971010f79d1f14b7303146f22494f4b7d810`;
- independent signed-WP11 verdict SHA-256
  `f9fd788e6945e714a3050db223b5694ae68372de6ca114b14a4234469bf464b2`;
- revised WP-12 manifest SHA-256
  `cbc1d1bdbeeee409114bc1c51810ab641b4ca9a459b0bfebe773e79bb2f19638`;
- signed-release manifest SHA-256
  `5f6058dedcd968a33a667f10ccf664178630225af1b6899da8695708184b2b63`;
- signed macOS arm64 archive SHA-256
  `c65343402ea892ef8a10b689bc9600dfaed4ba79c32b2926868340fd2dc14aa9`;
- release checksums SHA-256
  `ebec202fda1dcdf2f5bd7bca7576e5dcded0fcff4c9d97dc5e338c9d7cd4abaa`.

The verifier receives only the exact candidate archive/checksum, this brief,
the independent signed-WP11 verdict, revised WP-12 synthetic manifest, and the
commands named in this brief and the public release runbook. It must not receive
maker reasoning, real managed values, project identifiers, or private task
content.

Before execution, create a fresh no-hardlinks, remote-free detached checkout at
the exact gate-source commit and use private Go caches. Verify the candidate
commit and every supplied digest, and keep module/checksum networking disabled.
Require the revised WP-12 manifest to bind the same commit,
binary digest, synthetic chain head, twenty cycles/sixty decisions, native
cleanup, zero managed-value persistence, permanent real-dogfood waiver, zero
real-work hours, and accepted residual risk. Require the
signed-release manifest to bind that commit/digest plus the observed Team ID,
leaf-certificate digest, five archives, five SPDX documents, and the signed
WP-10/WP-11 verdicts. A source-only ad-hoc rebuild is preparation evidence, not
a substitute for that exact signed artifact manifest.

Run `make gate-release-candidate` natively on Darwin arm64 outside filesystem
sandboxing, then independently rebuild and compare the candidate. Install the
archive binary into a fresh private executable directory without changing a
system path. Starting from no PermitMark state, follow the
README with an unmistakably synthetic value and observe allow, native ask,
deny, `verify --json`, and the loopback dashboard. Confirm the installed binary
digest before and after the run. Scan the clean-user project, state, runtime
database/WAL/SHM, captures, caches, and retained artifacts for raw plus standard
and URL-safe Base64 padded/unpadded forms.

The harness must stop the broker, remove only its ownership-marked synthetic
state, delete and confirm absence of every explicitly named synthetic managed
entry/signing seed/anchor, and confirm no fixture process remains. Do not remove
pre-existing state or enumerate unrelated Keychain items.

The independent verdict is `PASS` only when all commands pass, the install and
cleanup are native-observed, every digest binds the same candidate, all scans
report zero, findings are empty, and the handoff never implies real-work
dogfooding. Require `unresolved_findings=0`; create a mode-0700 verdict
directory with a mode-0600 verdict and adjacent SHA-256 sidecar. Record
platform-native versus cross-built observations separately.
Publication, registry submission, notarization,
trademark clearance, disclosure operation, CLA approval, Windows signing, and a
third-party penetration test remain `unperformed` unless directly evidenced;
never infer them from a technical gate.
