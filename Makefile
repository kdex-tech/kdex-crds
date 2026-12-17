# Setting SHELL to bash allows bash commands to be executed by recipes.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: generate manifests

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk command is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: manifests
manifests: controller-gen ## Generate WebhookConfiguration, ClusterRole and CustomResourceDefinition objects.
	$(CONTROLLER_GEN) rbac:roleName=manager-role crd webhook paths="./api/..." output:crd:artifacts:config=config/crd/bases

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./api/..."
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./configuration/..."

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: test
TEST_PKGS ?= $(shell go list ./... | grep -v /e2e)
TEST_ARGS ?=

test: manifests generate fmt vet ## Run tests.
ifeq ($(DEBUG),true)
	dlv test $(TEST_PKGS) --headless --listen=:2345 --api-version=2 -- $(TEST_ARGS)
else
	go test $(TEST_PKGS) -coverprofile cover.out $(TEST_ARGS)
endif

.PHONY: coverage
coverage: test ## Generate and view test coverage report.
	@echo "--> Generating coverage report"
	go tool cover -html=cover.out -o cover.html
	@echo "--> Coverage report generated at file://$$(pwd)/cover.html"

## Detect Kubernetes version from go.mod (v0.x.y -> 1.x)
K8S_VERSION_MINOR := $(shell grep "k8s.io/api v" go.mod | head -n 1 | awk '{print $$2}' | sed 's/v0\.\([0-9]*\)\..*/\1/')
K8S_VERSION := 1.$(K8S_VERSION_MINOR)

.PHONY: docs
docs: generate crd-ref-docs ## Generate CRD reference documentation.
	@echo "Updating kubernetesVersion to $(K8S_VERSION) in crd-ref-docs-config.yaml"
	@sed -i 's/kubernetesVersion: [0-9.]*/kubernetesVersion: $(K8S_VERSION)/' crd-ref-docs-config.yaml
	$(CRD_REF_DOCS) --source-path=api/v1alpha1 --config=crd-ref-docs-config.yaml --renderer=markdown --output-path=CRD_REFERENCE.md

# golangci-lint type-checks against the Go toolchain it runs under, and only
# understands what the Go that built it does: a binary cached in bin/ by one
# toolchain panics ("file requires newer Go version") or fails to type-check
# ("export data version N is greater than maximum supported") under a newer
# one, such as a workstation's default Go running ahead of go.mod's
# (kdex-tech/nexus-manager#71). Lint under go.mod's go version, as CI does
# (setup-go reads go.mod), so any golangci-lint built with that Go or later
# works whatever the default Go is.
#
# The name comes from go.mod's toolchain line if it has one, else its go line;
# a go line without a patch ("go 1.26") names the language, not a toolchain,
# so it lints under that release's first toolchain (go1.26.0). With neither,
# it lints under the local Go and says so.
#
# A first run with a default Go other than that toolchain downloads it from
# the Go proxy; offline, without it cached, use LINT_GOTOOLCHAIN=local.
LINT_GOMOD_TOOLCHAIN := $(shell awk '$$1 == "toolchain" { t = $$2 } $$1 == "go" { g = $$2 } \
	END { if (t != "") print t; else if (g ~ /^[0-9]+\.[0-9]+$$/) print "go" g ".0"; else if (g != "") print "go" g }' go.mod 2>/dev/null)
LINT_GOTOOLCHAIN ?= $(or $(LINT_GOMOD_TOOLCHAIN),$(warning no go version found in go.mod; linting under the local Go)local)
lint lint-fix lint-config: export GOTOOLCHAIN = $(LINT_GOTOOLCHAIN)

.PHONY: lint
lint: golangci-lint ## Run golangci-lint linter
	$(GOLANGCI_LINT) run

.PHONY: lint-fix
lint-fix: golangci-lint modernizer-fix ## Run golangci-lint linter and perform fixes
	$(GOLANGCI_LINT) run --fix

.PHONY: lint-config
lint-config: golangci-lint ## Verify golangci-lint linter configuration
	$(GOLANGCI_LINT) config verify

.PHONY: modernizer
modernizer: ## Run modernizer
	go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@latest -test ./...

.PHONY: modernizer-fix
modernizer-fix: ## Run modernizer and perform fixes
	go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@latest -fix ./...

.PHONY: build-installer
build-installer: manifests generate kustomize ## Generate a consolidated YAML with CRDs and deployment.
	mkdir -p dist
	"$(KUSTOMIZE)" build config/default > dist/install.yaml

##@ Deployment

ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: manifests kustomize ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crd | $(KUBECTL) apply -f -

.PHONY: uninstall
uninstall: manifests kustomize ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/crd | $(KUBECTL) delete --ignore-not-found=$(ignore-not-found) -f -

##@ Dependencies

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

## Tool Binaries
KUBECTL ?= kubectl
KIND ?= kind
KUSTOMIZE ?= $(LOCALBIN)/kustomize
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
CRD_REF_DOCS ?= $(LOCALBIN)/crd-ref-docs
GOLANGCI_LINT = $(LOCALBIN)/golangci-lint

## Tool Versions
#https://github.com/kubernetes-sigs/kustomize/releases/latest
KUSTOMIZE_VERSION ?= v5.8.1
# https://github.com/kubernetes-sigs/controller-tools/releases/latest
CONTROLLER_TOOLS_VERSION ?= v0.20.1
# https://github.com/elastic/crd-ref-docs/releases/latest
CRD_REF_DOCS_VERSION ?= v0.3.0
# https://github.com/golangci/golangci-lint/releases/latest
# Keep in lockstep with the golangci-lint-action `version:` in
# .github/workflows/ci.yml -- CI installs the linter from the action,
# NOT from this variable, so a bump here alone changes nothing in CI
# and a config key the older version rejects fails the build.
GOLANGCI_LINT_VERSION ?= v2.13.2

.PHONY: kustomize
kustomize: $(KUSTOMIZE) ## Download kustomize locally if necessary.
$(KUSTOMIZE): $(LOCALBIN)
	$(call go-install-tool,$(KUSTOMIZE),sigs.k8s.io/kustomize/kustomize/v5,$(KUSTOMIZE_VERSION))

.PHONY: controller-gen
controller-gen: $(CONTROLLER_GEN) ## Download controller-gen locally if necessary.
$(CONTROLLER_GEN): $(LOCALBIN)
	$(call go-install-tool,$(CONTROLLER_GEN),sigs.k8s.io/controller-tools/cmd/controller-gen,$(CONTROLLER_TOOLS_VERSION))

.PHONY: crd-ref-docs
crd-ref-docs: $(CRD_REF_DOCS) ## Download crd-ref-docs locally if necessary.
$(CRD_REF_DOCS): $(LOCALBIN)
	$(call go-install-tool,$(CRD_REF_DOCS),github.com/elastic/crd-ref-docs,$(CRD_REF_DOCS_VERSION))

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint locally if necessary.
$(GOLANGCI_LINT): $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))

# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary
# $2 - package url which can be installed
# $3 - specific version of package
define go-install-tool
@[ -f "$(1)-$(3)" ] && [ "$$(readlink -- "$(1)" 2>/dev/null)" = "$(1)-$(3)" ] || { \
set -e; \
package=$(2)@$(3) ;\
echo "Downloading $${package}" ;\
rm -f $(1) ;\
GOBIN=$(LOCALBIN) go install $${package} ;\
mv $(1) $(1)-$(3) ;\
} ;\
ln -sf $$(realpath $(1)-$(3)) $(1)
endef
