package main

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"sync/atomic"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// newHandler builds the application router. ready controls the answer of
// the readiness endpoint.
//
// Method-aware patterns ("GET /path") make the mux answer
// 405 Method Not Allowed for anything other than GET/HEAD.
//
// Middleware order (outer → inner): otelhttp (span) → observe (metrics,
// logs, span name) → mux → handler.
func newHandler(static fs.FS, ready *atomic.Bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.Handle("GET /ready", readyHandler(ready))
	// OpenMetrics is required to expose exemplars (trace_id) to Prometheus.
	mux.Handle("GET /metrics", promhttp.HandlerFor(prometheus.DefaultGatherer, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	}))
	mux.Handle("GET /", instrument(securityHeaders(http.FileServerFS(static))))

	return otelhttp.NewHandler(observe(mux), serviceName,
		otelhttp.WithFilter(func(r *http.Request) bool {
			return !slices.Contains(quietPaths, r.URL.Path) // don't trace probes/scrapes
		}),
	)
}

// contentSecurityPolicy only allows resources served by the app itself: the
// web interface is self-contained (no CDN, web fonts, inline scripts or
// inline styles), and this policy keeps it that way.
const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; " +
	"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// securityHeaders adds browser hardening headers to the web interface.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// healthHandler answers the Kubernetes liveness probe: 200 while the
// process is able to serve HTTP at all.
func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeProbe(w, http.StatusOK, "OK")
}

// readyHandler answers the Kubernetes readiness probe: 200 while the server
// accepts traffic, 503 before startup completes and during shutdown.
func readyHandler(ready *atomic.Bool) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if ready.Load() {
			writeProbe(w, http.StatusOK, "READY")
			return
		}
		writeProbe(w, http.StatusServiceUnavailable, "NOT READY")
	}
}

func writeProbe(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if _, err := io.WriteString(w, body); err != nil {
		slog.Warn("writing probe response", "error", err)
	}
}
