# Makefile for Ent Template Tutorial
# Targets: setup, generate, run, clean

GO ?= go
ENT_CONFIG = ./ent

.PHONY: all help deps generate doc templates run clean fmt

all: deps generate ## Deps → codegen (default)

help: ## Show available make targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

deps: ## Install and tidy Go modules
	$(GO) mod tidy
	$(GO) mod download

generate: deps ## Run Ent codegen with custom template extension
	cd cmd/generate && $(GO) run .

docs: deps ## Generate Markdown schema docs from Ent schemas
	cd cmd/generate-docs && $(GO) run .

doc: deps ## Print Ent gen type documentation (Graph, Type, Field, Edge)
	go doc entgo.io/ent/entc/gen.Graph
	go doc entgo.io/ent/entc/gen.Type
	go doc entgo.io/ent/entc/gen.Field
	go doc entgo.io/ent/entc/gen.Edge

templates: deps ## Show Ent's default templates directory (hard-coded in entgo/ent)
	@echo "Ent default templates: $$($(GO) env GOMODCACHE)/entgo.io/ent@v0.14.6/entc/gen/template"
	@ls "$$($(GO) env GOMODCACHE)/entgo.io/ent@v0.14.6/entc/gen/template"

build: deps ## Build all packages (verifies generated code compiles)
	$(GO) build ./...

run: generate ## Build and run the tutorial demo (requires complete generated code)
	$(GO) run ./cmd/demo

fmt: ## Format Go source
	$(GO) fmt ./...

clean: ## Remove generated Ent code (keeps schema/ and extension/)
	@find ent -type f \
		! -path 'ent/schema/*' \
		! -path 'ent/extension/*' \
		-delete 2>/dev/null || true
	@find ent -type d -empty -delete 2>/dev/null || true
	@echo "Generated code removed. Run 'make generate' to restore."
