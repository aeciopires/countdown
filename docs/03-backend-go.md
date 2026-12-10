# 3. Backend (Go)

[⬅ Architecture](02-architecture.md) · [Index](README.md) · [Next: Frontend ➡](04-frontend.md)

The server is split into three small files plus tests:

| File | Responsibility |
|------|----------------|
| [`app/main.go`](../app/main.go) | Startup, configuration from environment variables, graceful shutdown |
| [`app/handlers.go`](../app/handlers.go) | Routes, health/readiness probes, middleware chain |
| [`app/observability.go`](../app/observability.go) | Prometheus metrics, JSON logger, OpenTelemetry tracing, `observe` middleware |

It uses the **Go standard library**, the official **Prometheus client** and the **OpenTelemetry** SDK.

## 1. Embedding the website

```go
//go:embed static
var staticFiles embed.FS
```

> 🍱 **Analogy — a lunchbox**
>
> Instead of telling the server "go get the website files from that folder over there", we **pack them inside the binary** when compiling, like food in a lunchbox. Wherever the binary goes, the website goes with it. No folder to copy, no "file not found" in production.

`fs.Sub(staticFiles, "static")` then "opens the lunchbox" so the files are served at `/` instead of `/static/`.

## 2. Starting and stopping cleanly

`main()` only sets up the JSON logger and calls `run()`. Keeping the real work in a function that **returns an error** is a common Go pattern: it is easier to test and lets deferred clean-up code run.

```mermaid
flowchart TD
    start([main]) --> run[run]
    run --> sig[Listen for Ctrl+C / SIGTERM<br/>signal.NotifyContext]
    sig --> tr[setupTracing<br/>if OTEL endpoint set]
    tr --> srv[Create http.Server<br/>with timeouts]
    srv --> go[Start server in a goroutine<br/>ready = true]
    go --> wait{Wait for...}
    wait -- server error --> fail([exit 1])
    wait -- signal received --> nr[ready = false<br/>/ready answers 503]
    nr --> delay[keep serving for<br/>SHUTDOWN_DELAY 5s]
    delay --> shut[srv.Shutdown<br/>max 10s]
    shut --> flush[flush pending spans]
    flush --> done([exit 0])
```

> 🏪 **Analogy — closing a store**
>
> When Kubernetes wants to stop a pod it sends **SIGTERM** ("we're closing"). A well-behaved store first **flips the sign to "Closed"** (`/ready` → 503) and waits a few seconds so nobody new walks in, then **locks the front door** (stops accepting connections) but **lets customers already inside finish** (in-flight requests) before turning off the lights. That's what `ready.Store(false)` + `time.Sleep(shutdownDelay)` + `srv.Shutdown(ctx)` do. Without it, users could see errors during every deploy.

The readiness flag is an `atomic.Bool`: it is written by the main goroutine and read by many request goroutines at the same time, and typed atomics make that safe without a mutex.

### Why timeouts?

```go
srv := &http.Server{
    ReadHeaderTimeout: 5 * time.Second,
    ReadTimeout:       10 * time.Second,
    WriteTimeout:      30 * time.Second,
    IdleTimeout:       120 * time.Second,
}
```

The old code used `http.ListenAndServe` directly, which has **no timeouts**. A malicious (or just very slow) client could open thousands of connections and send data one byte at a time, keeping the server busy forever (the *Slowloris* attack). Timeouts are like a shop assistant saying *"if you haven't said what you want in 5 seconds, next customer please"*.

## 3. Choosing the port

```go
port := cmp.Or(os.Getenv("PORT"), defaultPort)
```

`cmp.Or` returns the **first value that isn't empty**. Read it as: *"use `$PORT`, or else `8080`"*.

## 4. The router

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /health", healthHandler)
mux.Handle("GET /ready", readyHandler(ready))
mux.Handle("GET /metrics", promhttp.HandlerFor(prometheus.DefaultGatherer,
    promhttp.HandlerOpts{EnableOpenMetrics: true}))
mux.Handle("GET /", instrument(http.FileServerFS(static)))

return otelhttp.NewHandler(observe(mux), serviceName, otelhttp.WithFilter(...))
```

Since Go 1.22 a route pattern can start with an **HTTP method**. `"GET /health"` means:

- `GET /health` (and `HEAD /health`) → `200 OK`
- `POST /health` → `405 Method Not Allowed` (automatically!)

`"GET /"` is a catch-all: anything not matched by a more specific route goes to the file server, which returns `404` for files that don't exist.

We also create our **own** `ServeMux` instead of using the global `http.DefaultServeMux`. Global state is like a shared whiteboard in an office: anyone (including third-party libraries) can write on it. A private mux is your own notebook.

## 5. Middleware

```go
func instrument(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        opsProcessed.Inc()
        next.ServeHTTP(w, r)
    })
}
```

A **middleware** is a function that **wraps** another handler, adding behavior before/after it.

```mermaid
flowchart LR
    req([request]) --> o["otelhttp<br/>(span)"] --> ob["observe<br/>(histogram, JSON log)"] --> mux{{ServeMux}} --> mw["instrument<br/>(counter +1)"] --> fs["FileServer<br/>(sends the file)"] --> resp([response])
```

`observe` wraps the **whole mux** on purpose: after the mux picks a route it stores the pattern in `r.Pattern` (e.g. `"GET /"`), so `observe` can use the *route* — not the raw path — as the metric label and the span name.

> 🎁 **Analogy — gift wrapping**
>
> The file server is the gift. `instrument` is the wrapping paper with a counter printed on it. You can keep adding layers of wrapping (logging, authentication, compression...) without changing the gift itself.

## 6. Logs, metrics and traces

See [5. Observability](05-observability.md) for the JSON log format, the metrics and the tracing configuration. In short, the `traceHandler` type wraps the `slog` JSON handler and adds `trace_id`/`span_id` from the request context to every log line, so a log line can be linked to its trace.

## 7. Tests

[`app/main_test.go`](../app/main_test.go) uses `net/http/httptest` to start a **real server on a random port** and send requests to it. It checks each route, the `405` for wrong methods, readiness transitions and that the counter goes up. [`app/observability_test.go`](../app/observability_test.go) uses an in-memory span recorder to check spans, JSON logs with the right `trace_id`, metric labels and exemplars. Run them with:

```bash
cd app
make test   # go test -race -count=1 ./...
```

`-race` turns on Go's **race detector**, which catches bugs where two goroutines touch the same data at the same time. It needs a C compiler such as gcc (cgo): without one, `make test` shows a warning and runs the tests without `-race`.

## Modern Go practices applied

| Practice | Where |
|----------|-------|
| Method-aware routing (`"GET /path"`) | `newHandler` |
| `cmp.Or` for defaults | port selection |
| `log/slog` structured logs | `main`, `run` |
| `signal.NotifyContext` + graceful `Shutdown` | `run` |
| Wrapping errors with `%w` and checking with `errors.Is` | `run` |
| `http.FileServerFS` (Go 1.22+) | `newHandler` |
| `t.Context()` in tests (Go 1.24+) | `main_test.go` |
| Every returned error is handled | `writeProbe`, tests |
| Typed atomics (`atomic.Bool`) | readiness flag |
| `context.WithTimeoutCause` + `errors.Join` | graceful shutdown |
| `slices.Contains` | method/path checks in `observe` |

These follow the [Modern Go Guidelines](https://github.com/JetBrains/go-modern-guidelines) for the Go version declared in `app/go.mod`.
