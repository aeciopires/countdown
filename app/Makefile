#---------------------------
# VARIABLES
#---------------------------

# Single source of truth: the VERSION file in the repository root.
# To release a new version run "make set-version NEW_VERSION=X.Y.Z" in the root.
## Version of the application and tag of the Docker image (read from ../VERSION)
VERSION ?= $(shell ../scripts/version.sh get)
ifeq ($(strip $(VERSION)),)
$(error Invalid or missing ../VERSION file. See scripts/version.sh)
endif

## Name of the application, binary and local container
APP_NAME     ?= countdown
## Docker image repository
IMAGE_REPO   ?= aeciopires/$(APP_NAME)
BIN_FILE     := bin/$(APP_NAME)
## Port of the application (run)
PORT         ?= 8080
## Log format of the application (run): json or text
LOG_FORMAT   ?= json
## docker buildx builder used by image
BUILDER_NAME ?= multi-platform-builder

# Platforms supported. Reference: https://docs.docker.com/build/building/multi-platform/
## Platforms of the multi-arch image built by image
SUPPORTED_PLATFORMS ?= linux/amd64,linux/arm/v6,linux/arm/v7,linux/arm64

# Works on Ubuntu (/bin/bash) and macOS (/bin/bash 3.2); recipes don't rely on .ONESHELL.
SHELL := /bin/bash
.DEFAULT_GOAL := help

ROOT_DIR := $(abspath ..)

# Run tools through mise when it is available, so the versions pinned in ../mise.toml are used
# even if mise is not activated in the current shell.
MISE := $(shell command -v mise 2>/dev/null)
RUN  := $(if $(MISE),$(MISE) exec --,)

# References about docker buildx:
# https://docs.docker.com/build/building/multi-platform/
# https://docs.docker.com/reference/cli/docker/buildx/build

.PHONY: help check-deps install-deps deps update-deps fmt vet lint test build run clean \
	image image-local scan up down logs recreate

#---------------------------
# MAIN
#---------------------------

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
		/^[a-zA-Z0-9_.-]+:.*## / { printf "  \033[36m%-21s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@awk '/^## / { desc = substr($$0, 4); next } \
		/^[A-Z_][A-Z0-9_]* *[?]=/ && desc != "" { n = split($$0, kv, / *[?]= */); def = (n > 1 && kv[2] != "") ? kv[2] : "empty"; \
			if (def ~ /[$$][(](shell|if) /) def = "computed, see the Makefile"; \
			if (!found++) printf "\n\033[1mVariables (override with make TARGET VAR=value)\033[0m\n"; \
			printf "  \033[36m%-21s\033[0m %s (default: %s)\n", kv[1], desc, def } \
		{ desc = "" }' $(MAKEFILE_LIST)
	@printf "\nUsage: make \033[36mTARGET\033[0m [VAR=value]\n"

check-deps: ## Check OS, Docker/Compose and the tools pinned in mise.toml
	@bash "$(ROOT_DIR)/scripts/deps.sh" check

install-deps: ## Install mise and the tools pinned in mise.toml (Docker is installed separately)
	@bash "$(ROOT_DIR)/scripts/deps.sh" install

deps: ## Download Go modules
	$(RUN) go mod download

update-deps: ## Update Go modules to their latest minor/patch versions
	$(RUN) go get -u ./...
	$(RUN) go mod tidy

##@ Quality

fmt: ## Format Go code
	$(RUN) gofmt -s -w .

vet: ## Run go vet
	$(RUN) go vet ./...

lint: vet ## Run go vet + golangci-lint
	$(RUN) golangci-lint run ./...

# The race detector (-race) needs cgo, that is, a C compiler such as gcc or clang.
# "go env CGO_ENABLED" prints 0 when there is no C compiler: then the tests run
# without -race and a warning is shown (install gcc to enable it).
test: ## Run tests (with the race detector when a C compiler is available)
	@if [ "$$($(RUN) go env CGO_ENABLED)" = "1" ]; then race="-race"; else \
	  race=""; echo "[WARN] cgo is disabled (no C compiler such as gcc): running the tests without -race"; fi; \
	echo "go test $$race -count=1 ./..."; \
	$(RUN) go test $$race -count=1 ./...

##@ Build and run locally

build: deps ## Build the binary into bin/
	CGO_ENABLED=0 $(RUN) go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o $(BIN_FILE) .

run: build ## Build and run the binary locally (logs in JSON; LOG_FORMAT=text for human-readable)
	PORT=$(PORT) LOG_FORMAT=$(LOG_FORMAT) ./$(BIN_FILE)

clean: ## Remove the built binary
	rm -f $(BIN_FILE)

##@ Docker image

image: ## Build and push the multi-arch image (:VERSION and :latest), then scan it with Trivy
	@test -f Dockerfile || { echo "[ERROR] File not found: Dockerfile"; exit 1; }
	@command -v docker >/dev/null || { echo "[ERROR] docker not found. Run 'make check-deps'."; exit 1; }
	@echo "Logging in to Docker Hub (skip with Ctrl+C if you are already logged in)..."
	docker login
	docker buildx inspect $(BUILDER_NAME) >/dev/null 2>&1 || \
		docker buildx create --name $(BUILDER_NAME) --platform="$(SUPPORTED_PLATFORMS)"
	docker buildx build --builder $(BUILDER_NAME) --push \
		--platform="$(SUPPORTED_PLATFORMS)" \
		--build-arg VERSION=$(VERSION) \
		-t "$(IMAGE_REPO):$(VERSION)" \
		-t "$(IMAGE_REPO):latest" .
	$(MAKE) scan

image-local: ## Build the image only for the current platform and load it into the local Docker
	docker buildx build --load --build-arg VERSION=$(VERSION) -t "$(IMAGE_REPO):$(VERSION)" .

scan: ## Scan the image with Trivy
	$(RUN) trivy image --severity HIGH,CRITICAL "$(IMAGE_REPO):$(VERSION)"

##@ Local container

up: ## Run the image locally as a container named $(APP_NAME)
	docker run -d -p $(PORT):8080 --rm --name $(APP_NAME) "$(IMAGE_REPO):$(VERSION)"
	$(MAKE) logs

down: ## Stop the local container
	-docker stop $(APP_NAME)

logs: ## Follow the local container logs
	docker logs -f $(APP_NAME)

recreate: ## Restart the local container
	$(MAKE) down
	$(MAKE) up
