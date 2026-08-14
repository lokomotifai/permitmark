# GitHub CodeQL triage

GitHub CodeQL default setup completed successfully for Go and GitHub Actions at
source commit `09517bf74205994b5fe1373778cb99ecefdd67c2`. Run
`31804284725` used the extended query suite and the `remote_and_local` threat
model. Its initial result contained 75 open alerts. Each result flow was
reviewed before dismissal; dismissal is an audit classification, not a claim
that code was changed.

## Production classifications

- One `go/reflected-xss` alert in `internal/dashboard/server.go` was a false
  positive. The response bytes come only from compile-time `embed.FS` assets.
  The handler maps the exact allowlist `/`, `/app.css`, and `/app.js` to fixed
  content types; request-derived or runtime-generated content does not reach
  the response sink. CSP and `nosniff` are also set.
- Three `go/path-injection` alerts in `internal/app/project.go` cover the local
  CLI's intentional operation on a user-selected project/home root. The root is
  absolute and clean, targets are fixed PermitMark/Claude filenames, and
  metadata, symlink, and type checks guard mutation. A malicious same-user or
  root process is outside the documented local threat boundary.
- Forty-seven `go/path-injection` alerts cover state, evidence, broker, IPC,
  platform, and Keychain adapters. Their source is an OS-standard home/config
  root that is validated as absolute and clean before fixed PermitMark suffixes
  are appended. Filesystem, database, and IPC adapters reject unsafe symlinks
  and types and enforce owner/mode constraints. No network- or request-controlled
  path reaches these operations.

These 51 production alerts were dismissed as `false positive` with the relevant
reason recorded on each GitHub alert. If any path source, allowlist, root
validation, ownership check, symlink policy, or threat-model boundary changes,
the affected dismissals must be reopened and reviewed.

## Test-only classifications

Nineteen `go/path-injection` and five `go/log-injection` alerts were confined to
`test/consumer` and integration-gate helper binaries. They process synthetic
test paths or log text and are not included in the PermitMark release binary.
All 24 were dismissed as `used in tests`, with that scope recorded on each
alert.

At `2026-08-14T13:35:43Z`, GitHub reported 51 false-positive dismissals, 24
test-only dismissals, zero open CodeQL alerts, zero open secret-scanning alerts,
and zero open Dependabot alerts. The CodeQL setup and these counts are bound by
the public-repository evidence in
`packaging/public-launch-status.json`.
