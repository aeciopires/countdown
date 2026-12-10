# Helm chart tasks. Requires Helm 4 and helm-docs, both pinned in ../mise.toml
# (install them with `make install-deps`).

SHELL := /bin/bash
.DEFAULT_GOAL := help

ROOT_DIR := $(abspath ..)

MISE := $(shell command -v mise 2>/dev/null)
RUN  := $(if $(MISE),$(MISE) exec --,)
HELM := $(RUN) helm

## Release name used by template
RELEASE   ?= countdown
## Namespace used by template
NAMESPACE ?= countdown

.PHONY: help check-deps install-deps check-helm check-version test lint template package gen-docs

##@ General

# Self-documented help. To show a new target in the help, add a comment
# starting with "##" on the line of the target ("target: ## Description").
# "##@ Name" starts a new section. Variables that can be overridden from the
# command line are documented with a "## Description" line just above the
# "VAR ?= value" line (a comment on the same line would add spaces to the
# value). Plain explanations use a single "#".
help: ## Show this help
	@awk 'BEGIN { FS = ":.*## " } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5); next } \
		/^[a-zA-Z0-9_.-]+:.*## / { printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@awk '/^## / { desc = substr($$0, 4); next } \
		/^[A-Z_][A-Z0-9_]* *[?]=/ && desc != "" { n = split($$0, kv, / *[?]= */); def = (n > 1 && kv[2] != "") ? kv[2] : "empty"; \
			if (def ~ /[$$][(](shell|if) /) def = "computed, see the Makefile"; \
			if (!found++) printf "\n\033[1mVariables (override with make TARGET VAR=value)\033[0m\n"; \
			printf "  \033[36m%-14s\033[0m %s (default: %s)\n", kv[1], desc, def } \
		{ desc = "" }' $(MAKEFILE_LIST)
	@printf "\nUsage: make \033[36mTARGET\033[0m [VAR=value]\n"

check-deps: ## Check OS, Docker/Compose and the tools pinned in mise.toml
	@bash "$(ROOT_DIR)/scripts/deps.sh" check

install-deps: ## Install mise and the tools pinned in mise.toml
	@bash "$(ROOT_DIR)/scripts/deps.sh" install

check-helm: # Fail if the helm binary in use is not Helm 4
	@$(HELM) version --template '{{.Version}}' 2>/dev/null | grep -Eq '^v4\.' || \
		{ echo "[ERROR] Helm 4 is required (found: $$($(HELM) version --short 2>/dev/null || echo none)). Run 'make install-deps'."; exit 1; }

##@ Chart

lint: check-helm check-version ## Lint the chart (default values and all optional features enabled)
	$(HELM) lint --strict .
	$(HELM) lint --strict . \
		--set autoscaling.enabled=true \
		--set pdb.enabled=true \
		--set grafanaDashboards.enabled=true \
		--set opentelemetry.enabled=true \
		--set opentelemetry.endpoint=http://alloy.monitoring:4318 \
		--set serviceMonitor.enabled=true \
		--set ingress.enabled=true \
		--set 'ingress.hosts[0].host=countdown.example.com' \
		--set 'ingress.hosts[0].paths[0].path=/' \
		--set 'ingress.hosts[0].paths[0].pathType=Prefix'

template: check-helm ## Render the templates locally
	$(HELM) template $(RELEASE) . -n $(NAMESPACE)

check-version: ## Check that appVersion matches ../VERSION and image.tag is empty
	@../scripts/version.sh check

# The rendered image must be "<repository>:<VERSION>" (image.tag defaults to appVersion).
test: check-helm check-version ## Render the chart and check the image tag against ../VERSION
	@version="$$(../scripts/version.sh get)"; \
	image="$$($(HELM) template $(RELEASE) . -n $(NAMESPACE) | awk '$$1 == "image:" { gsub(/"/, "", $$2); print $$2; exit }')"; \
	if [ "$$image" != "aeciopires/countdown:$$version" ]; then \
	  echo "[ERROR] rendered image is '$$image', expected 'aeciopires/countdown:$$version'"; exit 1; \
	fi; \
	echo "[OK] rendered image: $$image"

package: check-helm lint ## Package the chart into packages/
	$(HELM) package . -d packages

gen-docs: ## Regenerate README.md from values.yaml and README.md.gotmpl
	$(RUN) helm-docs
