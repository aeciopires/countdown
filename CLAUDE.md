# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository overview

This repo contains two independently versioned pieces:

- `app/` — a stateless Go web app (a countdown timer) with the frontend embedded in the binary.
- `helm-chart/` — a Helm chart that deploys the `app/` Docker image to Kubernetes.

They ship separately: `app/Makefile` builds/pushes the Docker image (`aeciopires/countdown:<VERSION>`), while `helm-chart/Chart.yaml`'s `version` and `image.tag` in `helm-chart/values.yaml` are bumped independently to point at a given image tag.

## Commands

### App (Go backend, run from `app/`)

- `go run main.go` — run locally (needs Go 1.25+). Serves on `:8080`, or `$PORT` if set.
- `make build` — updates deps (`go get -u`, `go mod download`), builds `bin/countdown`, and runs it.
- `make clean` — removes the built binary.
- `make image` — builds and pushes a multi-arch image (`linux/amd64,arm/v6,arm/v7,arm64`) via `docker buildx`, tags `:${VERSION}` and `:latest`, then runs a Trivy scan. Interactive: prompts for Docker Hub credentials. Bump `VERSION` in `app/Makefile` before releasing.
- `make up` / `make down` / `make logs` / `make recreate` — run/stop/tail/restart the built image locally as a container named `countdown`.

There is no test suite (`*_test.go`) and no linter config in this repo.

### Helm chart (run from `helm-chart/`)

All targets shell out to Dockerized `helm`/`helm-docs`, so no local install is required.

- `make lint` — `helm lint .`
- `make package` — packages the chart into `helm-chart/packages/`.
- `make gen-docs` — regenerates `helm-chart/README.md` from `values.yaml` comments (`# --`) and `README.md.gotmpl` via `helm-docs`. Run this after any `values.yaml` change instead of hand-editing the parameter table.

Manual install/dry-run (see `helm-chart/README.md`):
```bash
helm upgrade --install countdown -f countdown/values.yaml countdown/ -n countdown --create-namespace --dry-run
```

## Architecture

### App

`app/main.go` is a single-file server built on `net/http` and `embed`:
- `//go:embed static` embeds `app/static/` (plain HTML/CSS/vanilla JS, no build step) directly into the binary; `fs.Sub` exposes it at `/`.
- `/health` returns a plain `200 OK` (used by k8s probes — see `readinessProbe`/`livenessProbe` in the chart).
- `/metrics` exposes Prometheus metrics via `promhttp.Handler()` (default registry + Go/process collectors).
- The root file handler is wrapped by the `instrument` middleware, which increments the `countdown_processed_ops_total` counter (registered via `promauto`) on every request.

`app/Dockerfile` is a multi-stage build: `golang:1.25-alpine` compiles a `CGO_ENABLED=0` static binary for `$TARGETOS/$TARGETARCH`, then the final stage is `FROM scratch` copying only the binary and `static/` — keep this in mind if adding dependencies that need CGO or a non-scratch base (e.g. certs, timezone data).

### Helm chart

Standard Deployment/Service/Ingress chart with several optional, flag-gated resources in `helm-chart/templates/`:
- `hpa.yaml`, `pdb.yaml` — gated by `autoscaling.enabled` / `pdb.enabled`.
- `servicemonitor.yaml` — Prometheus Operator scrape config for `/metrics`, gated by `serviceMonitor.enabled`.
- `gcp-certificate.yaml`, `gcp-backend-frontend-config.yaml` — GCP-specific resources gated by `ingress.createGcpManagedCertificate` / `service.createGcpBackendAndFrontendConfig`.
- `cert-manager-issuer.yaml` — gated by `ingress.createCertManagerIssuer`.
- `extra-manifests.yaml` — renders arbitrary manifests from `.Values.extraManifests`.

`values.yaml` includes commented-out annotation examples for AWS ALB, GCE, and nginx ingress controllers — uncomment the relevant block rather than inventing new annotation keys.

## Contribution workflow

Fork-and-PR against `main` (see `CONTRIBUTING.md`): branch off `main`, make changes, update `app/CHANGELOG.md`, push to your fork, open a PR. `REQUIREMENTS.md` documents local tool setup (asdf, Go, Docker, Helm, helm-docs, kubectl) if you need to install any of those.
