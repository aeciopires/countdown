# Root Makefile: dependency management and shortcuts for app/ and helm-chart/.
# Works with GNU make 3.81+ (default on macOS) and 4.x (Ubuntu).

SHELL := /bin/bash
.DEFAULT_GOAL := help

ROOT_DIR := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))

.PHONY: help check-deps install-deps version set-version check-version \
	app-build app-test app-lint app-run app-image \
	chart-lint chart-test chart-template chart-docs chart-package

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
		/^[a-zA-Z0-9_.-]+:.*## / { printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@awk '/^## / { desc = substr($$0, 4); next } \
		/^[A-Z_][A-Z0-9_]* *[?]=/ && desc != "" { n = split($$0, kv, / *[?]= */); def = (n > 1 && kv[2] != "") ? kv[2] : "empty"; \
			if (def ~ /[$$][(](shell|if) /) def = "computed, see the Makefile"; \
			if (!found++) printf "\n\033[1mVariables (override with make TARGET VAR=value)\033[0m\n"; \
			printf "  \033[36m%-16s\033[0m %s (default: %s)\n", kv[1], desc, def } \
		{ desc = "" }' $(MAKEFILE_LIST)
	@printf "\nUsage: make \033[36mTARGET\033[0m [VAR=value]\n"

check-deps: ## Check OS, base packages, Docker/Compose and the tools pinned in mise.toml
	@bash "$(ROOT_DIR)/scripts/deps.sh" check

install-deps: ## Install base packages, mise and the tools pinned in mise.toml (Docker is installed separately)
	@bash "$(ROOT_DIR)/scripts/deps.sh" install

##@ Version (single source of truth: the VERSION file)

version: ## Print the app version (VERSION file)
	@$(ROOT_DIR)/scripts/version.sh get

## New app version for set-version (X.Y.Z, without the "v" prefix)
NEW_VERSION ?=

set-version: ## Write NEW_VERSION in VERSION and update the chart appVersion and the docs
	@test -n "$(NEW_VERSION)" || { echo "[ERROR] Usage: make set-version NEW_VERSION=X.Y.Z"; exit 1; }
	@$(ROOT_DIR)/scripts/version.sh set $(NEW_VERSION)

check-version: ## Check that the chart, CHANGELOG and docs match the VERSION file
	@$(ROOT_DIR)/scripts/version.sh check

##@ Application (app/)

app-build: ## Build the Go binary (app/bin/countdown)
	@$(MAKE) -C app build

app-test: ## Run Go tests
	@$(MAKE) -C app test

app-lint: ## Run go vet + golangci-lint
	@$(MAKE) -C app lint

app-run: ## Run the app locally on :8080
	@$(MAKE) -C app run

app-image: ## Build/push the multi-arch Docker image and scan it with Trivy
	@$(MAKE) -C app image

##@ Helm chart (helm-chart/)

chart-lint: ## Lint the Helm chart (and check appVersion against VERSION)
	@$(MAKE) -C helm-chart lint

chart-test: ## Render the Helm chart and check the image tag against VERSION
	@$(MAKE) -C helm-chart test

chart-template: ## Render the Helm chart templates locally
	@$(MAKE) -C helm-chart template

chart-docs: ## Regenerate helm-chart/README.md with helm-docs
	@$(MAKE) -C helm-chart gen-docs

chart-package: ## Package the Helm chart into helm-chart/packages/
	@$(MAKE) -C helm-chart package

##@ Observability stack
# Local stack: Grafana, Prometheus, Loki, Tempo, Jaeger and Alloy (see docs/09-observability-stack.md)

# The app version comes from the VERSION file (single source of truth)
COMPOSE = COUNTDOWN_VERSION=$$($(ROOT_DIR)/scripts/version.sh get) docker compose -f $(ROOT_DIR)/observability/docker-compose.yml

obs-up: ## Start the observability stack + app (Grafana http://localhost:3000)
	$(COMPOSE) up -d --build
	@echo ""
	@echo "  App ........ http://localhost:8080"
	@echo "  Grafana .... http://localhost:3000   (dashboards in folder 'Countdown')"
	@echo "  Prometheus . http://localhost:9090"
	@echo "  Jaeger ..... http://localhost:16686"
	@echo "  Alloy ...... http://localhost:12345"
	@echo "  Loki API ... http://localhost:3100   Tempo API ... http://localhost:3200"

obs-down: ## Stop the observability stack (keeps data volumes)
	$(COMPOSE) down

obs-clean: ## Stop the observability stack and delete its data volumes
	$(COMPOSE) down -v

obs-ps: ## Show the status of the observability stack
	$(COMPOSE) ps

obs-logs: ## Follow the logs of the observability stack (SERVICE=<name> to filter)
	$(COMPOSE) logs -f $(SERVICE)

obs-config: ## Validate the docker compose file
	$(COMPOSE) config --quiet && echo "docker-compose.yml is valid"

obs-versions: ## Show the latest released versions of the stack images
	@for repo in grafana/grafana grafana/loki grafana/tempo prom/prometheus jaegertracing/jaeger grafana/alloy curlimages/curl; do \
		latest=$$(curl -fsSL "https://hub.docker.com/v2/repositories/$$repo/tags?page_size=100&ordering=last_updated" | \
			grep -oE '"name":"v?[0-9]+\.[0-9]+\.[0-9]+"' | cut -d'"' -f4 | sort -V | tail -n1); \
		printf "  %-22s %s\n" "$$repo" "$$latest"; \
	done
	@echo "Pinned versions: observability/.env"

.PHONY: obs-up obs-down obs-clean obs-ps obs-logs obs-config obs-versions
