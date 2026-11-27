# Developer entry points for this multi-module learning repo.
GO      ?= go
NPM     ?= npm
SITE    := site
MODULES := $(shell find . -name go.mod -not -path './.git/*' -not -path './$(SITE)/*' -exec dirname {} \; | sort)
GOFILES := $(shell find . -name '*.go' -not -path './.git/*' -not -path './$(SITE)/*')
TOPIC   ?= 01-hello-world
NAME    ?=

.PHONY: help fmt fmt-check vet build test tidy sync lint run new-topic site-install site-dev site-build site-preview site-check ci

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

new-topic: ## Scaffold the next numbered topic + guide stub: make new-topic NAME=topic
	@test -n "$(NAME)" || { echo "Usage: make new-topic NAME=topic-name"; exit 1; }
	@set -e; \
	last=$$(find . -maxdepth 1 -type d -name '[0-9][0-9]-*' | sed 's|.*/||; s/-.*//' | sort -n | tail -1); \
	lastn=$$(printf '%s' "$$last" | sed 's/^0*//'); \
	n=$$(printf '%02d' $$(($${lastn:-0} + 1))); \
	ord=$$(printf '%s' "$$n" | sed 's/^0*//'); \
	d="$$n-$(NAME)"; \
	label=$$(printf '%s' "$(NAME)" | sed 's/-/ /g' | awk '{for (i=1; i<=NF; i++) $$i=toupper(substr($$i,1,1)) substr($$i,2); print}'); \
	test ! -e "$$d" || { echo "$$d already exists"; exit 1; }; \
	test ! -e "$(SITE)/src/content/topics/en/$$d.md" || { echo "English guide for $$d exists"; exit 1; }; \
	test ! -e "$(SITE)/src/content/topics/bn/$$d.md" || { echo "Bangla guide for $$d exists"; exit 1; }; \
	mkdir -p "$$d"; \
	printf 'module github.com/mahabubone/golang-journey/%s\n\ngo 1.22\n' "$$d" > "$$d/go.mod"; \
	printf 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("TODO: implement me")\n}\n' > "$$d/main.go"; \
	printf -- '---\ntitle: "%s"\ndescription: "TODO: one-line summary of this topic."\norder: %d\nlevel: beginner\ntags: []\nmodule: "%s"\noutcomes: []\n---\n\nTODO: one paragraph on why this topic matters.\n\n## Learn\n\nTODO: ordered list of new ideas with links.\n\n## Understand\n\nTODO: walk through the code.\n\n## Practice\n\nTODO: numbered exercises.\n\n## Checkpoint\n\n- [ ] TODO\n\n## Go further\n\nTODO: links.\n' "$$label" "$$ord" "$$d" > "$(SITE)/src/content/topics/en/$$d.md"; \
	printf -- '---\ntitle: "TODO: বাংলা শিরোনাম"\ndescription: "TODO: এক বাক্যে বিষয়টি ব্যাখ্যা করুন।"\norder: %d\nlevel: beginner\ntags: []\nmodule: "%s"\noutcomes: []\n---\n\nTODO: কেন এই টপিকটি গুরুত্বপূর্ণ তা এক অনুচ্ছেদে লিখুন।\n\n## Learn\n\nTODO: নতুন ধারণার তালিকা ও লিংক।\n\n## Understand\n\nTODO: কোড ধাপে ধাপে ব্যাখ্যা করুন।\n\n## Practice\n\nTODO: ক্রম অনুযায়ী অনুশীলন।\n\n## Checkpoint\n\n- [ ] TODO\n\n## Go further\n\nTODO: লিংক।\n' "$$ord" "$$d" > "$(SITE)/src/content/topics/bn/$$d.md"; \
	$(GO) work use "./$$d"; \
	echo "Created $$d, added it to go.work, and wrote English + Bangla guide stubs"

site-install: ## Install site dependencies
	cd $(SITE) && $(NPM) install

site-dev: ## Run the site locally (http://localhost:4321/golang-journey/)
	cd $(SITE) && $(NPM) run dev

site-build: ## Build the static site into site/dist
	cd $(SITE) && $(NPM) run build

site-preview: ## Preview the built site
	cd $(SITE) && $(NPM) run preview

site-check: ## Validate site types and content
	cd $(SITE) && $(NPM) run check

ci: fmt-check vet build test ## Run the same checks as CI (except lint)
