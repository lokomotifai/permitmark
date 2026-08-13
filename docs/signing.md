# Local Developer ID candidate signing

Proofmark's local dogfood candidate uses the exact explicitly approved
Developer ID Application identity, selected by its SHA-1 identity hash because
the login Keychain currently contains two certificates with the same display
name. The gate additionally binds the embedded leaf certificate's SHA-256 and
Team ID, so the SHA-1 value is only an unambiguous `codesign` selector.

Run the signed WP-10 candidate gate only with the approved values:

```sh
PROOFMARK_SIGNING_IDENTITY_SHA1=BEF889F43627EB304DB1ACCD2508CDDB3BE3D7D9 \
PROOFMARK_SIGNING_TEAM_ID=FF83T227P2 \
PROOFMARK_SIGNING_CERT_SHA256=97d086e276466e3c10881467b2f987df85e9e689fd6ba1160979542f1209184a \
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
