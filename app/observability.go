package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const serviceName = "countdown"

// version is overridden at build time with -ldflags "-X main.version=<VERSION>".
var version = "dev"

// ---------------------------------------------------------------- metrics ---

var (
	// opsProcessed counts every request served by the static file handler.
	opsProcessed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "countdown_processed_ops_total",
		Help: "The total number of processed requests.",
	})

	// httpDuration measures every HTTP request. Samples carry the trace_id as
	// an exemplar so Grafana can jump from a latency spike to the trace.
	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "countdown_http_request_duration_seconds",
		Help:    "Duration of HTTP requests in seconds.",
		Buckets: []float64{.0005, .001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5},
	}, []string{"method", "route", "code"})

	buildInfo = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "countdown_build_info",
		Help: "Build information of the running binary (always 1).",
	}, []string{"version"})
)

// knownMethods bounds the cardinality of the "method" label.
var knownMethods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
	http.MethodPatch, http.MethodDelete, http.MethodOptions,
}

// quietPaths are probe/scrape endpoints: not traced and logged at DEBUG level.
var quietPaths = []string{"/health", "/ready", "/metrics"}

// ---------------------------------------------------------------- logging ---

// newLogger builds the application logger. format is "json" (default, best
// for Loki) or "text"; level is debug, info (default), warn or error.
func newLogger(w io.Writer, format, level string) (*slog.Logger, error) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(cmp.Or(level, "info"))); err != nil {
		return nil, fmt.Errorf("invalid LOG_LEVEL %q: %w", level, err)
	}
	opts := &slog.HandlerOptions{Level: lvl}

	var h slog.Handler
	switch strings.ToLower(cmp.Or(format, "json")) {
	case "json":
		h = slog.NewJSONHandler(w, opts)
	case "text":
		h = slog.NewTextHandler(w, opts)
	default:
		return nil, fmt.Errorf("invalid LOG_FORMAT %q: use json or text", format)
	}
	return slog.New(traceHandler{h}).With("service", serviceName), nil
}

// traceHandler adds trace_id/span_id from the context to every log record,
// which lets Grafana link a log line in Loki to its trace in Tempo/Jaeger.
type traceHandler struct{ slog.Handler }

func (h traceHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.Handler.Handle(ctx, r)
}

func (h traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceHandler{h.Handler.WithAttrs(attrs)}
}

func (h traceHandler) WithGroup(name string) slog.Handler {
	return traceHandler{h.Handler.WithGroup(name)}
}

// ---------------------------------------------------------------- tracing ---

// tracingEnabled reports whether an OTLP endpoint was configured through the
// standard OpenTelemetry environment variables.
func tracingEnabled() bool {
	if strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") {
		return false
	}
	return cmp.Or(os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"), os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) != ""
}

// setupTracing installs the global W3C propagator and, when an OTLP endpoint
// is configured, a tracer provider exporting spans over OTLP/HTTP. The
// exporter honors the standard OTEL_* variables (endpoint, headers, sampler...).
// The returned function flushes pending spans and must be called on exit.
func setupTracing(ctx context.Context) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	if !tracingEnabled() {
		return func(context.Context) error { return nil }, nil
	}

	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating OTLP trace exporter: %w", err)
	}

	// Later options win, so OTEL_SERVICE_NAME/OTEL_RESOURCE_ATTRIBUTES override the defaults.
	res, err := resource.New(ctx,
		resource.WithAttributes(
			attribute.String("service.name", serviceName),
			attribute.String("service.version", version),
		),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithFromEnv(),
	)
	if err != nil {
		return nil, fmt.Errorf("creating OpenTelemetry resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

// ------------------------------------------------------------- middleware ---

// statusRecorder captures the status code written by the wrapped handler.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap lets http.ResponseController reach the original ResponseWriter.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// observe records the latency histogram (with trace exemplars), names the
// current span after the matched route and writes one access log per request.
// It must wrap the ServeMux: the mux sets r.Pattern on the same request.
func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		elapsed := time.Since(start)

		ctx := r.Context()
		route := "unmatched"
		if _, path, ok := strings.Cut(r.Pattern, " "); ok {
			route = path
		}

		span := trace.SpanFromContext(ctx)
		if r.Pattern != "" {
			span.SetName(r.Pattern)
			span.SetAttributes(attribute.String("http.route", route))
		}

		method := r.Method
		if !slices.Contains(knownMethods, method) {
			method = "OTHER"
		}
		obs := httpDuration.WithLabelValues(method, route, strconv.Itoa(rec.status))
		if eo, ok := obs.(prometheus.ExemplarObserver); ok && span.SpanContext().IsSampled() {
			eo.ObserveWithExemplar(elapsed.Seconds(), prometheus.Labels{"trace_id": span.SpanContext().TraceID().String()})
		} else {
			obs.Observe(elapsed.Seconds())
		}

		level := slog.LevelInfo
		if slices.Contains(quietPaths, r.URL.Path) {
			level = slog.LevelDebug
		}
		slog.Log(ctx, level, "http request",
			"method", r.Method,
			"path", r.URL.Path,
			"route", route,
			"status", rec.status,
			"duration_ms", float64(elapsed.Microseconds())/1000,
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)
	})
}

// instrument is a middleware that increments the Prometheus counter
// before delegating to the next handler.
func instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		opsProcessed.Inc()
		next.ServeHTTP(w, r)
	})
}
