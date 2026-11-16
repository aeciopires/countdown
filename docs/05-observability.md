# 5. Observability: health checks, metrics, logs and traces

[⬅ Frontend](04-frontend.md) · [Index](README.md) · [Next: Container image ➡](06-container.md)

**Observability** means being able to answer *"is my app OK and what is it doing?"* without opening the code. It rests on three pillars, plus health checks:

| Signal | Question it answers | Where it goes |
|--------|---------------------|---------------|
| **Health checks** | Is it alive? Can it take traffic? | Kubernetes probes |
| **Metrics** | How many? How fast? How often does it fail? | Prometheus |
| **Logs** | What exactly happened, line by line? | Loki |
| **Traces** | Where did the time go in *this* request? | Tempo and Jaeger |

> 🚑 **Analogy — a hospital**
>
> - **Health checks** are the nurse checking the pulse.
> - **Metrics** are the monitor next to the bed: heart rate, blood pressure — numbers over time.
> - **Logs** are the nurse's notebook: *"10:02 — patient asked for water"*.
> - **Traces** are the patient's journey through the hospital: reception → triage → X-ray → doctor, with how long each step took.
>
> The magic happens when they are **linked**: from a spike on the monitor you open the notebook entry and the journey of that exact moment.

To see all of this running on your machine, follow [9. Observability stack](09-observability-stack.md).

## Health checks — `/health` and `/ready`

```bash
curl -i http://localhost:8080/health   # 200 OK      → the process is alive
curl -i http://localhost:8080/ready    # 200 READY   → it can receive traffic
                                       # 503 NOT READY → starting or shutting down
```

There are **two** endpoints because Kubernetes asks two different questions:

| Probe | Endpoint | Question | When it fails, Kubernetes... |
|-------|----------|----------|------------------------------|
| **livenessProbe** | `/health` | *"Are you still alive?"* | restarts the container |
| **readinessProbe** | `/ready` | *"Can you take customers now?"* | stops sending traffic to the pod (no restart) |

> 🏪 **Analogy — a shop closing for the day**
>
> At closing time the owner flips the sign to **"Closed"** (`/ready` → 503) but keeps serving the customers already inside. The shop is still **alive** (`/health` → 200); it just doesn't want *new* customers.

That is exactly what happens on every deploy:

```mermaid
sequenceDiagram
    autonumber
    participant K as Kubernetes
    participant A as countdown pod
    participant LB as Service / Ingress
    K->>A: SIGTERM (pod being replaced)
    A->>A: ready = false
    LB->>A: GET /ready
    A-->>LB: 503 NOT READY
    LB->>LB: remove pod from the endpoints
    Note over A: keeps serving for SHUTDOWN_DELAY (5s)<br/>/health still 200
    A->>A: srv.Shutdown(): finish in-flight requests
    A-->>K: exit 0
```

Without this pause, the load balancer could still send requests for a second or two to a pod that has already closed its door, and users would see errors during deploys.

## Metrics — `/metrics`

```bash
curl -s http://localhost:8080/metrics | grep ^countdown_
```

| Metric | Type | What it measures |
|--------|------|------------------|
| `countdown_http_request_duration_seconds` | histogram (`method`, `route`, `code`) | Latency of every request; its `_count` is the request counter |
| `countdown_processed_ops_total` | counter | Requests served by the website handler (pages and assets) |
| `countdown_build_info` | gauge (`version`) | Which version is running (always `1`) |
| `go_*`, `process_*` | various | Go runtime and process (memory, CPU, goroutines...) |

> 🚗 **Analogy — a car odometer**
>
> A **counter** only goes up, like an odometer. Prometheus writes down the value every 15–30 s; by comparing two readings it calculates the speed: `rate(countdown_http_request_duration_seconds_count[5m])` = requests per second.
>
> A **histogram** is like sorting cars by speed into boxes (0–1 ms, 1–2.5 ms, ...). From the boxes you can answer *"95% of requests were faster than X"* — the **p95 latency**.

### Why `route` and not `path`?

Labels must have **few possible values** (low *cardinality*). If we used the raw path, anyone requesting `/random-1`, `/random-2`, ... would create a new time series each time and could exhaust Prometheus' memory. The app uses the **matched route pattern** (`/`, `/health`, `/metrics`), and unknown HTTP methods become `OTHER`.

### Exemplars: from a number to a trace

Each latency sample can carry an **exemplar**: the `trace_id` of one real request that fell into that bucket. In Grafana these appear as **dots** on the latency graph; clicking one opens the trace. The endpoint uses the **OpenMetrics** format because the classic Prometheus text format cannot carry exemplars.

## Logs — structured JSON

The app logs to **stdout** in **JSON**, one object per line, using Go's `log/slog`:

```json
{"time":"2026-11-16T09:43:38.634Z","level":"INFO","msg":"http request","service":"countdown","method":"GET","path":"/","route":"/","status":200,"duration_ms":0.209,"remote_addr":"172.23.0.9:38144","user_agent":"curl/8.23.0","trace_id":"5ae5b1f1bca8833cdeb0a13059559dca","span_id":"9f54639e13654920"}
```

| Field | Meaning |
|-------|---------|
| `time`, `level`, `msg` | When, how important (`DEBUG`/`INFO`/`WARN`/`ERROR`), what happened |
| `service` | Always `countdown` |
| `method`, `path`, `route`, `status`, `duration_ms` | The HTTP request (one *access log* line per request) |
| `remote_addr`, `user_agent` | Who called |
| `trace_id`, `span_id` | Link to the trace of that request (only when tracing is enabled) |

> 🗂️ **Analogy — a form vs. a letter**
>
> A text log is a handwritten letter: humans read it fine, but a computer has to *guess* where the status code is. A JSON log is a **form with labelled boxes**: Loki/Grafana can filter `status >= 400` or average `duration_ms` without guessing.

Settings (environment variables):

| Variable | Values | Default |
|----------|--------|---------|
| `LOG_FORMAT` | `json`, `text` | `json` |
| `LOG_LEVEL` | `debug`, `info`, `warn`, `error` | `info` |

Requests to `/health`, `/ready` and `/metrics` are logged at **DEBUG**, so probes and scrapes don't flood the logs. Use `LOG_LEVEL=debug` to see them, and `LOG_FORMAT=text` for human-friendly output while developing.

### Querying the logs in Loki (LogQL)

```logql
{service_name="countdown"} | json                                  # all logs, fields extracted
{service_name="countdown"} | json | status >= 400                  # client/server errors
{service_name="countdown"} | detected_level="error"                # only errors
{service_name="countdown"} | trace_id="5ae5b1f1bca8833cdeb0a13059559dca"   # one request
sum by (route) (rate({service_name="countdown"} | json | msg="http request" [5m]))
```

## Traces — OpenTelemetry

A **trace** is the story of one request; each step is a **span** with a start time and a duration. The app uses the **OpenTelemetry** SDK (`otelhttp`) to create a span for every request (except probes and `/metrics`) and sends it over **OTLP/HTTP**.

Tracing is **off by default** and turns on when an endpoint is configured through the standard OpenTelemetry variables:

| Variable | Example | Purpose |
|----------|---------|---------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `http://alloy:4318` | Where to send spans (enables tracing) |
| `OTEL_SERVICE_NAME` | `countdown` | Name shown in Tempo/Jaeger |
| `OTEL_RESOURCE_ATTRIBUTES` | `deployment.environment.name=prod` | Extra attributes |
| `OTEL_TRACES_SAMPLER` / `_ARG` | `parentbased_traceidratio` / `0.1` | Keep only 10% of traces |
| `OTEL_SDK_DISABLED` | `true` | Turn tracing off |

Incoming `traceparent` headers (W3C Trace Context) are honored, so if a caller is also traced, the countdown span joins its trace.

## How the signals are linked

```mermaid
flowchart LR
    M["📈 Metric<br/>latency histogram"] -- "exemplar trace_id" --> T["🧵 Trace<br/>Tempo / Jaeger"]
    L["📜 Log line (JSON)<br/>trace_id field"] -- "derived field" --> T
    T -- "trace_id" --> L
    T -- "span metrics<br/>(Tempo metrics-generator)" --> M
```

The **same `trace_id`** appears in the exemplar, in the log line and in the trace. That shared ID is what lets Grafana jump between them with one click.

## Where it happens in the code

```mermaid
flowchart LR
    req([request]) --> otel["otelhttp<br/>starts the span"] --> obs["observe<br/>histogram + exemplar<br/>access log (JSON)<br/>span name = route"] --> mux{{ServeMux}} --> h[handler]
```

- [`app/observability.go`](../app/observability.go): metrics, JSON logger (`traceHandler` adds `trace_id`/`span_id`), tracing setup, `observe` middleware.
- [`app/handlers.go`](../app/handlers.go): routes, probes, middleware chain.
- [`app/observability_test.go`](../app/observability_test.go): tests that logs are valid JSON with the right `trace_id`, spans are named after routes, probes are not traced, labels stay low-cardinality and exemplars are exposed.
