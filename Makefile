# Developer task runner. Run `make` (or `make help`) to
# list the available targets.

.DEFAULT_GOAL := help

BINARY := metatags

# Canonical environment, loaded for every target.
# A missing .env file is not an error.
ifneq (,$(wildcard .env))
include .env
export
endif

# Local overrides, loaded only for dev/test targets so that
# deploy/release targets see the canonical .env values only.
DEV_TARGETS := dev run test check
GOALS := $(or $(MAKECMDGOALS),$(.DEFAULT_GOAL))
ifneq (,$(filter $(DEV_TARGETS),$(GOALS)))
ifneq (,$(wildcard .env.local))
include .env.local
export
endif
endif

##@ Develop

.PHONY: dev
dev: ## Run the app locally with hot reload (Air)
	@trap 'kill 0' EXIT INT TERM; \
		go tool air & \
		wait

.PHONY: run
run: ## Run the app once, without hot reload
	go run .

##@ Quality

.PHONY: test
test: ## Run the test suite
	go test ./...

.PHONY: vet
vet: ## Run go vet static analysis
	go vet ./...

.PHONY: lint
lint: ## Run golangci-lint (requires golangci-lint)
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format the code
	gofmt -w .

.PHONY: check
check: vet lint test ## Run vet, lint, and tests

##@ Build

.PHONY: build
build: ## Build the production binary
	go build -o $(BINARY) .

.PHONY: tidy
tidy: ## Tidy and verify module dependencies
	go mod tidy
	go mod verify

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BINARY) tmp/

##@ Helpers

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n"} \
		/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(firstword $(MAKEFILE_LIST))
