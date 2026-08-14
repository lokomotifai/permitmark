# Development and hermetic verification

## Toolchain policy

The language floor is Go 1.26.4. Verification uses the latest
installed Go 1.26 patch and rejects automatic toolchain download with
`GOTOOLCHAIN=local`. WP-00 has no module dependency beyond the standard library.
WP-02 adds exact `mvdan.cc/sh/v3` 3.13.1 and
`go.yaml.in/yaml/v3` 3.0.5 module requirements. All post-bootstrap checks use
`GOPROXY=off` with `GOFLAGS=-mod=readonly`.
WP-04 adds the separately authorized `modernc.org/sqlite` v1.56.0 and exact
`modernc.org/libc` v1.74.4 pair. Its reviewed declared runtime graph is pinned
in `go.mod`/`go.sum`; the driver embeds SQLite 3.53.3 and remains cgo-free.
Go telemetry is disabled, and Go plus golangci-lint caches are kept under the
ignored `artifacts/cache` tree so a hermetic gate does not write user-global
state.

The lint gate requires an installed golangci-lint 2.x binary and uses the
checked-in v2 configuration. The gate records the complete reported version;
advancing the accepted major or changing lint semantics requires an engineering
decision and a clean gate run. GoReleaser configuration is build-only and has
publication disabled. The WP-10 release gate additionally requires GoReleaser,
govulncheck, and an explicitly authorized local vulnerability database; tool or
database acquisition remains outside hermetic verification.
The passing WP-10 observation used GoReleaser 2.17.1, govulncheck 1.6.0,
Syft 1.50.0, and an official `vuln.go.dev` bulk database served to govulncheck
through an absolute `file://` URL. Reproduction must set `GOVULNDB` to such a
reviewed local database; the gate refuses an HTTP(S) database URL.

## Bootstrap boundary

Tool installation or upgrade is not hermetic verification. It may contact a
package registry or upstream release host and therefore requires separate
operator authorization, including exact tool, destination domains, credential
use, and data classification.

After that approval, the operator may use the platform's approved package
manager or an official checksum-verified archive to install:

- a supported Go 1.26 toolchain at or above 1.26.4;
- golangci-lint 2.x compatible with that Go line.

WP-02's separately approved module bootstrap contacted only `proxy.golang.org`
and `sum.golang.org`, used no credentials, and sent module names plus ordinary
Go client metadata but no repository source or fixture content. Exact module
versions and checksums are pinned by `go.mod` and `go.sum`; bootstrap evidence is
retained outside the distributable repository.

This repository intentionally contains no bootstrap script that downloads or
executes remote content. The operator records command, resolved version,
checksum, contacted domains, and UTC timestamp in the authorization ledger
before treating the tool as available.

## WP-00 environment observation

On 2026-08-12, before implementation-time bootstrap, these local observations
were made:

    go version
    zsh: command not found: go

    command -v golangci-lint
    no path returned

    git --version
    git version 2.50.1 (Apple Git-155)

The absence of Go and golangci-lint was an observed gate blocker, not implicit
permission to download them. After explicit operator approval, Homebrew
installed Go 1.26.5 and golangci-lint 2.12.2 from public bottles with analytics
and automatic update disabled. The command, bottle checksums, network data
class, and UTC observation are retained in the private operator record.
`scripts/gate-wp00.sh` captures the active `go version`, selected `go env`
values, Git, Make, linter version, and binary build metadata in its local
manifest.

## Commands

With tools already available and the network disabled:

    make fmt-check
    make vet
    make lint
    make test
    make test-arch
    make scan-fixtures
    make build
    make gate-wp00
    make test-dashboard-security
    make test-dashboard-readonly
    make test-dashboard-binary-assets
    make gate-wp09
    make build-snapshot
    make verify-release-artifacts
    make gate-wp10-local-core
    make verify-nightly
    make gate-wp12-synthetic
    make gate-wp13-signed-release
    make gate-release-candidate
    make gate-wp13-clean-user-install
    make gate-wp13-live-claude
    make check-public-launch-readiness  # expected BLOCKED until external evidence exists
    make gate-wp12-rehearsal
    make gate-release-candidate-local-prep
    make gate-wp13-handoff-rehearsal
    make gate-wp13-independent-install-rehearsal

The active GitHub `ci` workflow is deliberately narrower than native release
qualification. It runs on private `main` pushes and pull requests with
`contents: read`, bootstraps only the pinned module graph and
golangci-lint 2.12.2, then switches to the repository's offline
`make verify-change` and five-target cgo-free cross-build. Scheduled, native,
signing, release, and publishing workflows remain disabled.

`make verify-change` composes the per-change subset. `make gate-wp00` repeats
those checks, checks module identity and license inputs, builds with cgo disabled,
executes help/version, verifies there is no Git remote, and records a nonempty
SHA-256 digest.

`make verify-nightly` is the exact disabled nightly-workflow command. It clears
the test cache, runs all eleven invariants, broker kill/restart cases, the 50 MiB
redaction stream, rebuilds the local snapshot needed by the native archive
observation, repeats the macOS native gate, and finishes with zero-egress and
raw/four-Base64 artifact scans. It remains network-disabled and performs no
publication.

`make gate-wp12-synthetic` is the official revised WP-12 gate under D-062. It
binds the exact signed candidate and independent signed-WP11 verdict, then runs
twenty native synthetic allow/ask/deny cycles for sixty anchored decisions.
Real-work dogfood was permanently waived by the product owner, remains
unperformed, and contributes zero hours. The official run passed on
2026-08-13T15:54:43Z; see `docs/dogfood.md` for exact inputs, counts, artifact
digest, and residual-risk language.

`make gate-wp12-rehearsal` is the older ad-hoc exercise. It refuses stable Team
IDs and now reports a legacy-rehearsal verdict; it cannot satisfy revised WP-12.

`make gate-wp13-handoff-rehearsal` composes that zero-hour rehearsal with the
full local WP-13 preparation gate, requires both manifests to bind the same
commit and ad-hoc preview binary, and emits a handoff preview that lists every
official and external requirement as blocked or unperformed. The official
release-candidate gate remains unchanged and fail-closed.

`make gate-wp13-independent-install-rehearsal` copies the exact ad-hoc preview
binary into a private clean-user tree and exercises production hooks for
synthetic allow/ask/deny, verification, an IPv4-loopback dashboard, raw/four-
Base64 scans, and narrowly owned Keychain/state/process cleanup. The ask ticket
is executed by the harness, not approved through live Claude UI, and the maker
runs the test itself; therefore the output is neither a native-user-approval nor
an independent-verifier verdict and records zero qualifying hours. These legacy
rehearsals are not inputs to the official release-candidate gate, which consumes
the revised WP-12 synthetic manifest.

`make gate-release-candidate-local-prep` is the unpublished WP-13 preparation
gate. It requires the already authorized local vulnerability database and a
clean remote-free tree, repeats the full WP-10 tool/artifact gate, race and all
eleven invariants, dashboard and offline hook contracts, six bounded fuzz smoke
targets, zero-egress, and the raw/four-Base64 artifact scan. Its verdict is
explicitly not a release candidate. `make gate-release-candidate` additionally
requires exact stable-signed WP-10/WP-11 evidence, the revised WP-12 synthetic
manifest, and the signed release manifest. It records the permanent real-
dogfood waiver and accepted residual risk in the handoff.

The former Proofmark technical WP-13 gate passed independently on 2026-08-13 at gate-source
commit `eceb4ec7c7361e3efadd130b2f2e6b3a1e0ea1c6`. The verifier used a new
remote-free no-hardlinks clone, began with historical WP-10 and WP-12 artifact
roots absent, repeated the full official gate, and independently observed the
exact signed macOS arm64 clean-user installation. Verdict SHA-256 is
`68029557cee3516d03e7a82edc1051cac4c990dc8d8ac7cea7e0eb893c5bac93`.
Those exact digests do not qualify the renamed PermitMark binary. PermitMark's
exact timestamped candidate was accepted by Apple notarization and subsequently
passed independent notarized-WP11 plus revised synthetic WP-12. Package-specific
independent WP-13 then passed at exact gate/packaging commit
`593c39a0e00332d042342b6fb6aea628c9bc38c5`; verdict SHA-256 is
`27fceed502937dc8c39ebb467bf6d7cebf0ee80d792663df8c492fc0f306a8ad`.
The result remains a private technical candidate only: the source repository is
public, while binary publication, registries, penetration testing, end-to-end
external disclosure operation, Windows signing, and non-arm64 native runs
remain unperformed. Current trademark and closed-contribution decisions are
recorded separately in the launch ledger.

With explicit authenticated-network approval, `make gate-wp13-live-claude`
will pin both a fresh exact Developer ID PermitMark candidate and one reviewed Claude
Code binary. It uses a disposable synthetic project/value, observes production
allow/ask/deny through live Claude, verifies signed evidence and the loopback
dashboard, scans raw and four Base64 forms, and removes only its owned
Keychain/state/process/transcript resources. The 2026-08-13 maker run passed on
Claude Code `2.1.231`; manifest SHA-256 is
`d69cba9be9d0bd8d72ec23757b39bb0a4acae8cb551eb5a78c772ef8d851161e`.
That historical run used the former Proofmark candidate. The separately
approved PermitMark rerun passed on 2026-08-14 against exact candidate SHA-256
`ab5ff78d4e0cb323732773ec2ce1c5ad739ef422dc12e606476a6f0bbe7d8dfc`;
its private manifest SHA-256 is
`bb189ee7f108f72fede80f94d01626af389afd5f638b5ba53e14443eb6bb4765`.
It observed one allow, one UI-approved ask, deny-without-child, sequence 3 with
anchor match, an IPv4-loopback dashboard, five-form zero leakage, and complete
owned Keychain/state/process/transcript cleanup. It remains maker evidence, not
an independent WP-11 or WP-13 verdict.

The WP-09 gate runs with Go module access disabled, starts a real IPv4 loopback
listener, exercises the complete GET/HEAD and write-method rejection matrix,
checks Host/Origin/CSP/no-store behavior, races bounded evidence reads with
writes, scans embedded assets and the binary for remote/mutating markers, and
uses a native macOS harness for Keychain-backed integrity. The native harness
uses `lsof` against the broker PID to require one TCP listener at the selected
`127.0.0.1` port and no other broker TCP socket. Linux and Windows dashboard
behavior remains cross-compile-only until their later native gates.

The WP-10 local-core gate builds five cgo-free targets twice, compares every
archive, checksum, SBOM, provenance statement, and metadata byte for
reproducibility, reconciles SPDX packages to Go build information, verifies
draft package-manager metadata, and runs the available macOS arm64 native
harness. `make gate-wp10-snapshot` is stricter: it also requires the real
GoReleaser and govulncheck tools. Both gates are local and publish nothing.

## License inputs

WP-00 production code imports only the Go standard library. The distributable
license inputs are the unmodified Apache License 2.0 text in `LICENSE`, product
notice in `NOTICE`, and name guidance in `TRADEMARKS.md`. New third-party module
licenses are recorded at the milestone that first introduces each dependency.

WP-02 adds the reviewed BSD 3-Clause text for `mvdan.cc/sh/v3` under
`LICENSES/mvdan-sh.txt` and the mixed MIT/Apache text for
`go.yaml.in/yaml/v3` under `LICENSES/yaml-v3.txt`.

WP-03 adds `github.com/lexfrei/keychain` 1.1.1 and its declared graph:
`github.com/ebitengine/purego` 0.10.1, `github.com/godbus/dbus/v5` 5.2.2,
and the combined module-graph-selected `golang.org/x/sys` 0.47.0. Their reviewed terms
are recorded under `LICENSES/` and attributed in `NOTICE`. Keychain 1.1.1
declares Go 1.26.4; no reviewed published stable tag preserves the former Go
1.25 floor, so the repository language floor is Go 1.26.4.

WP-04 adds the reviewed BSD 3-Clause texts for `modernc.org/sqlite` and
`modernc.org/libc`, plus the exact transitive module/license inventory in
`LICENSES/sqlite-dependency-inventory.md`.
