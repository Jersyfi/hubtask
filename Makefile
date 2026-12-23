# Every CI gate is a make target: the pipeline invokes nothing but make.
# This keeps each gate reproducible locally (see ADR-0022, docs/architecture/ci-cd.md).

SHELL       := /bin/bash
MODULE      := $(shell head -1 go.mod | cut -d' ' -f2)
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.0.0-dev")
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE  ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS     := -s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.buildDate=$(BUILD_DATE)
GO          ?= go
# The executable suffix of the platform being built for. `go env` knows it; a hand-rolled check
# for Windows would be a second place to be wrong about it.
GOEXE       := $(shell $(GO) env GOEXE)
# The container engine. Podman is a supported runtime and takes the same arguments; the matrix job
# sets both this and HUBTASK_COMPOSE (docs/architecture/support-matrix.md).
DOCKER      ?= docker
TOOLS_DIR   := .tools
IMAGE       ?= ghcr.io/jersyfi/hubtask

# Every tool is pinned. An unpinned tool version turns a gate into a moving target and is a
# supply chain decision made by whoever runs make (ADR-0015).
GOLANGCI_LINT_VERSION := v2.14.0
OAPI_CODEGEN_VERSION  := v2.8.0
SQLC_VERSION          := v1.31.1
GOOSE_VERSION         := v3.27.3
GOVULNCHECK_VERSION   := v1.7.0
ACTIONLINT_VERSION    := v1.7.7
# pnpm is pinned in package.json (`packageManager`) and installed into .tools by corepack, so the
# workspace and the Makefile cannot disagree about the version. `PNPM` resolves to whichever comes
# first: a .tools install for the repeatable case, the one on PATH for the convenient one.
PNPM        ?= $(shell test -x $(TOOLS_DIR)/pnpm && echo $(PWD)/$(TOOLS_DIR)/pnpm || command -v pnpm)
# helm is installed the same way as every other tool - through the module proxy, with the Go
# checksum database vouching for it. A tarball from a release page would be a second trust
# anchor for no reason (ADR-0015).
HELM_VERSION          := v3.16.4
GO_LICENSES_VERSION   := v1.6.0
# oasdiff compares the contract with the last release (gate-api-compat). Installed like the others,
# through the module proxy with the checksum database vouching for it; a development tool that never
# ships in the product.
OASDIFF_VERSION       := v1.33.0
# deadcode lists the functions no binary reaches (`make deadcode`, ci-cd.md §11). The Go team's
# own tool, installed like the others; it feeds a report and never a gate. v0.53.0 does not load
# the standard library of Go 1.27.4 ("requires go1.26 or later"), so the pin is the release before.
DEADCODE_VERSION      := v0.52.0
# promtool cannot be installed with `go install`: the Prometheus module carries replace
# directives, which the tool refuses. So it comes as the project's own release archive, pinned by
# version *and* by checksum - a download without one is a supply chain decision made by whoever
# happens to be on the network (ADR-0015).
PROMTOOL_VERSION      := 3.6.0
PROMTOOL_SHA256_darwin_arm64 := ad132f6b1651a2bdaa8464fb122898747ac406defc03e33a118afddd23138b65
PROMTOOL_SHA256_linux_amd64  := 2002ef4a55a64161affccd2786c7081d4e3b3a8d08786a98b3bb110971414916
PROMTOOL_SHA256_linux_arm64  := f7e66b9d47e86988fe8e7cb5a5b326cab6c56f5a74ba7133b899ef1daedaf633
# The chart declares kubeVersion >= 1.28. helm renders against a much older version unless it is
# told otherwise, so the gate says which cluster it is rendering for.
KUBE_VERSION          := 1.30.0
# The CloudNativePG operator gate-pitr installs, pinned by version *and* by checksum for the same
# reason promtool is: a manifest fetched without one is a supply chain decision made by whoever
# happens to be on the network (ADR-0015). It is applied to a throwaway kind cluster and never to
# anything this project runs - production's operator is the platform's.
CNPG_VERSION          := 1.30.0
CNPG_SHA256           := f8bede43fe4ee0d478c2355b204a36876b2ae4faac60f2a9452280b293da3b88

export CGO_ENABLED := 0

.DEFAULT_GOAL := help

## help: List the available targets
.PHONY: help
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | awk -F':' '{printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ------------------------------------------------------------------- Utilities

# go_test runs the tests of a package set - but only once that set exists. A gate for an empty
# directory must say so rather than fail, and must start biting the moment the first package
# appears.
# $(1) = build tags, $(2) = package patterns, $(3) = extra go test flags
define go_test
	@pkgs="$$($(GO) list -tags='$(1)' $(2) 2>/dev/null)"; \
	if [ -z "$$pkgs" ]; then \
		echo "skipped: no packages under $(2) yet"; \
	else \
		set -x; $(GO) test -tags='$(1)' $(3) $$pkgs; \
	fi
endef

# require_tool fails loudly instead of quietly skipping: a gate that silently does nothing is
# worse than no gate at all.
define require_tool
	@test -x $(TOOLS_DIR)/$(1) || { echo "$(1) is missing - run 'make tools'"; exit 1; }
endef

# ---------------------------------------------------------------- Development

# The pins of `make tools`, by the name of the binary each one leaves in .tools and in the order
# the recipe installs them. Adding a tool means adding it here too - this is the list that says
# what a complete `.tools` is (ADR-0062).
TOOLS_PINS  := golangci-lint@$(GOLANGCI_LINT_VERSION) oapi-codegen@$(OAPI_CODEGEN_VERSION) \
	sqlc@$(SQLC_VERSION) goose@$(GOOSE_VERSION) govulncheck@$(GOVULNCHECK_VERSION) \
	actionlint@$(ACTIONLINT_VERSION) helm@$(HELM_VERSION) go-licenses@$(GO_LICENSES_VERSION) \
	promtool@$(PROMTOOL_VERSION) oasdiff@$(OASDIFF_VERSION) deadcode@$(DEADCODE_VERSION)
# What the stamp records: the pins, and the Go that compiled them. Ten of the eleven are built
# from source, so a moved toolchain is as much a reason to install again as a moved pin - and a
# directory restored from a cache says nothing about which Go built it.
TOOLS_IDENTITY := $(shell $(GO) env GOVERSION) $(TOOLS_PINS)
TOOLS_STAMP := $(TOOLS_DIR)/.installed

## tools: Install the development tools into .tools
.PHONY: tools
tools:
	@mkdir -p $(TOOLS_DIR)
	@rm -f $(TOOLS_STAMP)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/rhysd/actionlint/cmd/actionlint@$(ACTIONLINT_VERSION)
	@$(MAKE) --no-print-directory tools-helm
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/google/go-licenses@$(GO_LICENSES_VERSION)
	@$(MAKE) --no-print-directory tools-promtool
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/oasdiff/oasdiff@$(OASDIFF_VERSION)
	@$(MAKE) --no-print-directory tools-deadcode
	@printf '%s\n' "$(TOOLS_IDENTITY)" > $(TOOLS_STAMP)
	@echo "tools: $(TOOLS_DIR) holds the pinned set"

## tools-ensure: Install the tools unless .tools already holds exactly the pinned set
# What a restored cache is handed to (ADR-0062). The stamp is the whole check: it is written only
# by `make tools`, and only after every install in it has succeeded, so a directory whose stamp
# matches the pins today was built from those pins by a run that finished. Anything else - no
# stamp, an older set of pins, a binary that went missing - is a full install, which is the answer
# that is never wrong.
#
# It is deliberately not what a contributor is told to run. `make tools` installs; this decides
# whether it has to, and the only caller that needs the difference is a job with a cache in front
# of it.
.PHONY: tools-ensure
tools-ensure:
	@if [ ! -f "$(TOOLS_STAMP)" ] || [ "$$(cat $(TOOLS_STAMP))" != "$(TOOLS_IDENTITY)" ]; then \
		echo "tools: $(TOOLS_DIR) does not hold the pinned set - installing"; \
		$(MAKE) --no-print-directory tools; \
		exit $$?; \
	fi; \
	for pin in $(TOOLS_PINS); do \
		tool="$${pin%%@*}"; \
		if [ ! -x "$(TOOLS_DIR)/$$tool" ]; then \
			echo "tools: $$tool is missing from $(TOOLS_DIR) - installing"; \
			$(MAKE) --no-print-directory tools; \
			exit $$?; \
		fi; \
	done; \
	echo "tools: $(TOOLS_DIR) already holds the pinned set"

## tools-licenses: Install only go-licenses
# The narrow counterpart to `make tools`, for the one job that runs unconditionally.
#
# gate-licenses needs one tool and takes about twenty seconds; `make tools` installs ten and
# takes over three minutes. On a documentation-only pull request that was the whole run - three
# minutes of installing a Helm binary and a linter to answer a question about licences. The point
# of filtering the pipeline by what changed is lost if the jobs that always run are the slow ones.
.PHONY: tools-licenses
tools-licenses:
	@mkdir -p $(TOOLS_DIR)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install github.com/google/go-licenses@$(GO_LICENSES_VERSION)

## tools-deadcode: deadcode on its own, for the weekly flow report
# The report's job needs this one tool and none of the others (as tools-helm, tools-licenses).
.PHONY: tools-deadcode
tools-deadcode:
	@mkdir -p $(TOOLS_DIR)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install golang.org/x/tools/cmd/deadcode@$(DEADCODE_VERSION)

## tools-node: Install pnpm into .tools (only needed to work on apps/ or packages/)
# Deliberately not a dependency of `make tools`. A backend-only contributor never needs a
# JavaScript toolchain, and a `make tools` that fails without Node would say otherwise
# (ADR-0027).
.PHONY: tools-node
tools-node:
	@mkdir -p $(TOOLS_DIR)
	@command -v corepack >/dev/null || { echo "corepack is missing - install Node.js $$(cat .nvmrc)"; exit 1; }
	@version=$$(sed -n 's/.*"packageManager": "pnpm@\([^"]*\)".*/\1/p' package.json); \
		echo "corepack prepare pnpm@$$version"; \
		corepack prepare pnpm@$$version --activate >/dev/null; \
		corepack enable pnpm --install-directory $(PWD)/$(TOOLS_DIR)
	@$(TOOLS_DIR)/pnpm --version

## tools-helm: helm on its own, for a job that deploys rather than builds
# The deploy workflow needs one of these tools and none of the others. Installing the linter and
# the code generators to run `helm upgrade` would put minutes onto every push to main.
.PHONY: tools-helm
tools-helm:
	@mkdir -p $(TOOLS_DIR)
	GOBIN=$(PWD)/$(TOOLS_DIR) $(GO) install helm.sh/helm/v3/cmd/helm@$(HELM_VERSION)

# promtool, verified against the checksum above before anything is unpacked. Separated from the
# `go install` block only because its acquisition differs, not its status: it is as pinned as the
# rest.
.PHONY: tools-promtool
tools-promtool:
	@mkdir -p $(TOOLS_DIR)
	@# The version is compared, not just the presence of the file. "it is already there" was the
	@# whole condition, so moving the pin left the old binary in place - latent while every run
	@# started from an empty .tools, and reachable the moment one is restored from a cache
	@# (ADR-0062). `promtool --version` answers `promtool, version 3.6.0 (branch: …)`.
	@if [ -x "$(TOOLS_DIR)/promtool" ] && \
		$(TOOLS_DIR)/promtool --version 2>&1 | grep -q "version $(PROMTOOL_VERSION)"; then exit 0; fi; \
	os="$$(uname -s | tr '[:upper:]' '[:lower:]')"; \
	arch="$$(uname -m)"; \
	case "$$arch" in x86_64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; esac; \
	expected="$$($(MAKE) --no-print-directory -s print-promtool-sha OS=$$os ARCH=$$arch)"; \
	if [ -z "$$expected" ]; then \
		echo "no pinned promtool checksum for $$os/$$arch - add one to the Makefile"; exit 1; \
	fi; \
	work="$$(mktemp -d)"; \
	archive="$$work/promtool.tar.gz"; \
	url="https://github.com/prometheus/prometheus/releases/download/v$(PROMTOOL_VERSION)/prometheus-$(PROMTOOL_VERSION).$$os-$$arch.tar.gz"; \
	echo "downloading promtool $(PROMTOOL_VERSION) for $$os/$$arch"; \
	curl -fsSL "$$url" -o "$$archive"; \
	actual="$$(shasum -a 256 "$$archive" | cut -d' ' -f1)"; \
	if [ "$$actual" != "$$expected" ]; then \
		echo "promtool checksum mismatch: expected $$expected, got $$actual"; exit 1; \
	fi; \
	tar -xzf "$$archive" -C "$$work"; \
	cp "$$work/prometheus-$(PROMTOOL_VERSION).$$os-$$arch/promtool" $(TOOLS_DIR)/promtool; \
	chmod +x $(TOOLS_DIR)/promtool; \
	rm -rf "$$work"

# print-promtool-sha exists so the recipe above can look a checksum up by platform; make cannot
# index a variable by a shell value any other way.
.PHONY: print-promtool-sha
print-promtool-sha:
	@echo "$(PROMTOOL_SHA256_$(OS)_$(ARCH))"

## fmt: Format the source
.PHONY: fmt
fmt:
	$(GO) fmt ./...
	@test -x $(TOOLS_DIR)/golangci-lint && $(TOOLS_DIR)/golangci-lint fmt ./... || true

## generate: Generate code from openapi.yaml and db/queries
# The specification is the source, the code is the result (ADR-0004, rule 11). Running
# this target must never be a judgement call, which is why gate-quick runs it and fails on a diff.
.PHONY: generate
generate:
	$(GO) generate ./...
	$(call require_tool,oapi-codegen)
	$(TOOLS_DIR)/oapi-codegen --config api/oapi-codegen.yaml api/openapi.yaml
	$(call require_tool,sqlc)
	$(TOOLS_DIR)/sqlc -f db/sqlc.yaml generate
	@# The same document as JSON, for the renderers and generators that ship no YAML parser
	@# - the website's reference and the SDK generators read it, and it is committed so
	@# that a Node lane without Go can build against it (project-structure.md §6).
	$(GO) run ./tools/openapijson api/openapi.yaml api/openapi.json
	@# The deprecated request fields, announced by the REST adapter (versioning-release.md §5).
	$(GO) run ./tools/deprecations api/openapi.yaml presentation/rest/Deprecations.gen.go
	@# hubctl's commands (x-hubtask-cli) and the REST adapter's generated mapping
	@# (x-hubtask-rest), from the contract and the generated router (F-7).
	$(GO) run ./tools/doors api/openapi.yaml presentation/openapi/Api.gen.go cmd/hubctl/Doors.gen.go presentation/rest/Doors.gen.go
	@# The settings catalogue, which the web app's tests hold to a screen per setting (model.md §4),
	@# and the documentation's who-configures-what matrix drawn from it.
	$(GO) run ./tools/settingscatalogue apps/webapp/src/lib/settings/catalogue.gen.json docs/reference/settings-matrix.md
	@$(MAKE) --no-print-directory sdk-go
	@$(MAKE) --no-print-directory sdk

## sdk-go: Regenerate the Go SDK from api/openapi.yaml (ADR-0057)
.PHONY: sdk-go
sdk-go:
	$(call require_tool,oapi-codegen)
	$(TOOLS_DIR)/oapi-codegen --config sdk/go/oapi-codegen.yaml api/openapi.yaml

## sdk: Regenerate the TypeScript and the Python SDK from api/openapi.yaml (ADR-0057)
# Both committed: the TypeScript client into sdk/typescript/src as a generated file, the Python
# package under sdk/python. Neither needs Node or Python to be generated, which is what keeps
# `make generate` a Go-only step (project-structure.md §2.1). The types the TypeScript client is
# written against are the package's own build (`pnpm --filter @hubtask/sdk-typescript build`).
.PHONY: sdk
sdk:
	$(GO) run ./tools/sdkgen api/openapi.yaml sdk/typescript/src/client.gen.ts sdk/python/hubtask

## tokens: Regenerate the design tokens (CSS, TypeScript, the Go label token names and hues)
# Separate from `make generate` on purpose: that target must keep working without Node.js, and a
# go:generate directive here would put a JavaScript toolchain in the path of `make gate-quick`
# (ADR-0029). The Go half of the output is committed, so CI regenerates and fails on a diff.
.PHONY: tokens
tokens:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter @hubtask/design-system build

## icons: Regenerate the declared subset of the icon set from lucide-static
# Separate from `make tokens` for the reason `tokens` is separate from `generate`: it reads a
# devDependency that `make tools` does not install, and the output is committed so that neither
# `go build ./...` nor a checkout without Node ever needs it (ADR-0040). Only a change to the
# declared list in packages/design-system/build/icons.js needs this.
.PHONY: icons
icons:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter @hubtask/design-system icons

## workbench: Start the design system's component workbench on http://localhost:5174
# A development tool, never a product artefact: it is not part of `pnpm -r build`, nothing of it
# reaches the embedded bundle, and the binary that carries that bundle is unchanged by it
# (ADR-0037, ADR-0028). It lives here for the same reason `tokens` does - pnpm is installed into
# .tools by `make tools-node` and is not on anybody's PATH, so `pnpm --filter ...` is a command
# that does not work in a fresh checkout.
.PHONY: workbench
workbench:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter @hubtask/design-system workbench

## demo: Make a demo workspace with content in every product (DEMO_SLUG=demo, DEMO_API=..., or DEMO_WORKSPACE=<short>)
# A walk's data, through the product's REST operations. With DEMO_WORKSPACE it fills that existing
# workspace with the showcase as hubctl's signed-in person (`hubctl workspace demo`), every object
# marked as sample content, again without doubling and removable in one act
# (DEMO_REMOVE=1). Without it, scripts/seed-demo.sh provisions a new workspace with its people
# and runs the same showcase as its owner, the other people writing their own words
# (HUBTASK_ADMIN_TOKEN, HUBTASK_DEMO_PASSWORD, a multi-workspace installation), so a second run
# takes another DEMO_SLUG; DEMO_EMPTY=1 makes an empty one instead.
DEMO_SLUG ?= demo
DEMO_API ?= http://localhost:8080
DEMO_EMPTY ?=
DEMO_WORKSPACE ?=
DEMO_REMOVE ?=
## demo-ladders: Make a workspace per ladder and an empty one on the `make dev` stack (DEMO_LADDERS_API=...)
# The sequence on a fresh database: `HUBTASK_DEMO_PASSWORD=... make dev`, then
# `HUBTASK_DEMO_PASSWORD=... make demo-ladders`. It makes the workspaces scrum, scaled, portfolio,
# classic and empty (scripts/seed-demo.sh --ladders) beside make dev's own: the operator of `make dev`
# signs in with the same password and mints the control plane's token, unless
# HUBTASK_ADMIN_TOKEN names one. Sign in as owner@<slug>.example.org at
# http://<slug>.localhost:15173/.
DEMO_LADDERS_API ?= http://localhost:$(or $(HUBTASK_DEV_API_PORT),18080)
.PHONY: demo-ladders
demo-ladders:
	scripts/seed-demo.sh --api $(DEMO_LADDERS_API) --ladders

.PHONY: demo
demo:
ifneq ($(DEMO_WORKSPACE),)
	go run ./cmd/hubctl workspace demo --workspace $(DEMO_WORKSPACE) $(if $(DEMO_REMOVE),--remove)
else
	scripts/seed-demo.sh --api $(DEMO_API) --slug $(DEMO_SLUG) $(if $(DEMO_EMPTY),--empty)
endif

## workbench-build: Build the workbench into packages/design-system/dist/workbench
# What workbench.hubtask.eu serves (ADR-0038). Still not part of `pnpm -r build`: a surface that
# is published is not thereby a product artefact, and none of ADR-0037's three exclusions moves -
# the embedded bundle and the binary are untouched by this.
.PHONY: workbench-build
workbench-build:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter @hubtask/design-system workbench:build
	@echo "packages/design-system/dist/workbench is ready to deploy"

## website: Build the project website into apps/website/dist
# It is not embedded into the binary and never will be: it has no API contract with the server and
# no reason to be in it (ADR-0028). This produces a directory of static files; where that directory
# is deployed is not decided here.
#
# `<package>...` is "this package and everything it consumes", in dependency order. A list
# written out here - design system, then website - misses the day the site gains a build-time
# import such as `@hubtask/api-client`, whose `dist/` is a build output nothing here would
# build. It would pass on a developer's machine, where
# an earlier `pnpm -r build` had left that directory behind, and failed in every fresh checkout,
# which is every run of the Website workflow. A list that has to be maintained by hand to stay
# true is a list that goes stale; package.json already knows the answer, so pnpm is asked for it.
.PHONY: website
website:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter "@hubtask/website..." build
	@echo "apps/website/dist is ready to deploy"

## csaf: Write the CSAF 2.0 advisories of security/advisories/ into CSAF_OUT (none, nothing)
# security.md §14.2; the release attaches the result and the website publishes it.
CSAF_OUT ?= dist/csaf
.PHONY: csaf
csaf:
	$(GO) run ./tools/csaf security/advisories $(CSAF_OUT)

## api-client: Regenerate the TypeScript API client from api/openapi.yaml
# The same source as the Go server types above (ADR-0004): the specification is changed first, and
# both sides are regenerated from it in the same pull request.
.PHONY: api-client
api-client:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter @hubtask/api-client build

## build: Build the server, the migrator and the CLI
# A command whose directory is empty has nothing to build there.
.PHONY: build
build:
	@for pair in server:hubtask-server migrate:hubtask-migrate hubctl:hubctl; do \
		cmd="$${pair%%:*}"; out="$${pair##*:}"; \
		if [ -z "$$(ls cmd/$$cmd/*.go 2>/dev/null)" ]; then \
			echo "skipped: cmd/$$cmd has no sources yet"; continue; \
		fi; \
		( set -x; $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$$out ./cmd/$$cmd ) || exit 1; \
	done

## run: Start the server locally
.PHONY: run
run:
	$(GO) run ./cmd/server

## dev: From a checkout to a signed-in demo workspace: database, server, content, web app (make dev-down removes it)
# Its own Compose project, volume, ports and .dev/ directory, beside `make db-up` and a server on
# the usual ports (scripts/dev.sh). The demo people's password is drawn at start and printed once.
.PHONY: dev
dev:
	@scripts/dev.sh up

## dev-down: Stop what `make dev` started, remove its database and .dev/ (node_modules, builds and .tools stay)
.PHONY: dev-down
dev-down:
	@scripts/dev.sh down

# ---------------------------------------------------------------------- Gates

## check: The changed packages' checks, in minutes and without a lock - while working (ADR-0089)
# What the branch changed against where it left main, committed or not (scripts/check.sh). CI runs
# the rest once the pull request is ready.
.PHONY: check
check:
	@scripts/check.sh

## verify: Every gate that runs without containers - when a change reaches wide
# gate-contract is here although CI runs it after the integration tests: it needs no database - the
# router and the handlers run in-process against the specification.
.PHONY: verify
verify: gate-quick gate-unit gate-architecture gate-security gate-privacy gate-chart gate-licenses gate-docs gate-observability gate-sdk gate-contract
	@echo "All locally runnable gates are green."

## gate-quick: Format, lint, generation without a diff
# gofmt is taken from the toolchain go.mod selects, not from PATH: `go` follows the `toolchain`
# directive and fetches the pinned release, a bare `gofmt` is whichever Go is installed - and the
# two disagree on what is formatted when the installed one is a line older (1.26 and 1.27 do).
.PHONY: gate-quick
gate-quick:
	$(call require_tool,golangci-lint)
	@# Hidden directories are skipped as `./...` skips them: .claude/worktrees holds other checkouts.
	@gofmt="$$($(GO) env GOROOT)/bin/gofmt"; \
		bad="$$(find . \( -path ./vendor -o -name '.?*' \) -prune -o -type f -name '*.go' -print0 | xargs -0 $$gofmt -l)"; \
		test -z "$$bad" || { echo "gofmt violations:"; echo "$$bad"; exit 1; }
	@diff=$$($(TOOLS_DIR)/golangci-lint fmt --diff ./... 2>&1); \
		test -z "$$diff" || { echo "formatting violations - run 'make fmt':"; echo "$$diff"; exit 1; }
	$(GO) vet ./...
	@# Another worktree's run holds a machine-wide lock; without the flag this one fails at once
	@# instead of waiting, and a green change goes red.
	$(TOOLS_DIR)/golangci-lint run --allow-serial-runners ./...
	@# The comparison is against the state before generating, not against HEAD: a work tree with
	@# uncommitted changes must still be able to run the gate.
	@before="$$(git status --porcelain)"; \
		$(MAKE) --no-print-directory generate; \
		after="$$(git status --porcelain)"; \
		if [ "$$before" != "$$after" ]; then \
			echo "make generate produces a diff - please commit it:"; \
			diff <(echo "$$before") <(echo "$$after") || true; \
			exit 1; \
		fi

## gate-unit: Domain, application, adapter, presentation and CLI tests with coverage thresholds
# The race detector needs cgo, so this one target overrides the CGO_ENABLED=0 of the build.
#
# infrastructure is in the list because its adapters carry rules no other gate checks - metric
# label cardinality, log redaction, the tenant wrapper. Anything needing a container lives behind
# the `integration` build tag in test/integration and stays out of this target.
#
# cmd is in the list for hubctl. A composition root has little to test, but a CLI is not
# one: its flags, its exit codes and the sentences it prints are the contract a script depends on,
# and the end-to-end session only reaches them once the whole stack is up.
#
# test/load is here for its untagged half: the generator's pacing, its percentiles and the
# regression guard's arithmetic are ordinary code, and a guard that has stopped working must turn
# a pull request red rather than pass a nightly quietly. The runs themselves are behind the `load`
# tag and stay in gate-load.
#
# tools is here because its programs are gates themselves (checkdocs, checkpr, numbers): a gate
# whose own tests run nowhere stops biting without anybody noticing, and its tests are what show it
# still turns red on the violation it exists for.
.PHONY: gate-unit
gate-unit: export CGO_ENABLED = 1
gate-unit:
	$(call go_test,,./cmd/... ./core/... ./infrastructure/... ./presentation/... ./test/doors/... ./test/load/... ./test/e2e/... ./tools/...,-race -covermode=atomic -coverprofile=coverage.out)
	@$(MAKE) --no-print-directory coverage-check PKG=./core/domain/... MIN=85
	@$(MAKE) --no-print-directory coverage-check PKG=./core/application/... MIN=75

# The threshold applies per package, not as an average over the tree. An average lets a new,
# entirely untested package hide behind well-covered neighbours - which is exactly what
# gate-selftest caught once core/domain held its first real package.
#
# `pkg` is taken from the line's shape rather than from a fixed field. A tested package is
# reported as `ok <pkg> <time> coverage: …` and an untested one as `<pkg> coverage: 0.0% of
# statements` - with a leading tab that awk drops - so `$$2` named the package in the first case
# and printed `coverage:` in the second. That is the case the threshold exists for, and it was the
# one whose message did not say which package had failed it.
#
# In CI the figures also go to the job's summary (GITHUB_STEP_SUMMARY): the layer's lowest package
# and every package's percentage. Reported there and nowhere else - no badge, no service. A
# summary that cannot be written is said and left out: the gate is the threshold, not the report.
.PHONY: coverage-check
coverage-check:
	@pkgs="$$($(GO) list $(PKG) 2>/dev/null)"; \
	if [ -z "$$pkgs" ]; then echo "coverage $(PKG): no packages yet - skipped"; exit 0; fi; \
	out="$$($(GO) test -covermode=atomic -cover $$pkgs 2>&1)" || { echo "$$out"; exit 1; }; \
	summary="$${GITHUB_STEP_SUMMARY:-}"; \
	if [ -n "$$summary" ] && ! { : >> "$$summary"; } 2>/dev/null; then \
		echo "coverage $(PKG): the job summary cannot be written - the figures are printed here only"; summary=""; \
	fi; \
	echo "$$out" | awk -v min="$(MIN)" -v layer="$(PKG)" -v summary="$$summary" ' \
		{ pkg = ($$1 == "ok" || $$1 == "?" || $$1 == "FAIL") ? $$2 : $$1 } \
		/\[no test files\]/ { printf("  %s: no test file at all\n", pkg); failed=1; next } \
		/coverage:/ { \
			for (i = 1; i <= NF; i++) if ($$i == "coverage:") { value = $$(i + 1); break } \
			if (value ~ /statements/ || value ~ /\[/) next; \
			gsub(/%/, "", value); \
			if (value + 0 < min + 0) { printf("  %s: %s%% below the %s%% threshold\n", pkg, value, min); failed=1 } \
			else printf("  %s: %s%%\n", pkg, value); \
			n++; if (n == 1 || value + 0 < lowest + 0) { lowest = value; lowestpkg = pkg } \
			rows = rows sprintf("| `%s` | %s %% |\n", pkg, value) \
		} \
		END { \
			if (summary != "" && n > 0) { \
				printf("### Coverage of `%s`\n\n%d packages, each held to %s %%. The lowest: `%s` at %s %%.\n\n", layer, n, min, lowestpkg, lowest) >> summary; \
				printf("<details><summary>Every package</summary>\n\n| Package | Statements covered |\n|---|---|\n%s\n</details>\n\n", rows) >> summary \
			} \
			if (failed) { print "coverage $(PKG): below the threshold"; exit 1 } }'

## gate-sdk: The generated Python SDK parses
# `make generate` writes it and `gate-quick` catches a drift, so what the contract produces is
# already checked. What was not checked is whether it is Python at all: the only thing that ever
# looked at sdk/python was tools/sdkgen's own test, and that compares strings - it cannot see a
# file that does not parse. A parameter named `from` or `class`, an f-string quoting collision, a
# branch of the generator no fixture exercises: each of them ships a package that fails on import,
# to an audience that is other people (ADR-0057).
#
# The bytecode goes to a scratch directory rather than into __pycache__ beside the source, because
# a gate that leaves files in the work tree is a gate that makes the next one fail.
#
# python3 is required rather than skipped. It is already a dependency of the Compose gate
# (scripts/compose-smoke.sh reads JSON with it) and it is on every runner and every developer
# machine this project supports - and a gate that quietly does nothing is worse than no gate.
.PHONY: gate-sdk
gate-sdk:
	@command -v python3 >/dev/null || { \
		echo "python3 is missing - it is what proves the generated Python SDK parses"; exit 1; }
	@cache="$$(mktemp -d)"; \
		PYTHONPYCACHEPREFIX="$$cache" python3 -m compileall -q sdk/python > /tmp/hubtask-sdk-compile.$$$$ 2>&1; \
		status=$$?; \
		rm -rf "$$cache"; \
		if [ "$$status" -ne 0 ]; then \
			echo "the generated Python SDK does not parse:"; \
			cat /tmp/hubtask-sdk-compile.$$$$; rm -f /tmp/hubtask-sdk-compile.$$$$; \
			echo "it is generated by 'make sdk' from api/openapi.yaml - tools/sdkgen is where to fix it"; \
			exit 1; \
		fi; \
		rm -f /tmp/hubtask-sdk-compile.$$$$
	@echo "sdk: the generated Python package parses"

## gate-integration: Tests against a real PostgreSQL (Testcontainers)
# test/s3test travels with it: the helper that starts the object store has its own suite, because
# a container helper that silently does nothing would take every suite that leans on it down with
# it, green (ADR-0067). test/integration alone runs seven to ten minutes on a shared runner, so go
# test's default of ten minutes would cut a healthy run; the timeout stays below the CI job's limit
# so that a real hang is named by go test's goroutine dump, not by the job being killed.
# cmd/server travels with it for the wiring only the composition root holds, read against the
# database (the gate's trashed objects).
.PHONY: gate-integration
gate-integration:
	$(call go_test,integration,./test/integration/... ./test/s3test/... ./cmd/server/,-timeout=30m)

## gate-contract: Responses against openapi.yaml, events against JSON schemas
.PHONY: gate-contract
gate-contract:
	$(call go_test,contract,./test/contract/...,)

## gate-architecture: Layer rules, bare-goroutine ban, use case parity, audit registry
# ARCH_RUN=<Test>|<Test> runs only those tests, ARCH_RUN=actionlint only actionlint - for
# gate-selftest, and only from the command line; unset runs everything.
ARCH_ONLY := $(if $(filter command line,$(origin ARCH_RUN)),$(ARCH_RUN))
.PHONY: gate-architecture
gate-architecture:
ifneq ($(ARCH_ONLY),actionlint)
	$(call go_test,,./test/architecture/...,$(if $(ARCH_ONLY),-run '^($(ARCH_ONLY))$$',))
endif
ifeq ($(filter-out actionlint,$(ARCH_ONLY)),)
	@# The workflows, checked as source rather than as text. A `${{ }}` expression is only parsed
	@# when GitHub runs it, and an invalid one fails the whole run before a single job starts -
	@# with no job in the list to point at, which is a needle-in-a-haystack way to learn that a
	@# string literal used double quotes. actionlint reads them here instead.
	$(call require_tool,actionlint)
	$(TOOLS_DIR)/actionlint
endif

## gate-security: SG-1..SG-12
.PHONY: gate-security
gate-security:
	$(call require_tool,govulncheck)
	$(TOOLS_DIR)/govulncheck ./...
	$(call go_test,,./test/security/...,)

## gate-api-compat: The contract against the last release tag - a breaking change fails unless marked (API_BASE=<commit> judges only the branch's own)
# Not in `make verify`: it needs the history back to the tag, which a shallow checkout lacks, and
# CI runs it through its own job. API_SINCE replaces the tag;
# API_TEXT names a file with the pull request's title and description, which may mark the break.
.PHONY: gate-api-compat
gate-api-compat:
	$(call require_tool,oasdiff)
	$(GO) run ./tools/apicompat $(if $(API_SINCE),-since $(API_SINCE),) $(if $(API_BASE),-base $(API_BASE),) $(if $(API_TEXT),-text $(API_TEXT),)

## gate-privacy: PG-1..PG-8, the cheap half
# The container-backed half - PG-2 (the deletion test across every storage location) and PG-7 (the
# schema reconciled against the data catalogue) - carries the `integration` tag and runs in the
# nightly, which is where ADR-0018 puts "the expensive one with the highest protective value".
.PHONY: gate-privacy
gate-privacy:
	$(call go_test,,./test/privacy/...,)

## gate-pr: The pull request description against the template (BODY=<file>, or stdin); TITLE=<title> checks the title; BASE=<ref> also reads the branch's history; DRAFT=1 lets Review say "not yet"
# The title is read by the shell from the environment rather than pasted into the recipe, where its
# quotes would be the shell's. Given on make's command line, a `$` in it is make's and is written
# `$$`; given in the environment (TITLE="…" make gate-pr), it is taken as it is.
.PHONY: gate-pr
gate-pr:
	$(GO) run ./tools/checkpr $(if $(BODY),-body $(BODY),) $(if $(TITLE),-title "$$TITLE",) -base $(if $(BASE),$(BASE),origin/main) $(if $(HEAD_REF),-head $(HEAD_REF),) $(if $(OPENED),-opened $(OPENED),) $(if $(DRAFT),-draft,)

## gate-privacy-full: PG-2 and PG-7 against a real PostgreSQL (every pull request, and the nightly on arm64)
.PHONY: gate-privacy-full
gate-privacy-full:
	$(call go_test,integration,./test/privacy/...,)

## gate-data: Migrations, retention, backup round trip, sync
.PHONY: gate-data
gate-data:
	$(call go_test,integration,./test/retention/... ./test/backup/... ./test/sync/... ./test/audit/...,)

## gate-resilience: RT-1..RT-12
.PHONY: gate-resilience
gate-resilience:
	$(call go_test,resilience,./test/resilience/...,)

## gate-licenses: Refuse a copyleft dependency, and keep the third-party list current
.PHONY: gate-licenses
gate-licenses:
	@# First, because it needs no tool: every brand mark the sign-in buttons draw has its row and
	@# its preset, and every row its mark (ADR-0069 §2, §3).
	@scripts/check-brand-marks.sh
	$(call require_tool,go-licenses)
	@# forbidden is AGPL and friends, restricted is the GPL/LGPL family. Either one would change the
	@# terms on which the Apache-2.0 binary may be passed on (ADR-0080), which is why this is a gate
	@# and not a review note. The warnings about packages containing non-Go code are the tool saying
	@# it cannot follow a .s file - not a finding.
	@output="$$($(TOOLS_DIR)/go-licenses check ./... --disallowed_types=forbidden,restricted 2>&1)"; \
		status=$$?; \
		echo "$$output" | grep -vE "contains non-Go code|^/|^W[0-9]" || true; \
		if [ $$status -ne 0 ]; then \
			echo "a dependency carries a copyleft licence the Apache-2.0 binary cannot carry (ADR-0080)"; \
			exit 1; \
		fi; \
		echo "licences: no forbidden or restricted dependency"
	@# And the list that ships with the release is the list of what is actually linked. The
	@# comparison is against the state before generating, like in gate-quick, so a work tree with
	@# other uncommitted changes can still run the gate.
	@before="$$(git status --porcelain THIRD-PARTY-LICENSES.md third-party/licenses)"; \
		$(MAKE) --no-print-directory licenses >/dev/null; \
		after="$$(git status --porcelain THIRD-PARTY-LICENSES.md third-party/licenses)"; \
		if [ "$$before" != "$$after" ]; then \
			echo "THIRD-PARTY-LICENSES.md is out of date - run 'make licenses' and commit it"; \
			echo "what regenerating changed:"; \
			git --no-pager diff --no-color --stat -- THIRD-PARTY-LICENSES.md third-party/licenses; \
			git --no-pager diff --no-color -- THIRD-PARTY-LICENSES.md; \
			exit 1; \
		fi

## licenses: Regenerate THIRD-PARTY-LICENSES.md
.PHONY: licenses
licenses:
	$(call require_tool,go-licenses)
	@# For linux/amd64, not for whoever runs make. The list is of what ships, and what ships is a
	@# linux image (ADR-0014) - on macOS the report is one dependency shorter, because
	@# prometheus/procfs is only linked there. A generated file that differs by developer is a
	@# generated file nobody can check.
	@# Through a temporary file, and only moved into place on success. The redirection used to
	@# truncate the real file *before* the tool ran, so a report that failed left an empty generated
	@# file behind - and `2>/dev/null` meant nothing said why. That is how a transient resolution
	@# failure in CI became "THIRD-PARTY-LICENSES.md is out of date" on a pull request that touches
	@# no Go file at all. The warnings about packages containing non-Go code stay suppressed on
	@# success (the tool cannot follow a .s file); a non-zero exit or an empty report is not noise.
	@tmp="$$(mktemp)"; err="$$(mktemp)"; \
		if ! GOOS=linux GOARCH=amd64 $(TOOLS_DIR)/go-licenses report ./... --template tools/licenses.md.tpl 2>"$$err" >"$$tmp"; then \
			echo "go-licenses failed - THIRD-PARTY-LICENSES.md was left as it was:"; \
			tail -20 "$$err"; rm -f "$$tmp" "$$err"; exit 1; \
		fi; \
		if ! grep -q '^| \[' "$$tmp"; then \
			echo "go-licenses reported no dependency at all - refusing to overwrite the list:"; \
			tail -20 "$$err"; rm -f "$$tmp" "$$err"; exit 1; \
		fi; \
		if grep -q '](Unknown)' "$$tmp"; then \
			echo "a licence URL could not be resolved on this run, so the report is degraded:"; \
			echo "(a backstop: the template derives the link from the module path, so nothing here"; \
			echo " should need a lookup - if this fires, something reintroduced .LicenseURL.)"; \
			grep '](Unknown)' "$$tmp"; \
			echo "go-licenses looks the URL up over the network while it writes; this is transient."; \
			echo "Run it again. THIRD-PARTY-LICENSES.md was left as it was."; \
			rm -f "$$tmp" "$$err"; exit 1; \
		fi; \
		mv "$$tmp" THIRD-PARTY-LICENSES.md; rm -f "$$err"
	@# And the notices themselves, which are what the licences actually ask to accompany a binary.
	@# `save` refuses to write into a directory that exists, so it is removed first - and `_bundled`
	@# is put back afterwards, because the typeface and the icon set reach the binary through the
	@# web bundle rather than through the module graph and `go-licenses` cannot see them. Those two
	@# are checked in rather than regenerated, so this target keeps working with no Node.js at all.
	@bundled="$$(mktemp -d)"; \
		if [ -d third-party/licenses/_bundled ]; then cp -R third-party/licenses/_bundled/. "$$bundled"/; fi; \
		readme="$$(mktemp)"; \
		if [ -f third-party/licenses/README.md ]; then cp third-party/licenses/README.md "$$readme"; fi; \
		rm -rf third-party/licenses; \
		if ! GOOS=linux GOARCH=amd64 $(TOOLS_DIR)/go-licenses save ./... --save_path=third-party/licenses 2>/dev/null; then \
			echo "go-licenses save failed - the notices were not written"; exit 1; \
		fi; \
		mkdir -p third-party/licenses/_bundled; \
		cp -R "$$bundled"/. third-party/licenses/_bundled/ 2>/dev/null || true; \
		if [ -s "$$readme" ]; then cp "$$readme" third-party/licenses/README.md; fi; \
		rm -rf "$$bundled" "$$readme"
	@echo "THIRD-PARTY-LICENSES.md written"

## chart-files: Copy the shipped rules and dashboards into the chart
# A chart may only read files inside itself, and the rules and dashboards live where the gate
# tests them (deploy/observability/). So the chart carries a copy, made here and checked for drift
# by gate-chart - because the alternative, transcribing them into a template, is how "what runs is
# what is tested" stops being true (observability-reliability.md §13.1).
.PHONY: chart-files
chart-files:
	@mkdir -p k8s/files/alerts k8s/files/dashboards
	@rm -f k8s/files/alerts/*.yaml k8s/files/dashboards/*.json
	@cp deploy/observability/alerts/*.yaml k8s/files/alerts/
	@cp deploy/observability/dashboards/*.json k8s/files/dashboards/
	@echo "chart: rules and dashboards copied into k8s/files"

## gate-chart: helm lint and template, with every optional object switched on
.PHONY: gate-chart
gate-chart:
	$(call require_tool,helm)
	@# The chart's copy of the rules and dashboards is the one the gate tests, or it is a lie.
	@# Compared against the state before copying, so an uncommitted work tree can still run this.
	@before="$$(git status --porcelain k8s/files)"; \
		$(MAKE) --no-print-directory chart-files >/dev/null; \
		after="$$(git status --porcelain k8s/files)"; \
		if [ "$$before" != "$$after" ]; then \
			echo "chart: k8s/files is out of date - run 'make chart-files' and commit it:"; \
			diff <(echo "$$before") <(echo "$$after") || true; \
			exit 1; \
		fi
	@# The secret is a name, not a value: the chart refuses to render without one, because a
	@# secret in values.yaml would end up in the release history (deployment.md §6).
	$(TOOLS_DIR)/helm lint k8s --set existingSecret=hubtask-secrets
	$(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets > /dev/null
	@# Again with everything the defaults leave off. An optional object nobody renders is an
	@# object that breaks in the one installation that needs it.
	$(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets \
		--set ingress.enabled=true --set ingress.host=hubtask.example.com \
		--set serviceMonitor.enabled=true \
		--set roles.api.autoscaling.enabled=true \
		--set smtp.existingSecretKey=smtp-password \
		--set storage.existingSecret=hubtask-storage --set storage.bucket=hubtask-media \
		--set imagePolicy.enabled=true \
		--set networkPolicy.allowedEgressCIDRs={10.0.0.0/8} \
		--set 'extraVolumes[0].name=mail-ca' --set 'extraVolumes[0].secret.secretName=mail-ca' \
		--set 'extraVolumeMounts[0].name=mail-ca' --set 'extraVolumeMounts[0].mountPath=/etc/hubtask/mail-ca' \
		--set mail.inbound.domain=in.example.org --set mail.inbound.existingSecret=hubtask-mail \
		--set mail.oauth.google.clientId=gid --set mail.oauth.google.existingSecret=hubtask-google \
		--set mail.oauth.microsoft.clientId=mid --set mail.oauth.microsoft.existingSecret=hubtask-microsoft \
		--set instanceFile.configMap=hubtask-instance \
		--set 'config.extraSecretEnv.HUBTASK_AI_KEY_ONE.secret=hubtask-ai' \
		--set 'config.extraSecretEnv.HUBTASK_AI_KEY_ONE.key=api-key' > /dev/null
	@# A secret never reaches the ConfigMap: extraEnv refuses a name that looks like one, and the
	@# chart's own secrets render as secretKeyRef.
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) --set existingSecret=hubtask-secrets \
		--set config.extraEnv.HUBTASK_MAIL_INBOUND_KEY=x > /dev/null 2>&1; then \
		echo "chart: a secret-looking name in config.extraEnv rendered into the ConfigMap"; exit 1; fi
	@configmap="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set mail.inbound.existingSecret=hubtask-mail \
		--set mail.oauth.google.existingSecret=hubtask-google \
		--set 'config.extraSecretEnv.HUBTASK_AI_KEY_ONE.secret=hubtask-ai' \
		--set 'config.extraSecretEnv.HUBTASK_AI_KEY_ONE.key=api-key' --show-only templates/configmap.yaml)"; \
		for name in HUBTASK_MAIL_INBOUND_KEY HUBTASK_MAIL_OAUTH_GOOGLE_CLIENT_SECRET HUBTASK_AI_KEY_ONE; do \
			printf '%s' "$$configmap" | grep -q "$$name" && \
				{ echo "chart: $$name is in the ConfigMap"; exit 1; }; \
		done; echo "chart: no secret in the ConfigMap"
	@# Every host the operator names has to reach the API and be on the certificate. A name in the
	@# rules and not in the `tls` block is a route a browser refuses before the application sees it.
	@routed="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets \
		--set ingress.enabled=true --set ingress.host=hubtask.example.com \
		--set 'ingress.extraHosts[0]=one.hubtask.example.com' \
		--show-only templates/ingress.yaml)"; \
		for name in hubtask.example.com one.hubtask.example.com; do \
			printf '%s' "$$routed" | grep -q -- "- host: \"$$name\"" || \
				{ echo "chart: $$name is named and has no route"; exit 1; }; \
			printf '%s' "$$routed" | grep -q -- "$$name" || \
				{ echo "chart: $$name is routed and not on the certificate"; exit 1; }; \
		done; \
		printf '%s' "$$routed" | grep -q 'hosts: \["hubtask.example.com", "one.hubtask.example.com"\]' || \
			{ echo "chart: the certificate does not carry both names"; exit 1; }; \
		echo "chart: every named host is routed and on the certificate"
	@# With the database the chart may own (ADR-0046): the Cluster, its backup and its metrics
	@# route rendered together, and the backup refused without the path it needs.
	$(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets \
		--set database.enabled=true \
		--set database.backup.destinationPath=s3://backups/hubtask \
		--set database.backup.endpointURL=https://s3.example.com \
		--set database.backup.existingSecret=hubtask-backup-s3 \
		--set database.appRole.passwordSecret=hubtask-app-role \
		--set migration.dsnSecretName=hubtask-db-app --set migration.dsnSecretKey=uri \
		--set restoreDrill.enabled=true --set restoreDrill.schedule='0 4 * * 1' \
		--set restoreDrill.evidence.bucket=evidence --set restoreDrill.evidence.existingSecret=hubtask-evidence-s3 \
		--set serviceMonitor.enabled=true \
		--set prometheusRules.enabled=true --set prometheusRules.sets.provider=true \
		--set prometheusRules.sets.tenant=true --set dashboards.enabled=true > /dev/null
	@# Every shipped rule file and every dashboard has to come out of the render, or the chart is
	@# quietly shipping fewer alerts than the catalogue says it does.
	@rendered="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set database.enabled=true \
		--set database.backup.destinationPath=s3://backups/hubtask \
		--set database.backup.existingSecret=hubtask-backup-s3 \
		--set database.appRole.passwordSecret=hubtask-app-role \
		--set prometheusRules.enabled=true --set prometheusRules.sets.provider=true \
		--set prometheusRules.sets.tenant=true --set dashboards.enabled=true)"; \
		for id in A-01 A-03 A-12 A-18 A-20; do \
			printf '%s' "$$rendered" | grep -q "alert_id: $$id" || \
				{ echo "chart: $$id is in the catalogue and not in the rendered rules"; exit 1; }; \
		done; \
		for board in overview pipeline slo tenant; do \
			printf '%s' "$$rendered" | grep -q "$$board.json" || \
				{ echo "chart: the $$board dashboard is not in the render"; exit 1; }; \
		done; \
		printf '%s' "$$rendered" | grep -q 'datasource' || \
			{ echo "chart: no dashboard carries a data source variable"; exit 1; }
	@echo "chart: every rule file and dashboard is in the render"
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set restoreDrill.enabled=true > /dev/null 2>&1; then \
		echo "chart: the restore drill rendered without a database to restore - it must refuse"; exit 1; fi
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set database.enabled=true \
		--set database.appRole.passwordSecret=hubtask-app-role > /dev/null 2>&1; then \
		echo "chart: a database with a backup and no destination path rendered - it must refuse"; exit 1; fi
	@# And the application role's Secret is as mandatory: without it the migration's grants land on
	@# a role a managed PostgreSQL would not let it create (db/migrations/0001_init.sql).
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set database.enabled=true \
		--set database.backup.enabled=false > /dev/null 2>&1; then \
		echo "chart: a database rendered without the application role's secret - it must refuse"; exit 1; fi
	@echo "chart: the database renders, and refuses a backup or an application role without its secret"
	@# Integration's own values (deploy/integration/values.yaml, ADR-0082): the database in
	@# production's shape, the drill by its schedule alone and never as a release hook - a deploy on
	@# every push must not wait on a restore - and the migration still a hook.
	@integration="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		-f deploy/integration/values.yaml --set image.tag=check)"; \
		for kind in 'kind: Cluster' 'kind: ScheduledBackup' 'kind: CronJob'; do \
			printf '%s' "$$integration" | grep -q "^$$kind" || \
				{ echo "chart: integration's values render no $$kind"; exit 1; }; \
		done; \
		printf '%s' "$$integration" | grep -B12 'helm.sh/hook": post-install,post-upgrade' | grep -q 'restore-drill' && \
			{ echo "chart: integration's values render the drill as a release hook"; exit 1; }; \
		printf '%s' "$$integration" | grep -q 'name: hubtask-migrate' || \
			{ echo "chart: integration's values render no migration"; exit 1; }; \
		echo "chart: integration renders the database, its backup and the drill by schedule alone"
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set database.enabled=true \
		--set database.backup.destinationPath=s3://backups/hubtask \
		--set database.backup.existingSecret=hubtask-backup-s3 \
		--set database.appRole.passwordSecret=hubtask-app-role \
		--set restoreDrill.enabled=true --set restoreDrill.afterRelease=false > /dev/null 2>&1; then \
		echo "chart: a drill with neither a hook nor a schedule rendered - it must refuse"; exit 1; fi
	@# The signature at the door (CI-3): on, the policy names the issuer and every subject the
	@# image may be signed under; off, nothing of the kind renders; on without a subject, the
	@# chart refuses rather than rendering a policy that verifies against nobody.
	@policy="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set imagePolicy.enabled=true \
		--show-only templates/imagepolicy.yaml)"; \
		printf '%s' "$$policy" | grep -q 'kind: ClusterPolicy' || \
			{ echo "chart: imagePolicy.enabled rendered no ClusterPolicy"; exit 1; }; \
		printf '%s' "$$policy" | grep -q 'issuer: "https://token.actions.githubusercontent.com"' || \
			{ echo "chart: the image policy names no issuer"; exit 1; }; \
		printf '%s' "$$policy" | grep -q 'workflows/release.yml@refs/tags/' || \
			{ echo "chart: the image policy does not name the release workflow's identity"; exit 1; }; \
		printf '%s' "$$policy" | grep -q 'failurePolicy: Fail' || \
			{ echo "chart: the image policy would let a pod through when the webhook is down"; exit 1; }
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets | grep -q 'kind: ClusterPolicy'; then \
		echo "chart: a ClusterPolicy rendered with imagePolicy off"; exit 1; fi
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set imagePolicy.enabled=true \
		--set imagePolicy.subjects=null > /dev/null 2>&1; then \
		echo "chart: an image policy without a subject rendered - it must refuse"; exit 1; fi
	@echo "chart: the image policy renders with its identity, only when asked, and never without a subject"
	@# And once with a tag of nothing but digits, read rather than discarded. `--set` infers a
	@# type, so such a tag arrives as a number and a `%s` renders it as `%!s(int64=...)` - a
	@# reference Kubernetes refuses with InvalidImageName. The two renders above would not have
	@# noticed: they check that templating succeeds, and templating does succeed.
	@output="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set image.tag=20260831)"; \
		if printf '%s' "$$output" | grep -q '%!'; then \
			echo "chart: a value reached a template verb of the wrong type -"; \
			printf '%s' "$$output" | grep -n '%!' | head -5; \
			exit 1; \
		fi; \
		echo "chart: a numeric image tag still renders a valid reference"
	@# GOMEMLIMIT follows each role's memory limit at 90 %: the default 1Gi, a decimal quantity,
	@# and a limit the chart cannot read, which it must refuse rather than render without one.
	@limits="$$($(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set roles.worker.resources.limits.memory=1.5Gi \
		--show-only templates/deployment.yaml | grep -A1 'name: GOMEMLIMIT')"; \
		grep -q 'value: "966367641"' <<< "$$limits" || \
			{ echo "chart: GOMEMLIMIT is not 90 % of the api's 1Gi limit"; exit 1; }; \
		grep -q 'value: "1449551462"' <<< "$$limits" || \
			{ echo "chart: GOMEMLIMIT is not 90 % of the worker's 1.5Gi limit"; exit 1; }
	@if $(TOOLS_DIR)/helm template hubtask k8s --kube-version $(KUBE_VERSION) \
		--set existingSecret=hubtask-secrets --set roles.api.resources.limits.memory=1Gb > /dev/null 2>&1; then \
		echo "chart: a memory limit the chart cannot read rendered - it must refuse"; exit 1; fi
	@echo "chart: GOMEMLIMIT follows every role's memory limit"
	@echo "chart: lint and template green"

## gate-compose: Start the self-hosting reference stack from a real image, wait for /readyz, back it up and restore it
.PHONY: gate-compose
gate-compose: docker-build
	scripts/compose-smoke.sh $(VERSION)
	scripts/compose-restore-drill.sh $(VERSION)

## gate-cli: Build hubctl on the platform it will run on, test it, and start it
# The support matrix rows for the CLI (support-matrix.md §4) are about a binary on somebody's own
# machine rather than a container, so the question they ask is one only a native runner answers:
# does the binary this platform produces start. Cross-compilation proves that it links.
#
# Without the race detector, deliberately. That is what gate-unit is for, on a runner with a C
# toolchain; this target has to run where a contributor's laptop runs.
.PHONY: gate-cli
gate-cli:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/hubctl$(GOEXE) ./cmd/hubctl
	$(call go_test,,./cmd/hubctl/...,)
	./bin/hubctl$(GOEXE) --version

# Where recorded walks write their answers (apps/webapp/e2e/record.mjs): each `make e2e RECORD=1`
# into a directory of its own, named by when it started, so that no run is judged with what an
# earlier one left. WALK_RECORD names one run's directory instead, as CI does.
WALK_RECORD_DIR ?= $(PWD)/apps/webapp/.walk-record

## gate-walks: The answers the recorded walks gave, against openapi.yaml (after `make e2e RECORD=1`)
# The newest run under WALK_RECORD_DIR, or the one WALK_RECORD names. Only suites with a record
# are judged, so it holds for one suite and for one of CI's shards alike. -count=1: the records
# are not the test's input as Go's cache sees it. -v: the counts are the test's log.
.PHONY: gate-walks
gate-walks:
	@run="$(WALK_RECORD)"; \
	if [ -z "$$run" ]; then run="$$(ls -1d "$(WALK_RECORD_DIR)"/*/ 2>/dev/null | sort | tail -n 1)"; fi; \
	if [ -z "$$run" ] || [ ! -d "$$run" ]; then echo "no recorded walks in $(WALK_RECORD_DIR) - run 'make e2e RECORD=1'"; exit 1; fi; \
	echo "the recorded walks in $$run"; \
	WALK_RECORD="$$run" $(GO) test -tags=contract -count=1 -v -run '^TestTheWalksAnswerWithinTheContract$$' ./test/contract/

## e2e: Build the web app and walk it in Chromium; SUITES="timewalk explain" walks those alone; RECORD=1 also holds their answers to the contract
# As ci.yml's engines job does: the packages the web app builds on, the web app, the workbench
# that workbench-layout measures, then every suite in Chromium (ENGINES=firefox,webkit for the
# others). A named suite runs alone, one test at a time, as a worker walks the one it touched.
.PHONY: e2e
e2e:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	$(PNPM) --filter "@hubtask/webapp^..." build
	$(PNPM) --filter @hubtask/webapp build
	@if [ -n "$(RECORD)" ]; then export WALK_RECORD="$(WALK_RECORD_DIR)/$$(date -u +%Y%m%dT%H%M%SZ)"; fi; \
	if [ -n "$(SUITES)" ]; then \
		for suite in $(SUITES); do \
			(cd apps/webapp && ENGINES=$${ENGINES:-chromium} node --test --test-concurrency=1 e2e/$$suite.test.mjs) || exit 1; \
		done; \
	else \
		$(PNPM) --filter @hubtask/design-system workbench:build && \
		ENGINES=$${ENGINES:-chromium} $(PNPM) --filter @hubtask/webapp test:engines; \
	fi
	@if [ -n "$(RECORD)" ]; then $(MAKE) --no-print-directory gate-walks WALK_RECORD=; fi

## gate-e2e: The hubctl end-to-end session against the reference Compose stack
# The other half of gate-compose. That one asks whether the stack starts; this one asks whether a
# person can do anything with it - sign in, build a hierarchy, complete, delete, restore - through
# the client rather than through curl.
.PHONY: gate-e2e
gate-e2e: docker-build
	scripts/hubctl-e2e.sh $(VERSION)

## gate-upgrade: The last release and this build on one database, forward and back
# The last release's stack and hubctl write; this build's migrator runs while the old application
# serves; the old client reads and writes on the new schema, this build reads it, and the old
# application goes back on the new schema (versioning-release.md §4, deployment.md §5).
.PHONY: gate-upgrade
gate-upgrade: docker-build
	scripts/upgrade-session.sh $(VERSION)

## gate-engine-conformance: The sync engine's conformance run against the reference Compose stack
# The client's half of the offline synchronisation's conformance: `hubctl sync-conformance` (a
# section of gate-e2e) asks what the server owes a client, this asks whether the first-party
# engine keeps offline-sync.md §9 against a real server. Its own stack, because the end-to-end
# session spends the rate limiter's burst in its last sections. Needs Node and pnpm.
.PHONY: gate-engine-conformance
gate-engine-conformance: docker-build
	scripts/sync-engine-conformance.sh $(VERSION)

## gate-observability: The shipped alert rules, checked by Prometheus itself
.PHONY: gate-observability
gate-observability:
	$(call require_tool,promtool)
	$(TOOLS_DIR)/promtool check rules deploy/observability/alerts/prometheus-rules.yaml
	$(TOOLS_DIR)/promtool check rules deploy/observability/alerts/prometheus-rules-tenant.yaml
	$(TOOLS_DIR)/promtool check rules deploy/observability/alerts/prometheus-rules-provider.yaml
	$(TOOLS_DIR)/promtool check rules deploy/observability/alerts/prometheus-rules-pitr.yaml
	@# The synthetic firing tests: every alert's condition driven from crafted series, and
	@# the burn pair's multiwindow shape proved in both directions.
	$(TOOLS_DIR)/promtool test rules deploy/observability/alerts/tests/selfhosting.test.yaml \
		deploy/observability/alerts/tests/tenant.test.yaml \
		deploy/observability/alerts/tests/provider.test.yaml \
		deploy/observability/alerts/tests/pitr.test.yaml
	@# The structural half - every alert has a runbook, every runbook an alert - is a Go test, so
	@# that it runs in `make verify` without needing a downloaded tool (test/observability).
	$(call go_test,,./test/observability/...,)

## gate-pitr: RT-9 against a real CloudNativePG operator and object store (expects a kind cluster)
# The one gate that proves the point-in-time recovery rather than rendering it: a base backup into
# the object store, WAL archiving, two marker writes, a temporary cluster recovered to a moment
# between them, and the first marker present with the second absent. It also scrapes the
# operator's real metrics endpoint, because a rule reading a name nobody publishes is silent
# rather than noisy - the half a promtool test cannot reach (observability-reliability.md §11).
#
# Nightly rather than per pull request, like every other gate that needs a cluster: it installs an
# operator, waits for a base backup and restores a database, which is fifteen minutes on a good
# day. What it measures is the runner, so no number it produces is recorded anywhere.
.PHONY: gate-pitr
gate-pitr: docker-build
	$(call require_tool,helm)
	CNPG_VERSION=$(CNPG_VERSION) CNPG_SHA256=$(CNPG_SHA256) scripts/pitr-drill.sh $(VERSION)

## gate-kind: Install the chart into a real cluster (expects a kind cluster to exist)
.PHONY: gate-kind
gate-kind: docker-build
	$(call require_tool,helm)
	scripts/kind-smoke.sh $(VERSION)

## locales: How complete each translation is, per family (ADR-0055)
.PHONY: locales
locales:
	$(GO) run ./tools/locales

## gate-docs: Check cross references and the ADR index
.PHONY: gate-docs
gate-docs:
	$(GO) run ./tools/checkdocs

## proof-state: Print the use cases by state, the checks a checked_by file cites, and the bounds that only fall
# A printed table, never a committed page (ci-cd.md §3.5, §12): the `docs` job writes it to the
# summary of main's run, and the weekly flow report carries it.
.PHONY: proof-state
proof-state:
	@$(GO) run ./tools/checkdocs -proof-state

## gate-numbers: One file per migration and ADR number, none another open pull request adds (needs gh)
# Not in `make verify`: it asks GitHub for the open pull requests, and the local gates run offline.
# CI runs it. BASE is where the branch left main.
.PHONY: gate-numbers
gate-numbers:
	$(GO) run ./tools/numbers $(if $(BASE),-base $(BASE),) $(if $(PR),-pr $(PR),)

## deadcode: List the Go functions no binary reaches (a report, not a gate)
# For the default build configuration, without the tests: a function only a test calls is listed.
# The flow report prints the count (ci-cd.md §11). What is listed is removed in a pull request of
# its own (.agents/skills/tidy/SKILL.md), never in passing.
.PHONY: deadcode
deadcode:
	$(call require_tool,deadcode)
	@$(TOOLS_DIR)/deadcode ./...

## unused: List the files, exports and dependencies nothing in the TypeScript workspace uses (a report, not a gate)
# Knip, a development dependency of the workspace root, pinned in package.json and the lockfile.
# Its `knip` key in package.json switches its Vite plugin off for the two clients: it cannot load their configuration
# outside a SvelteKit build. The flow report prints the count where the workspace is installed.
.PHONY: unused
unused:
	@test -n "$(PNPM)" || { echo "pnpm is missing - run 'make tools-node'"; exit 1; }
	@$(PNPM) exec knip --no-exit-code

## flowstats: The flow report of a window beside the one before it (SINCE=, UNTIL=; needs gh)
# Not a gate: a report (ci-cd.md §11). The weekly job passes FLOWSTATS_ARGS to leave the
# transcripts out, to name the outside reviewer and to file the report and its findings (-file-as).
.PHONY: flowstats
flowstats:
	@$(GO) run ./tools/flowstats -since $(SINCE) -until $(UNTIL) $(FLOWSTATS_ARGS)

## gate-main-green: main's newest run is green, or this pull request is its fix (needs gh; PR=<n>)
# The last step of `CI required` (ADR-0083), which runs the script directly; this target is the
# same check from a laptop.
.PHONY: gate-main-green
gate-main-green:
	@GITHUB_REPOSITORY="$${GITHUB_REPOSITORY:-$$(gh repo view --json nameWithOwner --jq .nameWithOwner)}" \
		PR="$${PR:-$$(gh pr view --json number --jq .number)}" scripts/ci/main-green.sh

## gate-action-pins: Every action pin resolves, and its comment names the right tag (needs network)
.PHONY: gate-action-pins
gate-action-pins:
	@# Not in `make verify`: it asks github.com what a commit SHA is, and the local gates run
	@# offline. The nightly carries it, which is where a pin that has rotted gets noticed.
	scripts/check-action-pins.sh

## gate-selftest: Prove that every configured rule actually fails a build
.PHONY: gate-selftest
gate-selftest:
	$(call require_tool,golangci-lint)
	@scripts/gate-selftest.sh

# ------------------------------------------------------------- Database / ops

## db-up: Start the development database
.PHONY: db-up
db-up:
	docker compose -f deploy/docker/compose.dev.yaml up -d postgres

## migrate: Apply the migrations
.PHONY: migrate
migrate:
	$(call require_tool,goose)
	@test -n "$$(ls db/migrations/*.sql 2>/dev/null)" || { echo "skipped: no migrations yet"; exit 0; }; \
		$(TOOLS_DIR)/goose -dir db/migrations postgres "$$HUBTASK_DB_DSN" up

## docker-build: Build the container image
.PHONY: docker-build
docker-build:
	$(DOCKER) build -t $(IMAGE):$(VERSION) \
		--build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg BUILD_DATE=$(BUILD_DATE) \
		-f deploy/docker/Dockerfile .

## clean: Remove build artefacts
.PHONY: clean
clean:
	rm -rf bin dist coverage.out coverage.*.out

## gate-fuzz: SG-8, every fuzz target in turn, or one (FUZZ_TARGET=FuzzX FUZZ_PKG=./pkg); a crash fails it (nightly)
# `go test -fuzz` takes one target in one package per invocation and refuses more, so the targets
# are found rather than listed: a new one is fuzzed the night it lands, without anybody adding it
# here. The nightly runs each in a job of its own (fuzz-targets prints the matrix it reads).
FUZZ_TIME ?= 2m
.PHONY: gate-fuzz fuzz-targets
gate-fuzz:
	@if [ -n "$(FUZZ_TARGET)" ]; then \
		$(GO) test -run=NONE -fuzz='^$(FUZZ_TARGET)$$' -fuzztime=$(FUZZ_TIME) $(FUZZ_PKG); \
	else \
		$(MAKE) --no-print-directory -s fuzz-targets | while read -r pkg target; do \
			echo "--- $$target in $$pkg"; \
			$(GO) test -run=NONE -fuzz="^$$target\$$" -fuzztime=$(FUZZ_TIME) "$$pkg" || exit 1; \
		done; \
	fi

## fuzz-targets: Every fuzz target, one "<package> <target>" per line (FORMAT=json for the nightly's matrix)
fuzz-targets:
	@grep -rE --include='*_test.go' '^func Fuzz[A-Za-z0-9_]*\(' . 2>/dev/null \
		| grep -v -e '^./vendor/' -e '/node_modules/' \
		| sed -E 's#^(.*)/[^/]+_test\.go:func (Fuzz[A-Za-z0-9_]*)\(.*#\1 \2#' | sort \
		| if [ "$(FORMAT)" = json ]; then \
			awk 'BEGIN{printf "["} {printf "%s{\"package\":\"%s\",\"target\":\"%s\"}", (NR>1?",":""), $$1, $$2} END{print "]"}'; \
		else cat; fi

## gate-load: RT-6, the automation storm and the regression guard (nightly)
#
# It brings up its own installation - a PostgreSQL container, the migrations, a seeded dataset and
# the real `cmd/server` binary - so it needs Docker and nothing else. What it does not do is
# produce an absolute capacity figure: on a shared runner that would be a number nobody could
# defend. That is the second tier, on named hardware, per release (test/load/README.md).
#
# LOAD_RUN and LOAD_SKIP pass a name pattern to go test's -run and -skip: the nightly runs the
# storm in a step of its own, which reports and does not fail the nightly (ci-cd.md §3.2).
.PHONY: gate-load
gate-load:
	$(call go_test,load,./test/load/...,-timeout=60m $(if $(LOAD_RUN),-run '$(LOAD_RUN)') $(if $(LOAD_SKIP),-skip '$(LOAD_SKIP)'))

## capacity: the capacity run at ITEMS entries over TENANTS workspaces (default 10^6 over 200)
#
# F-10's run, not a nightly: it seeds ITEMS entries into its own container, starts the real binary
# and holds each read path that grows with a workspace for the largest, a middle and the smallest
# credentialled tenant, writing capacity-<ITEMS>.json into HUBTASK_LOAD_EVIDENCE_DIR, then fills the
# largest tenant's hub to the CI ceiling and holds the CMDB views that read it whole
# (cmdb-ceiling.json), and runs the levels' measurements in containers of their own (levels-<ITEMS>.json,
# views-<ITEMS>.json, options-<ITEMS>.json) and the media clean-up's pass (media-pass-100000.json).
# The 10^7 run
# is `make capacity ITEMS=10000000 TENANTS=2000` on named hardware (test/load/README.md).
ITEMS ?= 1000000
TENANTS ?= 200
.PHONY: capacity
capacity:
	HUBTASK_LOAD_CAPACITY=1 HUBTASK_LOAD_ITEMS=$(ITEMS) HUBTASK_LOAD_TENANTS=$(TENANTS) \
		$(GO) test -tags=load -run '^(TestCapacityAtScale|TestCmdbViewsAtTheHubCeiling|TestLevelsAtScale|TestViewsAtScale|TestOptionsAtScale|TestMediaPassAtScale)$$' -timeout=6h -v ./test/load/

## release-tag: Create and push a signed release tag
.PHONY: release-tag
release-tag:
	@test -n "$(VERSION_TO_TAG)" || { echo "Usage: make release-tag VERSION_TO_TAG=1.2.3"; exit 1; }
	@git diff --quiet || { echo "Working tree is not clean"; exit 1; }
	@# The release page opens with this file (versioning-release.md §3); release.yml refuses a tag without it.
	@test -s "docs/releases/v$(VERSION_TO_TAG).md" || { echo "docs/releases/v$(VERSION_TO_TAG).md is missing or empty: write the release's summary first"; exit 1; }
	@$(MAKE) verify
	@# A scheduled contract step falls due by the releases that shipped its expand half
	@# (versioning-release.md §4); a pre-release does not count.
	@expand=$$(git log --diff-filter=A --format=%H -- 'db/migrations/0235_*.sql' | tail -1); \
		test -n "$$expand" || { echo "migration 0235 not found in the history"; exit 1; }; \
		n=$$(git tag --list 'v*' --contains "$$expand" | grep -cv -e '-' || true); \
		HUBTASK_RELEASES_SINCE_SLIM_EXPAND=$$n $(GO) test -count=1 -run '^TestTheSlimEntrysContractStepsAreDueOnTime$$' ./test/architecture/
	git tag -s "v$(VERSION_TO_TAG)" -m "Release v$(VERSION_TO_TAG)"
	git push origin "v$(VERSION_TO_TAG)"
	@echo "The release workflow now waits for the 'production' environment approval."
