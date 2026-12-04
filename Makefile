# Dev tools are pinned in a separate module (tools/go.mod) so Dependabot
# can bump them, while their ~100 transitive deps stay out of this
# module's go.mod/go.sum. `go tool` builds and caches them per version.
GO_TOOL := go tool -modfile=tools/go.mod
GOLANGCI_LINT := $(GO_TOOL) golangci-lint
GOVULNCHECK := $(GO_TOOL) govulncheck

.PHONY: build test lint fmt fmt-check vulncheck ci check-tag

build:
	go build -o bin/ten ./cmd/ten

test:
	go test -p 1 ./...

lint:
	$(GOLANGCI_LINT) run

fmt:
	$(GOLANGCI_LINT) fmt

fmt-check:
	$(GOLANGCI_LINT) fmt --diff

vulncheck:
	$(GOVULNCHECK) ./...

ci: build fmt-check lint vulncheck test

# Usage: make check-tag TAG=v0.2.0
check-tag:
	@test -n "$(TAG)" || (echo "usage: make check-tag TAG=vX.Y.Z[-rc.N]" && exit 1)
	go run ./cmd/checktag $(TAG)

