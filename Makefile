# Handy commands for working on bellui. `make` (or `make help`) lists them.
#
# The test targets use the tags CI uses, so a local pass means the same thing
# as a CI leg. Variables you can set on the command line:
#
#   P=desktop|android|ios|web   platform for the release check (default desktop)
#   VERSION=v1.20.0             release version (default: the newest in CHANGELOG.md)
#   PKG=./widget/...            packages for test-pkg, test-wasm, stress, bench
#   RUN=TestName                test name pattern for test-pkg, stress, bench
#   COUNT=50                    repetitions for stress and bench
#   X="charts tables"           x/ modules for test-x and release-pins
#   GALLERY=../gallery          gallery checkout for the release check
#   BRANCH=main                 release branch (default: main, or v2 for module path .../v2)

SHELL := /bin/bash
.DEFAULT_GOAL := help

P       ?= desktop
VERSION ?= $(shell awk '$$2 ~ /^v[0-9]/ && length($$1) == 2 {print $$2; exit}' CHANGELOG.md)
PKG     ?= ./...
RUN     ?= .
COUNT   ?= 50
X       ?= charts dag editor mmedia tables
GALLERY ?= $(abspath ../gallery)
GOBIN   := $(shell go env GOPATH)/bin

# The module path, whose last element is the major version from v2 on, and the
# branch that major version is released from.
TOOLKIT := $(shell awk '$$1 == "module" {print $$2; exit}' go.mod)
MAJOR   := $(or $(filter v%,$(notdir $(TOOLKIT))),v1)
BRANCH  ?= $(if $(filter v1,$(MAJOR)),main,$(MAJOR))

# The modules released with the toolkit, by directory: their tags are named
# after these. module_path is the shell command for one's path.
NESTED = $(addprefix x/,$(X)) cmd/bellui
module_path = awk '$$1 == "module" {print $$2; exit}' $(1)/go.mod

# GLFW tests need a display. On Linux without one, run them under the
# repository's race-free Xvfb wrapper, as CI does.
ifeq ($(shell uname -s),Linux)
ifeq ($(DISPLAY),)
XVFB := ./.github/scripts/xvfb-run-safe
endif
endif

# Golden images the full test run rewrites when the renderer's output moves.
GOLDENS := internal/oksvg/testdata internal/rasterx/testdata internal/render/testdata

.PHONY: help
help: ## List the targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

##@ Build

.PHONY: cli
cli: ## Install the bellui command from this checkout into $GOPATH/bin
	cd cmd/bellui && go install .

.PHONY: build
build: ## Build every package of the main module
	go build ./...

##@ Test

.PHONY: test
test: ## Main module, as CI's Linux leg: -race -tags ci (see restore-goldens)
	$(XVFB) go test -race -tags ci ./...

.PHONY: test-gl
test-gl: ## Main module with the GL painter, under Xvfb when there is no display
	$(XVFB) go test -race -tags gl,ci ./...

.PHONY: test-mobile
test-mobile: ## Main module as the mobile driver: -tags mobile,ci
	$(XVFB) go test -race -tags mobile,ci ./...

.PHONY: test-a11y
test-a11y: ## The accessibility bridge packages, as CI runs them
	$(XVFB) go test -race -tags accessibility,ci ./internal/accessibility/... ./core/... ./internal/driver/glfw/

.PHONY: test-pkg
test-pkg: ## One package set: make test-pkg PKG=./lang/ RUN=TestLocale
	go test -race -tags ci -run '$(RUN)' $(PKG)

.PHONY: test-wasm
test-wasm: ## Packages under GOOS=js in Node: make test-wasm PKG=./internal/uidir/
	GOOS=js GOARCH=wasm go test -tags ci -exec "$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" $(PKG)

.PHONY: test-x
test-x: ## x/ modules against this checkout, as CI does: make test-x X=charts
	@set -e; for m in $$(.github/scripts/on-toolkit $(addprefix x/,$(X))); do \
		echo "== $$m"; \
		( cd $$m && cp go.mod go.mod.makebak && cp go.sum go.sum.makebak && \
		  trap 'mv go.mod.makebak go.mod; mv go.sum.makebak go.sum' EXIT && \
		  go mod edit -replace $(TOOLKIT)=../.. && \
		  $(if $(XVFB),../../$(XVFB) ,)go test -race -tags gl,ci ./... ); \
	done

.PHONY: test-cli
test-cli: ## The bellui command's module
	cd cmd/bellui && go test ./...

.PHONY: stress
stress: ## A test under full CPU load: make stress PKG=./internal/driver/embedded/ RUN=TestNoOSDriver_TouchStopsDragCoast
	@n=$$(getconf _NPROCESSORS_ONLN); echo "loading $$n cores"; \
	for i in $$(seq $$n); do timeout 600 sh -c 'while :; do :; done' & done; \
	go test -race -tags ci -count=$(COUNT) -run '$(RUN)' -v $(PKG) | grep -E '^(--- |ok|FAIL)' | sed 's/ (.*//' | sort | uniq -c; \
	kill $$(jobs -p) 2>/dev/null; wait 2>/dev/null; true

.PHONY: bench
bench: ## Benchmarks for benchstat: make bench PKG=./widget/ RUN=BenchmarkRefresh > new.txt
	go test -tags ci -run '^$$' -bench '$(RUN)' -benchmem -count=$(COUNT) $(PKG)

.PHONY: restore-goldens
restore-goldens: ## Undo golden images a test run rewrote (discards any change to them)
	git checkout -- $(GOLDENS)

##@ Lint (what Static Analysis checks)

.PHONY: fmt
fmt: ## Rewrite files with gofumpt and goimports
	$(GOBIN)/gofumpt -w .
	$(GOBIN)/goimports -w .

.PHONY: fmt-check
fmt-check: ## Report unformatted files, as CI does
	@out="$$($(GOBIN)/gofumpt -l . ; $(GOBIN)/goimports -l .)"; \
	if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

.PHONY: vet
vet: ## go vet the main module
	go vet ./...

.PHONY: staticcheck
staticcheck: ## staticcheck, with and without -tags gl
	$(GOBIN)/staticcheck ./...
	$(GOBIN)/staticcheck -tags gl ./...

.PHONY: cyclo
cyclo: ## gocyclo over 30, with CI's exclusions
	$(GOBIN)/gocyclo -over 30 -ignore 'internal/oksvg|internal/rasterx|internal/render|^x/' .

.PHONY: changelog
changelog: ## Validate the changelog fragments of both changelogs
	go run ./hack/changelog check

.PHONY: lint
lint: fmt-check vet cyclo changelog ## fmt-check, vet, cyclo and changelog (staticcheck: make staticcheck)

.PHONY: tools
tools: ## Install the lint tools CI uses
	go install mvdan.cc/gofumpt@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install github.com/fzipp/gocyclo/cmd/gocyclo@latest
	go install golang.org/x/perf/cmd/benchstat@latest

##@ CI (start it by hand, e.g. to rerun)

.PHONY: ci
ci: ## Start CI by hand on the pushed branch: make ci, or make ci REF=main
	.github/scripts/ci-run $(REF)

##@ Release check (hack/releasecheck)

.PHONY: release-setup
release-setup: ## Build what the checks open: make release-setup P=android
	go run ./hack/releasecheck setup -platform $(P) -gallery $(GALLERY) -run

.PHONY: release-run
release-run: ## Walk through the checks and write a report: make release-run P=web
	go run ./hack/releasecheck run -platform $(P)

.PHONY: release-compare
release-compare: ## macOS: list the captures that changed since the last release (moves the mouse)
	go run ./hack/releasecheck compare -gallery $(GALLERY)

.PHONY: release-packages
release-packages: ## Package both apps and check the result: make release-packages P=android
	go run ./hack/releasecheck packages -platform $(P) -gallery $(GALLERY)

.PHONY: release-list
release-list: ## Write the whole checklist to release-validation-$(VERSION).md
	go run ./hack/releasecheck list > release-validation-$(VERSION).md
	@echo "wrote release-validation-$(VERSION).md"

.PHONY: release-embedded
release-embedded: ## Drive the embedded driver with a screen in memory (check ED-08)
	@d=$$(mktemp -d) && go run -tags no_animations ./hack/releasecheck/embedded $$d

.PHONY: release-web
release-web: ## Walk the companion app in Chrome and list the web checks left to a person
	go run ./hack/releasecheck web

.PHONY: release-app
release-app: ## Run the companion app on the desktop
	go run ./hack/releasecheck/app

.PHONY: release-app-a11y
release-app-a11y: ## Run the companion app with the screen-reader bridges
	go run -tags accessibility ./hack/releasecheck/app

.PHONY: release-app-web
release-app-web: cli ## Serve the companion app at http://localhost:8081
	cd hack/releasecheck/app && bellui serve --http-port 8081

.PHONY: gallery
gallery: ## Run the gallery built from this checkout (after release-setup)
	cd $(GALLERY) && go run .

.PHONY: gallery-web
gallery-web: cli ## Serve the gallery built from this checkout at http://localhost:8080
	cd $(GALLERY) && bellui serve

##@ Release (docs/RELEASING.md)

# A version's major must be the module path's, or go refuses the tag. The
# default VERSION is the changelog's newest section, which on a new major
# version's branch is still a release of the one before.
.PHONY: release-version
release-version:
	@case "$(VERSION)" in $(MAJOR).*) ;; *) \
		echo "$(VERSION) can't be a version of $(TOOLKIT): name a $(MAJOR) one with VERSION="; exit 1;; esac

# The same holds for each nested module, which has its own path. One not yet
# moved to this major version can be neither pinned nor tagged (#2151).
.PHONY: release-modules
release-modules: ## Check that each x/ module and cmd/bellui is on this major version
	@on=" $$(.github/scripts/on-toolkit $(NESTED) 2>/dev/null | xargs) "; fail=0; for m in $(NESTED); do \
		p=$$($(call module_path,$$m)); \
		case "$$on" in *" $$m "*) ;; *) echo "NOT READY: $$m does not require $(TOOLKIT)"; fail=1;; esac; \
		major=$$(echo "$$p" | sed -nE 's#.*/(v[0-9]+)$$#\1#p'); \
		[ "$${major:-v1}" = $(MAJOR) ] || { echo "NOT READY: $$m is $$p, which can't have a $(MAJOR) tag"; fail=1; }; \
	done; exit $$fail

.PHONY: release-status
release-status: ## Open milestone items, open PRs and the release branch's CI
	gh issue list --milestone $(VERSION) --state open
	gh pr list --state open --base $(BRANCH)
	gh run list --branch $(BRANCH) --limit 8

.PHONY: release-changelog
release-changelog: release-version ## Step 1: fold changelog.d into CHANGELOG.md (deletes the fragments); needs VERSION=
	@# The default is the newest section there is, so it would be added twice.
	@case "$(origin VERSION)" in "command line"|environment*) ;; *) \
		echo "name the new release: make release-changelog VERSION=$(MAJOR).x.y"; exit 1;; esac
	go run ./hack/changelog release $(VERSION)
	@go run ./hack/changelog release -C cmd/bellui $(VERSION) || \
		echo "# cmd/bellui: write its $(VERSION) section by hand (docs/RELEASING.md, step 1)"

.PHONY: release-tag-commands
release-tag-commands: release-version release-modules ## Steps 3 and 5: print the tag commands (does not run them)
	@echo "# 3. main module, once $(BRANCH)'s CI is green on the commit:"
	@echo "git tag -a $(VERSION) -m \"$(VERSION)\" && git push origin $(VERSION)"
	@echo "# 5. x/ modules and cmd/bellui, after release-pins is committed and pushed:"
	@for m in $(NESTED); do echo "git tag -a \"$$m/$(VERSION)\" -m \"$$m $(VERSION)\" && git push origin \"$$m/$(VERSION)\""; done
	@git fetch -q origin --tags; for t in $(addsuffix /$(VERSION),$(NESTED)); do \
		if git rev-parse -q --verify "refs/tags/$$t" >/dev/null; then echo "# WARNING: $$t already exists; give that module the next free version"; fi; \
	done

# A machine whose GOPRIVATE covers github.com/belluikit/* (the maintainer's
# does) fetches these modules straight from GitHub, so go list and go get
# there say nothing about proxy.golang.org, which is where a consumer gets
# them (#1463). These targets ask the public proxy directly. Asking it for a
# version is also what makes it fetch that version and add it to the index
# pkg.go.dev reads.
define proxy_check
	@fail=0; for m in $(1); do \
		p=$$($(call module_path,$$m)); \
		if out=$$(curl -fsS "https://proxy.golang.org/$$p/@v/$(VERSION).info" 2>&1); then \
			echo "served: $$p@$(VERSION) $$out"; \
		else echo "NOT SERVED: $$p@$(VERSION): $$out"; fail=1; fi; \
	done; exit $$fail
endef

.PHONY: release-proxy
release-proxy: release-version ## Step 3: check proxy.golang.org serves the main module's $(VERSION)
	$(call proxy_check,.)

.PHONY: release-proxy-modules
release-proxy-modules: release-version release-modules ## Step 5: check proxy.golang.org serves $(VERSION) of each x/ module and cmd/bellui
	$(call proxy_check,$(NESTED))

# In a module with a single main package, a plain `go build ./...` writes the
# program next to its source, and `git add -A` then commits it (#2096). Hence
# -o /dev/null, which still compiles and links everything. The second loop is
# the modules nested in the x/ ones: probes and examples.
.PHONY: release-pins
release-pins: release-version release-modules ## Step 4: move the x/ and cmd/bellui pins to the tagged $(VERSION) and verify each
	@set -e; for m in $(NESTED); do \
		echo "== $$m"; \
		( cd $$m && go get $(TOOLKIT)@$(VERSION) && go mod tidy && \
		  go build -o /dev/null ./... && go vet ./... && go test ./... ); \
	done
	@set -e; for d in $$(find $(addprefix x/,$(X)) -mindepth 2 -name go.mod -exec dirname {} \; | sort); do \
		echo "== $$d"; \
		( cd $$d && go mod tidy && go build -o /dev/null ./... && go vet ./... ); \
	done
	@case " $(X) " in *" editor "*) echo "== x/editor/examples/wasm (js/wasm)"; \
		cd x/editor/examples/wasm && CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -o /dev/null ./... ;; esac

# The smoke check resolves everything as a consumer without GOPRIVATE does:
# - through the public proxy alone. With no ",direct" fallback, a module the
#   proxy cannot serve fails the check instead of being fetched from GitHub.
# - with GOPRIVATE, GONOPROXY and GONOSUMDB empty. GOENV=off is what makes
#   them empty: otherwise an empty value falls back to what `go env -w` stored,
#   which is where the maintainer's GOPRIVATE lives. A pattern that matches
#   nothing is not the same thing. Any non-empty GONOPROXY makes the go command
#   look in the module cache before the proxy, and that breaks installing the
#   command once bellui is cached (#1469, golang/go#58116).
#   GOENV=off also drops the stored GOCACHE, so it is passed through.
# - into an empty module cache, since a cached module is never asked for
#   again. The cache sits beside the smoke module, not in it, or go mod tidy
#   reads it as the module's own packages.
# The command is installed after the build, with bellui already in the cache,
# because that is the order a consumer meets.
SMOKE_ENV = GOENV=off GOCACHE=$(shell go env GOCACHE) GOPRIVATE= GONOPROXY= GONOSUMDB= \
	GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org

.PHONY: release-smoke
release-smoke: release-version ## Step 6: build a fresh consumer of $(VERSION), resolved through proxy.golang.org
	@cli=$$($(call module_path,cmd/bellui)); d=$$(mktemp -d); echo "in $$d/smoke"; mkdir $$d/smoke && cd $$d/smoke && \
	export $(SMOKE_ENV) GOMODCACHE=$$d/modcache && trap 'go clean -modcache' EXIT && \
	go mod init smoke >/dev/null 2>&1 && \
	printf '%s\n' 'package main' 'import (' '	"$(TOOLKIT)"' '	"$(TOOLKIT)/app"' \
		'	"$(TOOLKIT)/widget"' ')' 'func main() {' '	a := app.New()' '	w := a.NewWindow("smoke")' \
		'	w.SetContent(widget.NewLabel("hello"))' '	bellui.ShowAndRun(w)' '}' > main.go && \
	go mod edit -require=$(TOOLKIT)@$(VERSION) && go mod tidy && go build . && echo "smoke build ok" && \
	GOBIN=$$d/bin go install $$cli@$(VERSION) && "$$d/bin/bellui" version && \
	echo "$$cli@$(VERSION) installs"
