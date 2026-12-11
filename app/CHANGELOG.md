# Changelog

<!-- TOC -->

- [Changelog](#changelog)
- [v2.0.0](#v200)
- [v1.2.0](#v120)
- [v1.1.0](#v110)
- [v1.0.0](#v100)

<!-- TOC -->

# v2.0.0

Date: 12/11/2026

Web interface:

- New Material 3 design (baseline color scheme, type scale, shapes, filled/tonal/outlined buttons, outlined text fields, linear progress) with dark (default) and light themes. A "Dark mode" switch in the header toggles them, and the choice is saved in the browser.
- Accessibility: labelled duration fields, state changes announced in a `role="status"` message instead of announcing the display every second, spoken remaining time ("5 minutes remaining"), focus kept on a usable button, 48 px targets, visible focus, native validation, `prefers-reduced-motion` and `forced-colors` support.
- Self-contained: no external resources; new `theme.js` and a stopwatch logo, `logo.svg` (also the favicon, so `/favicon.ico` 404s are gone from the page load).
- Fixed: the "Time's up!" beep was usually silent (the `AudioContext` was created without a user gesture); **Start** stayed disabled during "Time's up!"; keyboard focus was lost when the focused button was disabled; out-of-range values and a zero duration were accepted without feedback.
- The idle display previews the duration and the tab title shows the remaining time.

Server:

- The web interface is served with security headers: a strict `Content-Security-Policy` (`default-src 'self'`), `X-Content-Type-Options`, `Referrer-Policy`, `Cross-Origin-Opener-Policy` and `Permissions-Policy`. The page can no longer be embedded in an `<iframe>` of another site (`frame-ancestors 'none'`).
- The port is opened before the server reports ready and logs "started": a busy port now fails right away.
- Fixed flaky tests that read the span and access log before the server had written them.

Helm chart:

- Chart version 2.0.0, deploying the app 2.0.0 (`appVersion`).

Docs:

- New screenshots in `docs/images/` (light, dark, phone) and `docs/04-frontend.md` rewritten (Material 3, themes, accessibility, self-contained interface). The Modern Go Guidelines are documented in `docs/03-backend-go.md`, `docs/08-dev-workflow.md` and `CONTRIBUTING.md`.

Release process:

- The app version now lives only in the `VERSION` file of the repository root. `app/Makefile` reads it (binary and image tag), the `obs-*` targets pass it to the observability stack (`COUNTDOWN_VERSION`, removed from `observability/.env`) and the Helm chart uses `appVersion` (`image.tag` is now empty). The default of `ARG VERSION` in the final stage of the Dockerfile is now `dev` (it was `1.1.0`).
- New `scripts/version.sh` and the targets `make version`, `make set-version NEW_VERSION=X.Y.Z`, `make check-version` and `make chart-test`. `make chart-lint` and `make chart-test` fail if the chart, the CHANGELOG or the docs disagree with `VERSION`.
- The examples of `README.md` and `docs/06-container.md` now show the current version (2.0.0), written by `make set-version`.
- `make test` runs without `-race` (with a warning) when there is no C compiler, instead of failing with "go: -race requires cgo".

# v1.2.0

Date: 12/10/2026

App:

- Updated Go to 1.27.5 (`mise.toml` and `GO_VERSION` in the `Dockerfile`), the builder image to Alpine 3.25 and all Go modules (OpenTelemetry 1.48.0, `otelhttp` 0.73.0, `grpc` 1.85.1, `golang.org/x/net` 0.65.0).

Tools and observability stack:

- golangci-lint 2.16.0, Helm 4.3.3, helm-docs 1.15.1, kubectl 1.37.4 and Trivy 0.77.0 in `mise.toml`.
- Grafana 13.4.0, Loki 3.7.11, Tempo 3.1.2, Alloy v1.22.1 and curl 8.24.0 in `observability/.env` (Jaeger stays on 2.20.0).

# v1.1.0

Date: 11/16/2026

App:

- Updated Go to 1.27.4 and all Go modules (`prometheus/client_golang` 1.25.0); `client_golang` is now a direct dependency.
- Server rewritten with modern Go practices: dedicated `ServeMux` with method-aware routes (`GET /health`, `GET /metrics`, `GET /`), HTTP timeouts (fixes Slowloris exposure), graceful shutdown on SIGTERM/SIGINT, `log/slog` structured logs, `cmp.Or` for the `PORT` default and handled write errors.
- Added automated tests (`main_test.go`, `observability_test.go`).
- New readiness endpoint `GET /ready` (503 while starting and during shutdown); on SIGTERM the server reports not-ready for `SHUTDOWN_DELAY` (default 5s) before draining connections. `/health` remains the liveness endpoint.
- Logs are now structured **JSON** by default (`LOG_FORMAT=json|text`, `LOG_LEVEL`), with one access-log line per request (`method`, `path`, `route`, `status`, `duration_ms`, ...) and `trace_id`/`span_id` for correlation. Probe/scrape requests are logged at DEBUG.
- OpenTelemetry tracing over OTLP/HTTP, enabled through the standard `OTEL_*` variables; probes and `/metrics` are not traced.
- New metrics `countdown_http_request_duration_seconds` (histogram by method/route/code, with `trace_id` exemplars) and `countdown_build_info`; `/metrics` uses the OpenMetrics format. The version is embedded at build time (`-X main.version`).
- Code split into `main.go`, `handlers.go` and `observability.go`.
- Frontend fixes: starting a new run during the "Finish!" message no longer gets reset; drift-free timer based on an absolute end time; negative inputs are ignored; single reused `AudioContext`; event listeners instead of inline `onclick`; responsive layout and accessibility improvements.

Container:

- Builder image `golang:1.27.4-alpine3.24`; dependency layer caching; `-trimpath -ldflags="-s -w"`.
- Fixed `linux/arm/v6` image containing an ARMv7 binary (`GOARM` now follows `TARGETVARIANT`).
- Runs as non-root user `65534`; OCI labels; removed unnecessary copy of `static/` (already embedded); added `.dockerignore`.

Tooling:

- Added `mise.toml` pinning Go, golangci-lint, Helm 4, helm-docs, kubectl and Trivy (replaces asdf).
- Added `make check-deps` and `make install-deps` (Ubuntu 22.04/24.04/26.04 amd64 and macOS amd64/arm64).
- New Docker Compose observability stack in `observability/` (Grafana 13.3.1, Prometheus 3.16.0, Loki 3.7.10, Tempo 3.1.1, Jaeger 2.20.0, Grafana Alloy 1.22.0) with integrated datasources, plus `make obs-*` targets. Jaeger is pinned to 2.20.x because 2.21+ removed the v1 HTTP API used by Grafana.
- New Grafana dashboards (Overview, Logs, Traces) in `helm-chart/dashboards/`.
- Makefiles no longer require `.ONESHELL`/GNU make 4 (work with macOS make 3.81); `requirements` no longer runs on every make invocation; `docker login` no longer passes the password on the command line; buildx builder is reused; both tags are pushed in a single build.

Helm chart (1.1.0):

- Requires Helm 4 and Kubernetes 1.25+.
- Fixed `extraManifests` (referenced a non-existent `zabbix.tools.render` helper).
- Readiness probe uses `/ready`; new `app.*` (log format/level, shutdown delay), `terminationGracePeriodSeconds`, `opentelemetry.*` and `grafanaDashboards.*` values (dashboards as ConfigMaps for the Grafana sidecar).
- HPA always `autoscaling/v2`; Ingress always `networking.k8s.io/v1`; NOTES.txt uses the release namespace; ServiceMonitor defaults to the release namespace; removed empty `env:` key (new `extraEnv` value); hardened default security context; `image.tag` falls back to `appVersion`.

Documentation:

- Added beginner-friendly documentation in `docs/` (analogies + Mermaid diagrams) and updated README/REQUIREMENTS/CONTRIBUTING.

# v1.0.0

Date: 12/13/2025

- Initial version of the application.