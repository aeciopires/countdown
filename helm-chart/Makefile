# Helm chart tasks. Requires Helm 4 and helm-docs, both pinned in ../mise.toml
# (install them with `make install-deps`).

SHELL := /bin/bash
.DEFAULT_GOAL := help

ROOT_DIR := $(abspath ..)

MISE := $(shell command -v mise 2>/dev/null)
RUN  := $(if $(MISE),$(MISE) exec --,)
HELM := $(RUN) helm

RELEASE   ?= countdown
NAMESPACE ?= countdown

.PHONY: help check-deps install-deps check-helm lint template package gen-docs

help: ## Show this help
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

check-deps: ## Check OS, Docker/Compose and the tools pinned in mise.toml
	@bash "$(ROOT_DIR)/scripts/deps.sh" check

install-deps: ## Install mise and the tools pinned in mise.toml
	@bash "$(ROOT_DIR)/scripts/deps.sh" install

check-helm: # Fail if the helm binary in use is not Helm 4
	@$(HELM) version --template '{{.Version}}' 2>/dev/null | grep -Eq '^v4\.' || \
		{ echo "[ERROR] Helm 4 is required (found: $$($(HELM) version --short 2>/dev/null || echo none)). Run 'make install-deps'."; exit 1; }

lint: check-helm ## Lint the chart (default values and all optional features enabled)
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

package: check-helm lint ## Package the chart into packages/
	$(HELM) package . -d packages

gen-docs: ## Regenerate README.md from values.yaml and README.md.gotmpl
	$(RUN) helm-docs
