# Dev tools are pinned in a separate module (tools/go.mod) so Dependabot
# can bump them, while their ~100 transitive deps stay out of this
# module's go.mod/go.sum. `go tool` builds and caches them per version.
GO_TOOL := go tool -modfile=tools/go.mod
GOLANGCI_LINT := $(GO_TOOL) golangci-lint
GOVULNCHECK := $(GO_TOOL) govulncheck

# E2E tests live in their own module (test/e2e/go.mod) so testcontainers
# and its ~50 transitive deps stay out of this module's go.mod/go.sum
# (and out of the Nix flake's vendorHash). `./...` here never descends
# into it; the e2e module's targets run with `go -C $(E2E_DIR)`, so
# -modfile is relative to $(E2E_DIR).
E2E_DIR := test/e2e
E2E_GO_TOOL := go -C $(E2E_DIR) tool -modfile=../../tools/go.mod

.PHONY: build test e2e lint fmt fmt-check vulncheck ci check-tag

build:
	go build -o bin/ten ./cmd/ten

test:
	go test ./...

# Requires Docker: each test package builds Dockerfile.test and drives
# the ten binary inside it. -p 1 keeps those builds from running at once.
e2e:
	go -C $(E2E_DIR) test -p 1 ./...

lint:
	$(GOLANGCI_LINT) run
	$(E2E_GO_TOOL) golangci-lint run

# Unlike run, fmt walks the directory tree rather than loading packages,
# so it already covers the e2e module from here.
fmt:
	$(GOLANGCI_LINT) fmt

fmt-check:
	$(GOLANGCI_LINT) fmt --diff

vulncheck:
	$(GOVULNCHECK) ./...
	$(E2E_GO_TOOL) govulncheck ./...

ci: build fmt-check lint vulncheck test e2e

# Usage: make check-tag TAG=v0.2.0
check-tag:
	@test -n "$(TAG)" || (echo "usage: make check-tag TAG=vX.Y.Z[-rc.N]" && exit 1)
	go run ./cmd/checktag $(TAG)

