SHELL := /bin/sh

GO ?= go
GOFMT ?= gofmt
GOLANGCI_LINT ?= golangci-lint

export CGO_ENABLED := 0
export GOTOOLCHAIN := local
export GOPROXY := off
export GOFLAGS := -mod=readonly
export GOENV := off
export GOTELEMETRY := off
export GOCACHE := $(CURDIR)/artifacts/cache/go-build
export GOMODCACHE := $(CURDIR)/artifacts/cache/go-mod
export GOLANGCI_LINT_CACHE := $(CURDIR)/artifacts/cache/golangci-lint
unexport GOEXPERIMENT

.PHONY: fmt-check vet lint test test-arch build generate-fixture scan-fixtures \
	verify-change gate-wp00 test-hook-probe-offline test-hook-contract-offline \
	gate-wp01-live gate-wp02 test-keychain-native gate-wp03 clean

fmt-check:
	@files="$$($(GOFMT) -l .)"; \
	if test -n "$$files"; then \
		printf '%s\n' "$$files"; \
		printf '%s\n' "gofmt check failed" >&2; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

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
	$(GOLANGCI_LINT) run --config=.golangci.yml

test:
	$(GO) test ./... -count=1

test-arch:
	$(GO) test ./internal/archtest -count=1

build:
	@mkdir -p artifacts/wp00
	$(GO) build -trimpath -o artifacts/wp00/proofmark ./cmd/proofmark

generate-fixture:
	@value="$$(scripts/generate-synthetic-fixture.sh make-target)"; \
	test "$${#value}" -ge 8; \
	printf '%s' "$$value" | shasum -a 256 | awk '{print "synthetic fixture sha256=" $$1}'

scan-fixtures:
	scripts/scan-fixtures.sh

verify-change: fmt-check vet lint test test-arch scan-fixtures build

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

clean:
	$(GO) clean -cache -testcache
