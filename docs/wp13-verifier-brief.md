# WP-13 independent verifier brief

> Historical Proofmark release-candidate brief. Its exact digests and verdict
> are not transferable to the PermitMark rename.

The verifier receives only the exact candidate archive/checksum, this brief,
the independent signed-WP11 verdict, revised WP-12 synthetic manifest, and the
commands named in this brief and the public release runbook. It must not receive
maker reasoning, real managed values, project identifiers, or private task
content.

Before execution, create a fresh remote-free detached checkout and private Go
caches, verify the candidate commit and archive digest, and keep module/checksum
networking disabled. Require the revised WP-12 manifest to bind the same commit,
binary digest, synthetic chain head, twenty cycles/sixty decisions, native
cleanup, zero managed-value persistence, permanent real-dogfood waiver, zero
real-work hours, and accepted residual risk. Require the
signed-release manifest to bind that commit/digest plus the observed Team ID,
leaf-certificate digest, five archives, five SPDX documents, and the signed
WP-10/WP-11 verdicts. A source-only ad-hoc rebuild is preparation evidence, not
a substitute for that exact signed artifact manifest.

Run `make gate-release-candidate`, then independently rebuild and compare the
candidate. Install the archive binary into a fresh private executable directory
without changing a system path. Starting from no Proofmark state, follow the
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
dogfooding. Record platform-native versus cross-built observations separately.
Publication, registry submission, notarization,
trademark clearance, disclosure operation, CLA approval, Windows signing, and a
third-party penetration test remain `unperformed` unless directly evidenced;
never infer them from a technical gate.
