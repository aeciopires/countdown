# 9. Observability stack (Grafana, Prometheus, Loki, Tempo, Jaeger)

[⬅ Development workflow](08-dev-workflow.md) · [Index](README.md)

The [`observability/`](../observability/) folder contains a **Docker Compose** stack that runs the app together with the latest versions of the main open-source observability tools, already wired together. One command and you can explore metrics, logs and traces in Grafana.

> 🏭 **Analogy — a factory control room**
>
> - **countdown** is the machine on the factory floor.
> - **Alloy** is the **mail room**: it picks up the machine's reports (logs, traces) and delivers each one to the right department.
> - **Prometheus** is the **statistics department** (numbers over time).
> - **Loki** is the **archive** of written reports (logs).
> - **Tempo** and **Jaeger** are two **detectives** that reconstruct the path of each job (traces). We run both so you can compare them.
> - **Grafana** is the **big screen** in the control room that shows everything side by side.

## Start it

Requirements: Docker + Docker Compose ([REQUIREMENTS.md](../REQUIREMENTS.md)).

```bash
make obs-up       # build the app and start everything
make obs-ps       # status
make obs-logs SERVICE=countdown   # follow logs (omit SERVICE for all)
make obs-down     # stop (keeps data)
make obs-clean    # stop and delete all data
```

| Service | URL | What to do there |
|---------|-----|------------------|
| countdown | http://localhost:8080 | Use the timer to generate traffic |
| **Grafana** | http://localhost:3000 | Dashboards in the **Countdown** folder; **Explore** for ad-hoc queries |
| Prometheus | http://localhost:9090 | Raw PromQL, *Status → Targets* |
| Jaeger | http://localhost:16686 | Jaeger's own trace UI |
| Alloy | http://localhost:12345 | Live graph of the collection pipeline |
| Loki / Tempo | http://localhost:3100 / :3200 | APIs used by Grafana |

All ports listen on `127.0.0.1` only (Grafana runs **without login** for convenience). If a port is already in use, override it, e.g. `GRAFANA_PORT=13000 JAEGER_PORT=26686 make obs-up` — see [`observability/.env`](../observability/.env).

A small **loadgen** container requests `/`, `/script.js`, `/style.css` and a missing page (404) every 2 seconds, so the dashboards are never empty.

## How the data flows

```mermaid
flowchart LR
    subgraph app[countdown container]
        C[countdown]
    end
    LG[loadgen] -- HTTP --> C

    C -- "stdout: JSON logs" --> DS[(Docker<br/>socket)]
    DS --> A[Grafana Alloy]
    C -- "OTLP/HTTP traces :4318" --> A
    A -- "logs + structured metadata<br/>(trace_id, span_id, route)" --> L[(Loki)]
    A -- "OTLP traces" --> T[(Tempo)]
    A -- "OTLP traces" --> J[(Jaeger)]
    P[(Prometheus)] -- "scrape /metrics<br/>(OpenMetrics + exemplars)" --> C
    T -- "span metrics + service graph<br/>(remote write)" --> P

    G[Grafana] --> P & L & T & J
```

| Signal | Path |
|--------|------|
| **Metrics** | Prometheus **pulls** `http://countdown:8080/metrics` every 15 s. It also scrapes Loki, Tempo, Alloy, Jaeger and Grafana themselves. |
| **Logs** | The app writes JSON to stdout → Docker keeps it → Alloy reads it through the Docker socket, parses the JSON, turns `level` into a label and `trace_id`/`span_id`/`route` into *structured metadata* → Loki. |
| **Traces** | The app **pushes** spans (OTLP/HTTP) to Alloy → Alloy batches them and sends a copy to **Tempo** and another to **Jaeger**. Tempo's *metrics-generator* turns spans into RED metrics (`traces_spanmetrics_*`) and a service graph, written into Prometheus. |

### Labels vs. structured metadata (Loki)

Loki **indexes labels**, so they must have few values: `service_name`, `container`, `level`, `stream`, `env`. Values that are different on every line (like `trace_id`) go into **structured metadata**: they are stored next to the line and can be filtered (`| trace_id="..."`), but they don't bloat the index.

> 📚 **Analogy — a library**
>
> Labels are the **shelf signs** (Fiction, History). Structured metadata is the **sticker inside each book** with its serial number. You'd never put a shelf per serial number!

## Configuration files

| File | Purpose |
|------|---------|
| [`docker-compose.yml`](../observability/docker-compose.yml) | All services, ports, volumes |
| [`.env`](../observability/.env) | Pinned image versions and host ports (the countdown version comes from the root `VERSION` file, passed by `make obs-up`) |
| [`alloy/config.alloy`](../observability/alloy/config.alloy) | OTLP receiver → Tempo + Jaeger; Docker logs → JSON parsing → Loki |
| [`prometheus/prometheus.yml`](../observability/prometheus/prometheus.yml) | Scrape targets |
| [`loki/loki.yml`](../observability/loki/loki.yml) | Single-binary Loki, filesystem storage, structured metadata, 7-day retention |
| [`tempo/tempo.yml`](../observability/tempo/tempo.yml) | Tempo 3 single binary, local storage, metrics-generator → Prometheus |
| [`grafana/provisioning/datasources/datasources.yml`](../observability/grafana/provisioning/datasources/datasources.yml) | Datasources and the links between them |
| [`grafana/provisioning/dashboards/dashboards.yml`](../observability/grafana/provisioning/dashboards/dashboards.yml) | Loads the dashboards from [`helm-chart/dashboards/`](../helm-chart/dashboards/) |

### Versions

| Component | Version | Notes |
|-----------|---------|-------|
| Grafana | 13.4.0 | |
| Prometheus | v3.16.0 | `exemplar-storage` and remote-write receiver enabled |
| Loki | 3.7.11 | |
| Tempo | 3.1.2 | |
| Grafana Alloy | v1.22.1 | Replaces Promtail (end-of-life) and acts as OTLP collector |
| Jaeger | 2.20.0 | **Pinned on purpose:** Jaeger ≥ 2.21 removed the v1 HTTP API (`/api/services`, `/api/traces`) that Grafana's Jaeger datasource uses. Upgrade once Grafana supports the Jaeger API v3. |

Check for new releases with `make obs-versions`, then edit `observability/.env`.

## The dashboards

Three dashboards are provisioned in the **Countdown** folder. They navigate to each other through the links at the top and share the time range and variables.

### Countdown / Overview (home dashboard)

```mermaid
flowchart TB
    A["Golden signals: Up · Version · Requests/s · Error rate · p95 · Page requests"]
    B["Metrics: rate by route/status · latency p50/p95/p99 with exemplars · status codes · memory · CPU/goroutines"]
    C["Logs: volume by level · JSON log lines"]
    D["Traces: recent traces · failed requests (status ≥ 400)"]
    A --> B --> C --> D
```

### Countdown / Logs

Free-text **Search** and **Level** filters, counters (lines, errors, 4xx, 5xx), volume by level, requests by status and average duration by route — all computed **from the JSON fields of the logs** — plus a top-paths table and the log stream.

### Countdown / Traces

RED metrics derived from spans (rate, errors, p95 by operation), the **service graph**, TraceQL searches in Tempo (filterable by **Route**), traces with errors/HTTP ≥ 400, and the same traces as seen by **Jaeger**.

### Dashboard variables

| Variable | Default | Used for |
|----------|---------|----------|
| `ds_prometheus`, `ds_loki`, `ds_tempo`, `ds_jaeger` | first datasource of each type | Lets the same JSON work in any Grafana |
| `job` | All | Prometheus `job` label of the app |
| `service` | `countdown` | Loki label `service_name` and trace attribute `service.name` |

## Try the correlations (5-minute tour)

1. Open **Countdown / Overview**. On **Latency percentiles**, hover a **dot** (exemplar) → **View trace in Tempo**.
2. In the trace view, click the span → **Logs for this span** → Loki shows the JSON access-log line of that very request.
3. In **Application logs**, expand a line → next to `trace_id` click **View trace in Tempo** (or **in Jaeger**).
4. Open **Countdown / Traces** → **Service graph** shows the app's calls and error rate.
5. In **Explore → Tempo**, run the TraceQL query `{resource.service.name="countdown" && span.http.response.status_code = 404}`.

```mermaid
sequenceDiagram
    actor You
    participant G as Grafana
    participant P as Prometheus
    participant T as Tempo
    participant L as Loki
    You->>G: click exemplar dot (p95 spike)
    G->>P: exemplar → trace_id=5ae5…
    G->>T: GET trace 5ae5…
    You->>G: "Logs for this span"
    G->>L: {service_name="countdown"} | trace_id="5ae5…"
    L-->>You: the exact JSON log line of that request
```

## Using the same dashboards in Kubernetes

The Helm chart ships the dashboards too (`grafanaDashboards.enabled=true`): one ConfigMap per dashboard with the label `grafana_dashboard: "1"`, loaded by the Grafana sidecar of `kube-prometheus-stack` or the `grafana` chart. Also enable `serviceMonitor.enabled=true` (metrics) and `opentelemetry.enabled=true` + `opentelemetry.endpoint` (traces). Make sure your log collector sets the Loki label `service_name` (or change the dashboard's `service` variable). See [7. Kubernetes and Helm](07-kubernetes-helm.md).

## Troubleshooting

| Symptom | Check |
|---------|-------|
| `port is already allocated` | Override the port: `GRAFANA_PORT=13000 make obs-up` |
| No logs in Loki | Alloy UI (http://localhost:12345) → `loki.source.docker`; Docker socket must be mounted. New containers appear within ~5 s. |
| No traces | App log line `countdown server started` must show `"tracing":true`; check Alloy for `otelcol.exporter.otlp` errors |
| No span metrics / service graph | Prometheus must run with `--web.enable-remote-write-receiver`; wait ~1 minute |
| Exemplar dots missing | Toggle **Exemplars** in the query options; Prometheus needs `--enable-feature=exemplar-storage` |
| Jaeger datasource "404 Not Found" | Jaeger was upgraded to ≥ 2.21 — see *Versions* above |
