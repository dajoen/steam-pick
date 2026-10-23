.PHONY: all build test lint clean run release-dry

BINARY_NAME=steam-pick
BUILD_DIR=bin

# Use mise's pinned versions when a tool isn't already on PATH (e.g. a plain
# shell that hasn't run `mise activate`). Falls back to the plain command
# when mise isn't installed, which is the case in the devcontainer.
resolve = $(if $(shell command -v $(1) 2>/dev/null),$(1),$(if $(shell command -v mise 2>/dev/null),mise exec -- $(1),$(1)))

GO := $(call resolve,go)
GOLANGCI_LINT := $(call resolve,golangci-lint)
PRECOMMIT := $(call resolve,pre-commit)

# Silence harmless -Wdiscarded-qualifiers warnings from the vendored SQLite C
# amalgamation inside mattn/go-sqlite3; they're not our code and not a bug.
export CGO_CFLAGS := -Wno-discarded-qualifiers

all: lint test build

build:
	mkdir -p $(BUILD_DIR)
	$(GO) build -ldflags="-X 'github.com/dajoen/steam-pick/internal/version.Version=$$(git describe --tags --always --dirty)' -X 'github.com/dajoen/steam-pick/internal/version.Commit=$$(git rev-parse HEAD)' -X 'github.com/dajoen/steam-pick/internal/version.Date=$$(date -u +%Y-%m-%dT%H:%M:%SZ)'" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/steam-pick

test:
	$(GO) test -v -race -cover ./...

lint:
	$(GOLANGCI_LINT) run

clean:
	rm -rf $(BUILD_DIR)
	rm -rf dist

hooks:
	$(PRECOMMIT) install

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

release-dry:
	goreleaser release --snapshot --clean
