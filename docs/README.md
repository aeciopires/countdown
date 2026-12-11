# Countdown — Beginner's Guide

Welcome! This folder explains **what the countdown project does and how it is built**, written for people who are just starting with programming, Go, containers or Kubernetes.

Each page uses everyday **analogies** and **diagrams** (drawn with [Mermaid](https://mermaid.js.org/), which GitHub and VSCode render automatically).

## Reading order

| # | Page | You will learn |
|---|------|----------------|
| 1 | [Overview](01-overview.md) | What the app does and the big picture |
| 2 | [Architecture](02-architecture.md) | The pieces of the system and how a request travels |
| 3 | [Backend (Go)](03-backend-go.md) | How the Go server works, file by file, and the Modern Go Guidelines |
| 4 | [Frontend (HTML/CSS/JS)](04-frontend.md) | Material 3 light/dark design, accessibility, screenshots and how the timer runs in the browser |
| 5 | [Observability](05-observability.md) | Health checks, metrics, JSON logs and traces |
| 6 | [Container image](06-container.md) | How the Dockerfile builds a tiny, safe image |
| 7 | [Kubernetes and Helm](07-kubernetes-helm.md) | How the Helm chart deploys the app |
| 8 | [Development workflow](08-dev-workflow.md) | mise, Makefiles, tests and releases |
| 9 | [Observability stack](09-observability-stack.md) | Grafana, Prometheus, Loki, Tempo and Jaeger with Docker Compose |

## Glossary (quick reference)

| Term | In one sentence |
|------|-----------------|
| **Binary** | A single executable file produced by compiling source code. |
| **HTTP server** | A program that waits for requests from browsers and sends back responses. |
| **Endpoint / route** | An address on the server, like `/health`, that does one specific job. |
| **Container** | A sealed box with a program and everything it needs to run. |
| **Image** | The "recipe + ingredients" used to create containers. |
| **Kubernetes (k8s)** | A system that runs and looks after many containers across many machines. |
| **Helm chart** | A package of Kubernetes configuration files with adjustable settings. |
| **Prometheus** | A tool that periodically collects numbers (metrics) from applications. |
| **Loki** | A database for logs, queried with LogQL. |
| **Trace / span** | The story of one request / one step of that story, with timings. |
| **OpenTelemetry (OTel)** | The open standard and SDKs used to produce traces (and other signals). |
| **Tempo / Jaeger** | Databases + UIs for traces. |
| **Grafana** | The web app that shows metrics, logs and traces in dashboards. |
| **Alloy** | Grafana's collector: gathers logs/traces and forwards them. |
| **mise** | A tool that installs the exact versions of Go, Helm, etc. used by this project. |
