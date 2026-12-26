# Development tasks of Strictly.
#
# Written for GNU make 3.81, the version macOS ships.

BINARY_NAME=strictly
BUILD_DIR=bin

# golangci-lint must be built with a Go version at least as new as the one in go.mod, so it is
# built from source with the local toolchain instead of relying on whatever is installed.
GOLANGCI_LINT_VERSION=v2.16.0
GOLANGCI_LINT=$(BUILD_DIR)/golangci-lint

.DEFAULT_GOAL := help

.PHONY: help build test test-race vet fmt lint dogfood check install-githooks clean

help: ## List the targets
	@awk -F ':.*## ' '/^[a-zA-Z_-]+:.*## / { printf "  %-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

build: ## Build the static binary into bin/
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/strictly

test: ## Run the tests
	go test ./...

test-race: ## Run the tests with the race detector and coverage
	go test -race -cover ./...

vet: ## Run go vet
	go vet ./...

$(GOLANGCI_LINT):
	GOBIN=$(CURDIR)/$(BUILD_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

fmt: $(GOLANGCI_LINT) ## Rewrite the formatting (gofmt, gofumpt, goimports)
	$(GOLANGCI_LINT) fmt

lint: $(GOLANGCI_LINT) ## Run the lint gate: linters, formatting check and no nolint comments; rewrites nothing
	@status=0; \
	echo "==> lint"; \
	$(GOLANGCI_LINT) run --allow-serial-runners ./... || status=1; \
	echo "==> format check"; \
	$(GOLANGCI_LINT) fmt --diff || status=1; \
	echo "==> nolint check"; \
	if grep -rnE --include='*.go' --exclude-dir=$(BUILD_DIR) --exclude-dir=testdata '//[[:space:]]*nolint' .; then \
		echo "lint: a linter must not be disabled by a comment (see 'The lint gate' in AGENTS.md)" >&2; status=1; \
	fi; \
	if [ $$status -ne 0 ]; then echo "lint: failed (a formatting difference is fixed by 'make fmt')" >&2; fi; \
	exit $$status

dogfood: build ## Audit Strictly with Strictly; it must print APPROVED
	./$(BUILD_DIR)/$(BINARY_NAME) check .

check: vet lint test-race dogfood ## Run everything a change must pass

install-githooks: ## Make git run the hooks of .githooks in this clone
	git config core.hooksPath .githooks

clean: ## Remove bin/ (the binary and the built linter) and coverage output
	rm -rf $(BUILD_DIR) coverage.out
