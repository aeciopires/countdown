# countdown

<!-- TOC -->

- [countdown](#countdown)
  - [Structure](#structure)
  - [Documentation](#documentation)
  - [Requirements](#requirements)
  - [Running using Docker](#running-using-docker)
  - [Running locally without Docker](#running-locally-without-docker)
  - [Endpoints](#endpoints)
  - [Configuration](#configuration)
  - [Observability (metrics, logs and traces)](#observability-metrics-logs-and-traces)
  - [Build image](#build-image)
  - [Deploy on Kubernetes](#deploy-on-kubernetes)
- [Developers](#developers)
- [License](#license)

<!-- TOC -->

A simple stateless web application written in Golang that simulates a countdown timer. The frontend (HTML/JS/CSS) is embedded directly in the Go binary, making deployment easy.

| Light | Dark |
|-------|------|
| ![Countdown in light mode](docs/images/idle-light.png) | ![Countdown in dark mode, running](docs/images/running-dark.png) |

## Structure

- **Backend:** Go 1.27 (`net/http`, `embed`, `log/slog` JSON logs, Prometheus client, OpenTelemetry)
- **Frontend:** HTML5, CSS3, Vanilla JS — [Material 3](https://m3.material.io) with dark (default) and light themes (choice saved in the browser), accessible and self-contained (no CDN or web fonts; enforced by a Content-Security-Policy)
- **Go code:** follows the [Modern Go Guidelines](https://github.com/JetBrains/go-modern-guidelines)
- **Container:** Docker (multi-stage, multi-arch, `scratch`, non-root)
- **Deploy:** Helm 4 chart in [helm-chart/](helm-chart/) (with Grafana dashboards)
- **Observability:** Docker Compose stack in [observability/](observability/) — Grafana, Prometheus, Loki, Tempo, Jaeger and Alloy
- **Tooling:** [mise](https://mise.jdx.dev) pins every tool version in [mise.toml](mise.toml)

## Documentation

New to Go, Docker or Kubernetes? Start with the beginner-friendly guide in [docs/](docs/README.md) — it explains the features and the architecture with analogies and diagrams.

## Requirements

Supported development platforms: **Ubuntu 22.04, 24.04 and 26.04 (amd64)** and **macOS (amd64 and arm64)**.

Docker and Docker Compose must be installed separately ([REQUIREMENTS.md](REQUIREMENTS.md)). Everything else is installed by mise:

```bash
make check-deps     # check OS, Docker/Compose and the tools pinned in mise.toml
make install-deps   # install base packages, mise and the pinned tools (Go, Helm 4, kubectl, Trivy...)
make help           # list all shortcuts
```

## Running using Docker

```bash
docker run -d -p 8080:8080 --rm --name countdown aeciopires/countdown:2.0.0
```

Access the application at http://localhost:8080.

You can change the default port using the `PORT` environment variable:

```bash
docker run -p 3000:3000 -e PORT=3000 --rm --name countdown aeciopires/countdown:2.0.0
```

Access the application at http://localhost:3000.

## Running locally without Docker

```bash
make install-deps   # first time only
make app-run        # or: cd app && go run .
```

Access the application at http://localhost:8080.

Run the tests and linters:

```bash
make app-test
make app-lint
```

## Endpoints

| Path | Description |
|------|-------------|
| `/` | The countdown web page |
| `/health` | Liveness probe: `200 OK` while the process can serve HTTP |
| `/ready` | Readiness probe: `200 READY`, or `503 NOT READY` while starting/shutting down |
| `/metrics` | Prometheus metrics in OpenMetrics format (request latency histogram with trace exemplars, `countdown_processed_ops_total`, `countdown_build_info`, Go/process metrics) |

Only `GET`/`HEAD` are accepted; other methods get `405 Method Not Allowed`. On `SIGTERM`/`SIGINT` the server reports not-ready for `SHUTDOWN_DELAY`, then drains connections and exits.

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Listen port |
| `LOG_FORMAT` | `json` | `json` (one JSON object per line, with `trace_id`/`span_id`) or `text` |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` (probes and scrapes are logged at `debug`) |
| `SHUTDOWN_DELAY` | `5s` | Time reporting not-ready before closing the listener |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | — | Enables OpenTelemetry tracing over OTLP/HTTP (e.g. `http://alloy:4318`). All standard `OTEL_*` variables are honored. |

Example log line:

```json
{"time":"2026-11-16T09:43:38.634Z","level":"INFO","msg":"http request","service":"countdown","method":"GET","path":"/","route":"/","status":200,"duration_ms":0.209,"remote_addr":"172.23.0.9:38144","user_agent":"curl/8.23.0","trace_id":"5ae5b1f1bca8833cdeb0a13059559dca","span_id":"9f54639e13654920"}
```

## Observability (metrics, logs and traces)

Run the app with the latest Grafana, Prometheus, Loki, Tempo, Jaeger and Grafana Alloy, already integrated:

```bash
make obs-up     # Grafana: http://localhost:3000 (folder "Countdown")
make obs-down
```

Three dashboards are provisioned — **Overview**, **Logs** and **Traces** — with one-click navigation between metrics (exemplars), JSON logs (`trace_id`) and traces (Tempo and Jaeger). See [docs/09-observability-stack.md](docs/09-observability-stack.md). The same dashboards are shipped by the Helm chart (`grafanaDashboards.enabled=true`).

## Build image

```bash
cd app
make image-local   # build for your machine only and load into Docker
make up            # run it locally (make down to stop)
make image         # build and push linux/amd64, arm/v6, arm/v7 and arm64, then scan with Trivy
```

Override the target repository with `make image IMAGE_REPO=<user>/countdown`.

The image tag comes from the [VERSION](VERSION) file in the repository root, the single source of truth for the app version (binary, image tag, Docker label, the observability stack and the Helm chart `appVersion`). See [Releasing](docs/08-dev-workflow.md#releasing).

## Deploy on Kubernetes

The chart requires **Helm 4** and Kubernetes **1.25+**. See [helm-chart/README.md](helm-chart/README.md).

```bash
helm upgrade --install countdown ./helm-chart -n countdown --create-namespace
```

Optional: `serviceMonitor.enabled=true` (Prometheus), `opentelemetry.enabled=true` + `opentelemetry.endpoint=...` (traces) and `grafanaDashboards.enabled=true` (dashboards).

# Developers

Aécio dos Santos Pires<br>
https://linktr.ee/aeciopires

# License

GPL-3.0 2025 Aécio dos Santos Pires
