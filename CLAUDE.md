# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository overview

This repo contains two independently versioned pieces:

- `app/` — a stateless Go web app (a countdown timer) with the frontend embedded in the binary.
- `helm-chart/` — a Helm chart that deploys the `app/` Docker image to Kubernetes.

Supporting pieces: `mise.toml` pins every dev tool (Go, golangci-lint, Helm 4, helm-docs, kubectl, Trivy); `scripts/deps.sh` backs `make check-deps` / `make install-deps` (Ubuntu 22.04/24.04/26.04 amd64, macOS amd64/arm64; Docker/Compose are installed separately); `docs/` holds beginner-oriented docs with Mermaid diagrams — keep them in sync when behavior changes. `observability/` is a Docker Compose stack (Grafana, Prometheus, Loki, Tempo, Jaeger, Alloy) that runs the app with metrics/logs/traces wired together; `helm-chart/dashboards/*.json` are the Grafana dashboards, shared by that stack and the chart.

They ship separately, with independent versions:

- **App version**: the root `VERSION` file is the **single source of truth** (plain semver, no `v` prefix). Never hardcode it elsewhere. `app/Makefile` reads it (`-ldflags`, image tag `aeciopires/countdown:<VERSION>`, `--build-arg VERSION`), the `obs-*` targets export it as `COUNTDOWN_VERSION` for `observability/docker-compose.yml` (plain `docker compose` builds version `dev`), and `helm-chart/values.yaml` `image.tag` stays empty so the chart deploys `Chart.yaml` `appVersion`.
- **Chart version**: `version` in `helm-chart/Chart.yaml`, bumped by hand.

`scripts/version.sh` (Bash 3.2/BSD sed compatible, shellcheck-clean): `get`, `set X.Y.Z` (writes `VERSION`, `Chart.yaml` `appVersion` and the image tag in `README.md` and `docs/06-container.md`) and `check` (fails if `appVersion`, an empty `image.tag`, the `# vX.Y.Z` CHANGELOG section or those docs disagree with `VERSION`). Root targets: `make version`, `make set-version NEW_VERSION=X.Y.Z`, `make check-version`; `make chart-lint` and `make chart-test` (renders the chart and checks the image tag) run the check.

## Go code: always use modern-go-guidelines

Whenever **creating, modifying, refactoring, reviewing/analyzing or testing Go code** (including `*_test.go`), use the `modern-go-guidelines:use-modern-go` skill (source: https://github.com/JetBrains/go-modern-guidelines):

1. Before touching a Go file, run the skill's `list` subcommand for that file (e.g. `list --file-path app/main.go`) so the Go version is resolved from `app/go.mod`. Read the full output — never pipe it through `head`/`grep`/etc.
2. Treat the returned guidelines as authoritative, even where existing code uses an older pattern. Before skipping a guideline that looks relevant, run `explain <id>`.
3. When reviewing Go code, flag code that violates an applicable guideline.
4. Tests must follow the same guidelines (e.g. `t.Context()`, `b.Loop()`, `wg.Go`).

If the skill is not installed, install the plugin from that repository first.

## Commands

Makefiles run tools through `mise exec --` (pinned versions even without shell activation) and avoid `.ONESHELL` so they work with macOS make 3.81 — keep it that way. `make help` in any directory lists targets.

### Root

- `make check-deps` / `make install-deps` — verify / install base packages, mise and the tools in `mise.toml`.
- `make app-*` / `make chart-*` — shortcuts delegating to the sub-Makefiles.
- `make obs-up` / `obs-down` / `obs-clean` / `obs-ps` / `obs-logs` / `obs-config` / `obs-versions` — the observability stack. Host ports and image versions come from `observability/.env` (the countdown version comes from the root `VERSION` file) and can be overridden (`GRAFANA_PORT=13000 make obs-up`).

### App (Go backend, run from `app/`)

- `go run .` — run locally (Go version from `mise.toml`/`go.mod`). Serves on `:8080`, or `$PORT` if set.
- `make test` — `go test -race -count=1 ./...` (without `-race` and with a warning when there is no C compiler: `-race` needs cgo) (`main_test.go`, `observability_test.go`; `httptest` + in-memory OTel span recorder; `TestMain` silences slog).
- `make lint` — `go vet` + `golangci-lint` (default config).
- `make build` / `make run` / `make clean` — build `bin/countdown`, run it, remove it.
- `make update-deps` — `go get -u ./...` + `go mod tidy` (deliberately separate from `build`).
- `make image` — `docker login`, then builds and pushes a multi-arch image (`linux/amd64,arm/v6,arm/v7,arm64`) via `docker buildx` tagged `:${VERSION}` and `:latest`, then `make scan` (Trivy). Run `make set-version NEW_VERSION=X.Y.Z` (root) before releasing. `IMAGE_REPO` overrides the repo.
- `make image-local` — single-platform build loaded into local Docker.
- `make up` / `make down` / `make logs` / `make recreate` — run/stop/tail/restart the image locally as a container named `countdown`.

### Helm chart (run from `helm-chart/`)

Requires **Helm 4** (Helm 3 unsupported; `check-helm` enforces it) and Kubernetes >= 1.25.

- `make lint` — `check-version`, then `helm lint --strict` with default values and again with all optional features enabled.
- `make test` — `check-version`, then renders the chart and checks that the image is `aeciopires/countdown:<VERSION>`.
- `make template` — render locally.
- `make package` — packages the chart into `helm-chart/packages/`.
- `make gen-docs` — regenerates `helm-chart/README.md` from `values.yaml` comments (`# --`) and `README.md.gotmpl` via `helm-docs`. Run this after any `values.yaml` change instead of hand-editing the parameter table.

Manual install/dry-run from the repo root:
```bash
helm upgrade --install countdown -f helm-chart/values.yaml helm-chart/ -n countdown --create-namespace --dry-run=client
```

## Architecture

### App

The server is split into `app/main.go` (startup/shutdown), `app/handlers.go` (routes) and `app/observability.go` (metrics, logs, tracing). Use the modern-go-guidelines skill (see above) for any change:
- `main` → `run() error`: `signal.NotifyContext`, `setupTracing`, `http.Server` with timeouts. On SIGTERM: `ready` (`atomic.Bool`) → false, sleep `SHUTDOWN_DELAY`, then `Shutdown` with `context.WithTimeoutCause`, then flush spans.
- `newHandler(fs.FS, *atomic.Bool)` builds a private `ServeMux` with method-aware patterns (`GET /health`, `GET /ready`, `GET /metrics`, `GET /`), so other methods get 405, and wraps it as `otelhttp → observe → mux`. Tests call it directly.
- `observe` must wrap the mux (not individual handlers): it reads `r.Pattern`, set by the mux, for the `route` label and span name. Never use the raw path as a label (cardinality); unknown methods map to `OTHER`.
- `/health` = liveness (always 200), `/ready` = readiness (503 while starting/stopping); the chart's `livenessProbe`/`readinessProbe` use them.
- `/metrics` uses `promhttp.HandlerFor(..., EnableOpenMetrics: true)` — required for exemplars. Metrics: `countdown_http_request_duration_seconds{method,route,code}` (with `trace_id` exemplars), `countdown_processed_ops_total` (via `instrument` on the file server), `countdown_build_info{version}`.
- Logs: `log/slog` **JSON** by default (`LOG_FORMAT`, `LOG_LEVEL`) through `traceHandler`, which adds `trace_id`/`span_id`. One `"http request"` access-log line per request; `/health`, `/ready`, `/metrics` log at DEBUG and are not traced. The Alloy pipeline, Loki queries and dashboards depend on these field names (`level`, `msg`, `route`, `status`, `duration_ms`, `trace_id`) — change them together.
- Tracing is enabled only when `OTEL_EXPORTER_OTLP_ENDPOINT`/`OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` is set (OTLP/HTTP exporter; all `OTEL_*` vars honored).
- `version` is injected with `-ldflags "-X main.version=..."` (Makefile `VERSION`, read from the root `VERSION` file; Dockerfile `ARG VERSION`, default `dev`).
- `//go:embed static` embeds `app/static/` (plain HTML/CSS/vanilla JS, no build step) directly into the binary; `fs.Sub` + `http.FileServerFS` expose it at `/`, wrapped by `securityHeaders` (strict CSP `default-src 'self'`, `nosniff`, `no-referrer`...).
- `run` opens the port with `net.ListenConfig.Listen` before `ready.Store(true)` and the "started" log, then `srv.Serve(ln)`.
- Tests that read spans or access logs must wait for them (`endedSpans`, `logBuffer.waitLines` in `observability_test.go`): the server ends the span and logs after the response is sent.

### Web interface (`app/static/`)

- **Self-contained**: no CDN, web fonts, icon fonts, inline `<script>`/`<style>` or `style="..."` attributes (the CSP blocks them; `TestStaticIsSelfContained` fails on external URLs). Icons are inline SVG (Material Symbols paths); fonts are system fonts.
- **Material 3**: colors only through the `--md-sys-color-*` tokens in `style.css` (baseline scheme, seed `#6750A4`), each defined with `light-dark(light, dark)`. Theme: **dark is the default** (`:root { color-scheme: dark }`); only two themes, dark and light (no "system" option). The "Dark mode" M3 switch (`<button role="switch" aria-checked>`, `#theme-toggle`) toggles them; `theme.js` (blocking, in `<head>`) saves the choice in `localStorage` (`countdown-theme`: `light` or `dark`; anything else means dark) and applies it as `<html data-theme>`. Components: filled/tonal/outlined buttons, outlined text fields, switch, linear progress, elevated card.
- **Accessibility**: labelled fields in a `<fieldset>`, native buttons (the theme switch is `role="switch"`), `role="timer"` display (not live) plus a `role="status"` message for state changes, focus moved off controls that become disabled/hidden, 48 px targets, `:focus-visible` outline, `prefers-reduced-motion` and `forced-colors` support.
- `script.js` is a state machine (`idle → running ⇄ paused → finished → idle`, `setState` updates the controls, `data-state` on the card). It tracks an absolute `endTime` (not decrementing counters), keeps the "Time's up!" reset timeout id so Start/Reset can cancel it, and creates the `AudioContext` in the Start click (autoplay policy).
- `logo.svg` (a stopwatch on a purple→rose M3 gradient) is the header logo and the favicon.
- After a visual change, update the screenshots in `docs/images/` (light and dark, desktop 1280×800 and phone 390×844) and keep `docs/04-frontend.md` in sync.

`app/Dockerfile` is a multi-stage build: `golang:${GO_VERSION}-alpine` compiles a `CGO_ENABLED=0` static binary for `$TARGETOS/$TARGETARCH` (setting `GOARM` from `$TARGETVARIANT` for arm/v6/v7), then the final stage is `FROM scratch` with only the binary, running as user `65534` — keep this in mind if adding dependencies that need CGO or a non-scratch base (e.g. certs, timezone data). When bumping Go, update `mise.toml`, `app/go.mod` and `GO_VERSION` in the Dockerfile together.

### Helm chart

Standard Deployment/Service/Ingress chart with several optional, flag-gated resources in `helm-chart/templates/`:
- `hpa.yaml`, `pdb.yaml` — gated by `autoscaling.enabled` / `pdb.enabled`.
- `servicemonitor.yaml` — Prometheus Operator scrape config for `/metrics`, gated by `serviceMonitor.enabled`.
- `gcp-certificate.yaml`, `gcp-backend-frontend-config.yaml` — GCP-specific resources gated by `ingress.createGcpManagedCertificate` / `service.createGcpBackendAndFrontendConfig`.
- `cert-manager-issuer.yaml` — gated by `ingress.createCertManagerIssuer`.
- `extra-manifests.yaml` — renders arbitrary manifests from `.Values.extraManifests` through the `countdown.tools.render` helper (`tpl`).

- `grafana-dashboards.yaml` — one ConfigMap per `dashboards/*.json` (label `grafana_dashboard: "1"`) for the Grafana sidecar, gated by `grafanaDashboards.enabled`.
- `deployment.yaml` renders `LOG_FORMAT`/`LOG_LEVEL`/`SHUTDOWN_DELAY` from `app.*` and `OTEL_*` from `opentelemetry.*` (fails if enabled without `endpoint`), then `extraEnv`.

Templates target only current APIs (`autoscaling/v2`, `networking.k8s.io/v1`, `policy/v1`); don't reintroduce legacy-version branches. Default pod/container security contexts are hardened (non-root 65534, read-only root FS, drop ALL).

`values.yaml` includes commented-out annotation examples for AWS ALB, GCE, and nginx ingress controllers — uncomment the relevant block rather than inventing new annotation keys.

### Observability stack (`observability/`)

- Flow: Prometheus scrapes the app; app → OTLP/HTTP → Alloy → Tempo + Jaeger; Docker logs → Alloy (`discovery.docker` filtered by the compose project, JSON parsing, `level` as label, `trace_id`/`span_id`/`route` as structured metadata) → Loki; Tempo metrics-generator → Prometheus remote write (span metrics + service graph).
- Grafana datasources have fixed UIDs (`prometheus`, `loki`, `tempo`, `jaeger`) and are linked: exemplars → Tempo, Loki `trace_id` → Tempo/Jaeger, traces → Loki/Prometheus. In provisioning YAML, escape Grafana `${...}` macros as `$${...}`.
- Dashboards use datasource variables (`ds_*`) plus `job`/`service`, so the same JSON works in Compose and Kubernetes; log levels come from Loki's `detected_level`. After editing a dashboard, validate its queries against a running stack (`POST /api/ds/query`).
- Jaeger is pinned to 2.20.x on purpose: 2.21+ removed the v1 HTTP API that Grafana's Jaeger datasource uses. Tempo is 3.x (config differs from 2.x).

## Contribution workflow

Fork-and-PR against `main` (see `CONTRIBUTING.md`): branch off `main`, make changes, update `app/CHANGELOG.md`, push to your fork, open a PR. `REQUIREMENTS.md` documents local tool setup via mise (`make install-deps`) and the separate Docker/Compose install.

**Makefile help:** `make help` (the default goal) of every Makefile (root, `app/` and `helm-chart/`) is self-documented: it lists the targets by section and the overridable variables, read from the `## Description` comments. Put `## Description` on the line of a new target (`##@ Name` starts a section) and on the line above a new overridable `VAR ?= value` (on the same line the comment adds spaces to the value); plain explanations use a single `#`.
