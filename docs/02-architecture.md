# 2. Architecture

[⬅ Overview](01-overview.md) · [Index](README.md) · [Next: Backend ➡](03-backend-go.md)

## The building blocks

```mermaid
flowchart TB
    subgraph Browser["🧑 Browser"]
        html[index.html]
        css[style.css<br/>Material 3 light/dark]
        js[script.js<br/>timer logic]
        theme[theme.js<br/>saved theme]
    end

    subgraph Binary["⚙️ countdown binary (Go)"]
        otel[otelhttp + observe<br/>span · histogram · JSON log]
        mux{{ServeMux<br/>router}}
        health["/health"]
        ready["/ready"]
        metrics["/metrics"]
        files["/ (static files)"]
        mw[instrument + securityHeaders<br/>middleware]
        embed[(embedded<br/>static/ folder)]
        counter[(Prometheus<br/>counter)]
    end

    Browser -- "GET /" --> otel --> mux
    mux --> health
    mux --> ready
    mux --> metrics
    mux --> mw --> files --> embed
    mw -. "+1" .-> counter
    metrics -. reads .-> counter
    kubelet([Kubernetes probes]) -- "GET /health, /ready" --> otel
    prom([Prometheus]) -- "GET /metrics" --> otel
    otel -. "OTLP traces" .-> coll([Alloy / Collector])
    otel -. "stdout JSON logs" .-> logs([Loki via collector])
```

> 🏨 **Analogy — a small hotel**
>
> - The **ServeMux** is the **receptionist**: it looks at where you want to go (`/health`, `/metrics`, `/`) and sends you to the right door.
> - The **instrument middleware** is a **turnstile** at the entrance of the shop: every visitor who passes makes the counter go up by one.
> - The **embedded static folder** is the **storage room** inside the hotel: the website files live inside the building itself, so nothing has to be fetched from outside.
> - **`/health`** is the **heartbeat** of the building (is it standing?) and **`/ready`** is the **"Open/Closed" sign** on the door (can guests come in now?).
> - **otelhttp + observe** is the **security camera with a logbook** at the entrance: it films each visit (trace), notes how long it took (histogram) and writes a line in the logbook (JSON log) with the camera tape number (`trace_id`).
> - **`/metrics`** is the **guest book** that the inspector (Prometheus) reads every 30 seconds.

## Life of a request

What happens when you open `http://localhost:8080/`:

```mermaid
sequenceDiagram
    autonumber
    participant B as Browser
    participant S as http.Server
    participant O as otelhttp + observe
    participant M as ServeMux
    participant I as instrument
    participant F as FileServer
    participant C as Counter

    B->>S: GET /
    S->>O: start span (trace_id)
    O->>M: route the request
    M->>I: matches pattern "GET /"
    I->>C: Inc() (+1)
    I->>F: ServeHTTP
    F-->>O: 200 OK + index.html
    O->>O: histogram + exemplar, JSON access log, end span
    O-->>B: 200 OK + index.html
    B->>S: GET /style.css, /theme.js, /script.js, /logo.svg
    Note over B: Browser runs script.js.<br/>From now on the timer<br/>runs only in the browser.
```

After the page loads, **the server is no longer involved**: pressing Start/Pause/Reset never talks to the server. This is what makes the app **stateless** and easy to scale — any copy (pod) of the server can answer any request.

## Where does it run?

```mermaid
flowchart LR
    subgraph Local["Your computer"]
        A1["go run ."] 
        A2["make run"]
        A3["make up (Docker)"]
    end
    subgraph Cluster["Kubernetes"]
        D[Deployment] --> P1[Pod]
        D --> P2[Pod]
        SVC[Service] --> P1
        SVC --> P2
        ING[Ingress] --> SVC
    end
```

The same binary runs everywhere. It is configured only through environment variables: `PORT` (default `8080`), `LOG_FORMAT`, `LOG_LEVEL`, `SHUTDOWN_DELAY` and the standard `OTEL_*` variables (see [Observability](05-observability.md)).
