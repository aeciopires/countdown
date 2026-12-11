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
    srv --> ln[Open the port<br/>net.ListenConfig.Listen]
    ln -- port busy --> fail
    ln --> go[Serve in a goroutine<br/>ready = true]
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

The port is opened **before** `ready` becomes `true` and the "server started" log line is written. If the port is already in use the program stops right away with a clear error, instead of announcing that it started and reporting itself as ready.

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
mux.Handle("GET /", instrument(securityHeaders(http.FileServerFS(static))))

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
    req([request]) --> o["otelhttp<br/>(span)"] --> ob["observe<br/>(histogram, JSON log)"] --> mux{{ServeMux}} --> mw["instrument<br/>(counter +1)"] --> sh["securityHeaders<br/>(CSP...)"] --> fs["FileServer<br/>(sends the file)"] --> resp([response])
```

`observe` wraps the **whole mux** on purpose: after the mux picks a route it stores the pattern in `r.Pattern` (e.g. `"GET /"`), so `observe` can use the *route* — not the raw path — as the metric label and the span name.

> 🎁 **Analogy — gift wrapping**
>
> The file server is the gift. `instrument` is the wrapping paper with a counter printed on it. You can keep adding layers of wrapping (logging, authentication, compression...) without changing the gift itself.

### Security headers

`securityHeaders` adds browser hardening headers to every file of the web interface:

| Header | Value | Why |
|--------|-------|-----|
| `Content-Security-Policy` | `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; ... frame-ancestors 'none'` | The browser only runs scripts/styles/images **served by the app itself**: no CDN, no inline code, no embedding in other sites' frames. It keeps the interface self-contained and blocks injected scripts (XSS) |
| `X-Content-Type-Options` | `nosniff` | The browser trusts the declared file type |
| `Referrer-Policy` | `no-referrer` | Following the author link does not leak the timer's URL |
| `Cross-Origin-Opener-Policy` | `same-origin` | Isolates the page from windows opened by other sites |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=()` | The timer never needs them |

> 🛂 **Analogy — a guest list**
>
> The CSP is the guest list at the door of the page: only people from "our house" (`'self'`) get in. Anyone else, even if invited by a malicious link, is refused by the browser.

`frame-ancestors 'none'` means the timer cannot be shown inside an `<iframe>` of another site. If you need that (for example, a dashboard panel), change `contentSecurityPolicy` in [`app/handlers.go`](../app/handlers.go).

## 6. Logs, metrics and traces

See [5. Observability](05-observability.md) for the JSON log format, the metrics and the tracing configuration. In short, the `traceHandler` type wraps the `slog` JSON handler and adds `trace_id`/`span_id` from the request context to every log line, so a log line can be linked to its trace.

## 7. Tests

[`app/main_test.go`](../app/main_test.go) uses `net/http/httptest` to start a **real server on a random port** and send requests to it. It checks each route, the `405` for wrong methods, readiness transitions, that the counter goes up, the security headers and that no file in `app/static/` points to another site (`TestStaticIsSelfContained`). [`app/observability_test.go`](../app/observability_test.go) uses an in-memory span recorder to check spans, JSON logs with the right `trace_id`, metric labels and exemplars. The server ends the span and writes the access log **after** the response is sent, so these tests wait for them (`endedSpans`, `logBuffer.waitLines`) instead of reading them right after the request. Run them with:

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
| `net.ListenConfig.Listen` (context-aware) + `srv.Serve` | opening the port before reporting ready |
| `encoding/json/v2` | log tests |

These follow the [Modern Go Guidelines](https://github.com/JetBrains/go-modern-guidelines) (JetBrains) for the Go version declared in `app/go.mod`.

### How to apply the guidelines

The guidelines are a small CLI that lists the modern idioms **for the Go version of the project** (newest first), for example "use `errors.AsType`", "use `wg.Go`", "use `t.Context()` in tests". Claude Code uses it through the `modern-go-guidelines:use-modern-go` skill (see [CLAUDE.md](../CLAUDE.md)); you can install the same plugin from the [repository](https://github.com/JetBrains/go-modern-guidelines).

```mermaid
flowchart LR
    edit[About to change<br/>a .go file] --> list["list --file-path app/main.go<br/>(Go version from go.mod)"]
    list --> read[Read the whole list]
    read --> apply{Guideline<br/>applies?}
    apply -- yes --> code[Write the modern form]
    apply -- not sure --> explain["explain &lt;id&gt;"] --> apply
```

> 📏 **Analogy — the building code**
>
> Building codes change: what was allowed 10 years ago may now have a better, safer way. The guidelines are the **current building code for your Go version**. Old code nearby is not a reason to keep the old way.

Rules: read the full `list` output (don't cut it with `head`/`grep`), follow a guideline even when nearby code uses the older pattern, and run `explain <id>` before skipping one that looks relevant. Tests follow the same rules (`t.Context()`, `b.Loop()`, `wg.Go`).
