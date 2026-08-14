SHELL := /bin/sh

GO ?= go
GOFMT ?= gofmt
GOLANGCI_LINT ?= golangci-lint
GO_PACKAGES ?= ./cmd/... ./internal/... ./test/...
INVARIANTS ?= INV-001 INV-002 INV-003 INV-004 INV-005 INV-006 INV-007 INV-008 INV-009 INV-010 INV-011
SCAN_ROOTS ?= dist artifacts/gates/WP-11 artifacts/cache

override export CGO_ENABLED := 0
override export GOTOOLCHAIN := local
override export GOPROXY := off
override export GOSUMDB := off
override export GOFLAGS := -mod=readonly
override export GOENV := off
override export GOTELEMETRY := off
export GOCACHE := $(CURDIR)/artifacts/cache/go-build
export GOMODCACHE ?= $(CURDIR)/artifacts/cache/go-mod
export GOLANGCI_LINT_CACHE := $(CURDIR)/artifacts/cache/golangci-lint
unexport GOEXPERIMENT

.PHONY: fmt-check vet lint test test-arch build generate-fixture scan-fixtures \
	verify-change gate-wp00 test-hook-probe-offline test-hook-contract-offline \
	gate-wp01-live gate-wp02 test-keychain-native gate-wp03 \
	test-evidence test-evidence-race \
	test-evidence-golden test-inv007 fuzz-evidence verify-evidence-cgo-free \
	gate-wp04 test-redaction-50mib gate-wp06 test-broker-kill-matrix \
	test-broker-cross gate-wp05 test-fake-claude-e2e test-invariants \
	gate-wp07-offline gate-wp07-live clean \
	test-cli-golden test-init-idempotent test-init-conflict-and-rollback \
	test-direct-run test-recovery-matrix test-readme-quickstart gate-wp08 \
	clean-test-cache verify-no-egress verify-no-secret-artifacts gate-wp11-independent \
	gate-wp10-signed-candidate test-wp12-ledger gate-wp12-rehearsal gate-wp12-synthetic gate-wp12-dogfood verify-nightly \
	gate-wp10-notarized-candidate \
	gate-wp13-signed-release gate-release-candidate-local-prep gate-wp13-handoff-rehearsal \
	gate-wp13-clean-user-install gate-wp13-independent-install-rehearsal \
	gate-wp13-live-claude gate-release-candidate check-public-launch-readiness test-public-launch-ledger

fmt-check:
	@files="$$(find . -path ./artifacts -prune -o -path ./.git -prune -o -type f -name '*.go' -print | sort | xargs $(GOFMT) -l)"; \
	if test -n "$$files"; then \
		printf '%s\n' "$$files"; \
		printf '%s\n' "gofmt check failed" >&2; \
		exit 1; \
	fi

vet:
	$(GO) vet $(GO_PACKAGES)

lint:
	@command -v $(GOLANGCI_LINT) >/dev/null 2>&1 || { \
		printf '%s\n' "golangci-lint 2.x is required; installation is an authorized bootstrap action" >&2; \
		exit 1; \
	}
	@version="$$($(GOLANGCI_LINT) version 2>&1)"; \
	case "$$version" in \
		*"version 2."*) ;; \
		*) printf '%s\n' "unsupported golangci-lint: $$version" >&2; exit 1 ;; \
	esac
	$(GOLANGCI_LINT) run --config=.golangci.yml ./cmd/... ./internal/... ./test/...

test:
	$(GO) test $(GO_PACKAGES) -count=1

test-arch:
	$(GO) test ./internal/archtest -count=1

build:
	@mkdir -p artifacts/wp00
	$(GO) build -trimpath -o artifacts/wp00/permitmark ./cmd/permitmark

generate-fixture:
	@value="$$(scripts/generate-synthetic-fixture.sh make-target)"; \
	test "$${#value}" -ge 8; \
	printf '%s' "$$value" | shasum -a 256 | awk '{print "synthetic fixture sha256=" $$1}'

scan-fixtures:
	scripts/scan-fixtures.sh

verify-change: fmt-check vet lint test test-arch scan-fixtures test-public-launch-ledger build

gate-wp00:
	scripts/gate-wp00.sh

test-hook-probe-offline:
	$(GO) test ./test/integration/hookprobe -count=1
	scripts/test-hook-probe-offline.sh

test-hook-contract-offline: test-hook-probe-offline
	$(GO) test ./internal/adapter/claudecode -count=1
	@! rg -n --fixed-strings "SYNTHETIC_SENTINEL_FROM_GENERATOR" contracts/claude-code/2.1.228

gate-wp01-live: test-hook-contract-offline
	@test -n "$(CLAUDE_BIN)" || { printf '%s\n' "CLAUDE_BIN is required" >&2; exit 2; }
	scripts/gate-wp01-live.sh "$(CLAUDE_BIN)"

gate-wp02: test-hook-contract-offline
	scripts/gate-wp02.sh

test-keychain-native:
	scripts/test-keychain-native.sh

gate-wp03:
	scripts/gate-wp03.sh

test-evidence:
	$(GO) test ./internal/evidence ./test/consumer -count=1

test-evidence-race:
	$(GO) test -race ./internal/evidence -run 'Test(ConcurrentAppend|IdempotentAppend|AnchorRecovery)' -count=1

test-evidence-golden:
	$(GO) test ./internal/evidence -run 'TestCanonicalV1Golden' -count=1

test-inv007:
	$(GO) test ./internal/evidence -run 'TestINV007TamperDetection' -count=1

fuzz-evidence:
	$(GO) test ./internal/evidence -fuzz=FuzzVerifyEnvelope -fuzztime=30s

verify-evidence-cgo-free:
	scripts/verify-evidence-cgo-free.sh

gate-wp04:
	scripts/gate-wp04.sh

test-redaction-50mib:
	$(GO) test ./internal/redact -run '^TestStreaming50MiB$$' -count=1 -v

gate-wp06:
	scripts/gate-wp06.sh

test-broker-kill-matrix:
	$(GO) test ./internal/execbroker -run '^TestBrokerKillMatrix$$' -count=1 -v
	$(GO) test ./test/integration -run '^TestBroker(AutoStartSingleInstance|DetachedReadiness)$$' -count=1 -v

test-broker-cross:
	scripts/verify-broker-cross.sh

gate-wp05:
	scripts/gate-wp05.sh

test-fake-claude-e2e:
	$(GO) test ./test/integration -run '^TestFakeClaudeE2E$$' -count=1 -v

test-invariants:
	INVARIANTS='$(INVARIANTS)' scripts/test-invariants.sh

gate-wp07-offline:
	scripts/gate-wp07-offline.sh

gate-wp07-live:
	@test -n "$(CLAUDE_BIN)" || { printf '%s\n' "CLAUDE_BIN is required" >&2; exit 2; }
	scripts/gate-wp07-live.sh "$(CLAUDE_BIN)"

test-cli-golden:
	$(GO) test ./internal/app -run '^TestCLI(Golden|Help|Version)' -count=1

test-init-idempotent:
	$(GO) test ./internal/app -run '^TestProjectInstallIsIdempotentAndPreservesUnrelatedContent$$' -count=1

test-init-conflict-and-rollback:
	$(GO) test ./internal/app -run '^TestProjectInstall(RejectsDuplicateAndConflictingHooks|RollsBackFirstWriteWhenSecondFails)$$' -count=1

test-direct-run:
	$(GO) test ./internal/execbroker -run '^TestExecuteClaimedDirectArgumentsAreLiteralAndRedacted$$' -count=1

test-recovery-matrix:
	$(GO) test ./internal/evidence -run '^Test(AnchorRecovery|ReadOnlyPermissionAndCorruptionClassification|VerifyDoesNotRecoverLaggingAnchor)$$' -count=1
	$(GO) test ./internal/execbroker -run '^Test(RuntimeMigratesV1WorkingDirectoryBinding|RestartBetweenIssueAndClaimAndOrphanNeverReclaims)$$' -count=1
	$(GO) test ./test/integration -run '^TestRestartBetweenIssueAndClaim$$' -count=1

test-readme-quickstart:
	scripts/test-readme-quickstart.sh

gate-wp08:
	scripts/gate-wp08.sh

test-dashboard-security:
	$(GO) test ./internal/dashboard -run 'Test(ContractedRoutesAndSecurityHeaders|GETAndHEADOnlyAndBoundedRequest|HostOriginQueryAndTraversalRejection|ProviderErrorsAreBounded|JSONEscapesInjectionAndAssetsUseTextNodes|RealListenerIsIPv4LoopbackAndShutsDown|LockedKeychainAndMalformedDatabaseReadinessAreTyped|ManagerRejectsPortConflict)' -count=1 -v

test-dashboard-readonly:
	$(GO) test ./internal/dashboard -run 'Test(ResponsesCannotContainProviderPrivateFields|ConcurrentReadRequestsRemainBounded)' -count=1 -v
	$(GO) test ./internal/evidence -run 'Test(RecentIsBoundedNewestFirst|ReadOnlyRecentDuringConcurrentWrites)' -count=1 -v
	$(GO) test ./internal/execbroker -run 'TestDashboardStart(ServiceIsExplicitAndTyped|ConflictHasStableRemoteCode)' -count=1 -v

test-dashboard-binary-assets:
	scripts/test-dashboard-binary-assets.sh

gate-wp09:
	scripts/gate-wp09.sh

build-snapshot:
	scripts/build-snapshot.sh dist

verify-release-artifacts:
	scripts/verify-artifact.sh dist

verify-cross-build:
	scripts/verify-cross-build.sh

verify-packaging-metadata:
	scripts/verify-packaging-metadata.sh

verify-workflows:
	scripts/verify-workflows.sh

verify-goreleaser-config:
	scripts/verify-goreleaser-config.sh

verify-release-tools:
	scripts/verify-release-tools.sh

gate-platform-native:
	scripts/gate-platform-native.sh

gate-wp10-signed-candidate:
	scripts/gate-wp10-signed-candidate.sh

gate-wp10-notarized-candidate:
	scripts/gate-wp10-notarized-candidate.sh

gate-wp10-local-core:
	WP10_REQUIRE_RELEASE_TOOLS=0 scripts/gate-wp10-snapshot.sh

gate-wp10-snapshot:
	WP10_REQUIRE_RELEASE_TOOLS=1 scripts/gate-wp10-snapshot.sh

clean-test-cache:
	$(GO) clean -testcache

verify-no-egress:
	scripts/verify-no-egress.sh

verify-no-secret-artifacts:
	scripts/verify-no-secret-artifacts.sh $(SCAN_ROOTS)

gate-wp11-independent:
	scripts/gate-wp11-independent.sh

test-wp12-ledger:
	$(GO) test ./test/dogfoodledger ./test/dogfoodevidence ./test/dogfoodscan -count=1

gate-wp12-rehearsal:
	scripts/gate-wp12-rehearsal.sh

gate-wp12-synthetic:
	scripts/gate-wp12-synthetic.sh

gate-wp12-dogfood:
	scripts/gate-wp12-dogfood.sh

verify-nightly: clean-test-cache test-invariants test-broker-kill-matrix test-redaction-50mib build-snapshot gate-platform-native verify-no-egress
	@permitmark_scan_roots='dist artifacts/gates/WP-10'; \
	if test -d artifacts/cache; then permitmark_scan_roots="$$permitmark_scan_roots artifacts/cache"; fi; \
	$(MAKE) verify-no-secret-artifacts SCAN_ROOTS="$$permitmark_scan_roots"

gate-release-candidate-local-prep:
	scripts/gate-release-candidate-local-prep.sh

gate-wp13-signed-release:
	scripts/gate-wp13-signed-release.sh

gate-wp13-handoff-rehearsal:
	scripts/gate-wp13-handoff-rehearsal.sh

gate-wp13-independent-install-rehearsal:
	scripts/gate-wp13-independent-install-rehearsal.sh

gate-wp13-clean-user-install:
	scripts/gate-wp13-clean-user-install.sh

gate-wp13-live-claude:
	scripts/gate-wp13-live-claude.sh

gate-release-candidate:
	scripts/gate-release-candidate.sh

check-public-launch-readiness:
	scripts/check-public-launch-readiness.sh

test-public-launch-ledger:
	scripts/test-public-launch-ledger.sh

clean:
	$(GO) clean -cache -testcache
