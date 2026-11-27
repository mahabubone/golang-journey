# Developer entry points for this multi-module learning repo.
GO      ?= go
MODULES := $(shell find . -name go.mod -not -path './.git/*' -exec dirname {} \; | sort)
GOFILES := $(shell find . -name '*.go' -not -path './.git/*')
TOPIC   ?= 01-hello-world
NAME    ?=

.PHONY: help fmt fmt-check vet build test tidy sync lint run new-topic ci

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-12s %s\n", $$1, $$2}'

fmt: ## Format every module
	@for m in $(MODULES); do echo "==> fmt $$m"; (cd $$m && $(GO) fmt ./...) || exit 1; done

fmt-check: ## Fail if any Go file needs formatting
	@if [ -n "$(GOFILES)" ]; then \
		unformatted="$$(gofmt -l $(GOFILES))"; \
		if [ -n "$$unformatted" ]; then \
			echo "Unformatted files:"; echo "$$unformatted"; exit 1; \
		fi; \
	fi
	@echo "All Go files are formatted."

vet: ## Run go vet in every module
	@for m in $(MODULES); do echo "==> vet $$m"; (cd $$m && $(GO) vet ./...) || exit 1; done

build: ## Build every module (binaries go to a temp dir, never the repo)
	@out=$$(mktemp -d); \
	trap 'rm -rf "$$out"' EXIT; \
	for m in $(MODULES); do echo "==> build $$m"; (cd $$m && $(GO) build -o "$$out" ./...) || exit 1; done

test: ## Test every module
	@for m in $(MODULES); do echo "==> test $$m"; (cd $$m && $(GO) test ./...) || exit 1; done

tidy: ## Tidy every module's dependencies
	@for m in $(MODULES); do echo "==> tidy $$m"; (cd $$m && $(GO) mod tidy) || exit 1; done

sync: ## Sync the Go workspace
	$(GO) work sync

lint: ## Lint every module (needs golangci-lint v2 installed)
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not found; see README"; exit 1; }
	@for m in $(MODULES); do echo "==> lint $$m"; (cd $$m && golangci-lint run ./...) || exit 1; done

run: ## Run one topic: make run TOPIC=01-hello-world
	cd $(TOPIC) && $(GO) run .

new-topic: ## Scaffold the next numbered topic: make new-topic NAME=topic
	@test -n "$(NAME)" || { echo "Usage: make new-topic NAME=topic-name"; exit 1; }
	@last=$$(find . -maxdepth 1 -type d -name '[0-9][0-9]-*' | sed 's|.*/||; s/-.*//' | sort -n | tail -1); \
	n=$$(printf '%02d' $$(($${last:-0} + 1))); \
	d="$$n-$(NAME)"; \
	test ! -e "$$d" || { echo "$$d already exists"; exit 1; }; \
	mkdir -p "$$d"; \
	printf 'module github.com/mahabubone/golang-journey/%s\n\ngo 1.22\n' "$$d" > "$$d/go.mod"; \
	printf 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("TODO: implement me")\n}\n' > "$$d/main.go"; \
	$(GO) work use "./$$d"; \
	echo "Created $$d and added it to go.work"

ci: fmt-check vet build test ## Run the same checks as CI (except lint)
