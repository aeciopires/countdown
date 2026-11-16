package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/prometheus/common/expfmt"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// useSpanRecorder installs an in-memory tracer provider for the test.
// Tests using it must not run in parallel because the provider is global.
func useSpanRecorder(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		if err := tp.Shutdown(context.Background()); err != nil {
			t.Errorf("tracer provider shutdown: %v", err)
		}
	})
	return recorder
}

// useJSONLogs captures the default slog logger output as JSON.
func useJSONLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	logger, err := newLogger(&buf, "json", "debug")
	if err != nil {
		t.Fatalf("newLogger: %v", err)
	}
	previous := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

func TestTracingNamesSpansAfterRoutesAndSkipsProbes(t *testing.T) {
	recorder := useSpanRecorder(t)
	srv := newReadyServer(t)

	doRequest(t, http.MethodGet, srv.URL+"/script.js")
	doRequest(t, http.MethodGet, srv.URL+"/health")
	doRequest(t, http.MethodGet, srv.URL+"/ready")
	doRequest(t, http.MethodGet, srv.URL+"/metrics")

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1 (probes and /metrics must not be traced)", len(spans))
	}
	if got := spans[0].Name(); got != "GET /" {
		t.Errorf("span name = %q, want %q", got, "GET /")
	}
}

func TestAccessLogIsJSONWithTraceID(t *testing.T) {
	recorder := useSpanRecorder(t)
	logs := useJSONLogs(t)
	srv := newReadyServer(t)

	doRequest(t, http.MethodGet, srv.URL+"/style.css")

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}
	wantTraceID := spans[0].SpanContext().TraceID().String()

	var entry struct {
		Level   string `json:"level"`
		Msg     string `json:"msg"`
		Service string `json:"service"`
		Method  string `json:"method"`
		Path    string `json:"path"`
		Route   string `json:"route"`
		Status  int    `json:"status"`
		TraceID string `json:"trace_id"`
		SpanID  string `json:"span_id"`
	}
	line, _, _ := strings.Cut(logs.String(), "\n")
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("log line is not valid JSON: %v\n%s", err, line)
	}

	if entry.Level != "INFO" || entry.Msg != "http request" || entry.Service != serviceName {
		t.Errorf("unexpected level/msg/service: %+v", entry)
	}
	if entry.Method != http.MethodGet || entry.Path != "/style.css" || entry.Route != "/" || entry.Status != http.StatusOK {
		t.Errorf("unexpected request fields: %+v", entry)
	}
	if entry.TraceID != wantTraceID || entry.SpanID == "" {
		t.Errorf("trace_id = %q, want %q (span_id %q)", entry.TraceID, wantTraceID, entry.SpanID)
	}
}

func TestProbeLogsAreDebug(t *testing.T) {
	logs := useJSONLogs(t)
	srv := newReadyServer(t)

	doRequest(t, http.MethodGet, srv.URL+"/health")

	if !strings.Contains(logs.String(), `"level":"DEBUG"`) {
		t.Errorf("probe request should be logged at DEBUG, got: %s", logs.String())
	}
}

func TestHistogramUsesRouteLabels(t *testing.T) {
	srv := newReadyServer(t)
	before := testutil.CollectAndCount(httpDuration)

	doRequest(t, http.MethodGet, srv.URL+"/does-not-exist-1")
	doRequest(t, http.MethodGet, srv.URL+"/does-not-exist-2")
	doRequest(t, http.MethodPost, srv.URL+"/health")
	doRequest(t, "BREW", srv.URL+"/")

	out, err := testutil.CollectAndFormat(httpDuration, expfmt.TypeTextPlain, "countdown_http_request_duration_seconds")
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	// The two 404s share {GET,/,404}; 405s use route "unmatched"; unknown methods become OTHER.
	for _, want := range []string{
		`code="404",method="GET",route="/"`,
		`code="405",method="POST",route="unmatched"`,
		`code="405",method="OTHER",route="unmatched"`,
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("series {%s} missing in:\n%s", want, out)
		}
	}
	if added := testutil.CollectAndCount(httpDuration) - before; added > 3 {
		t.Errorf("request paths leaked into labels: %d new series", added)
	}
}

func TestMetricsExposeExemplars(t *testing.T) {
	useSpanRecorder(t)
	srv := newReadyServer(t)
	doRequest(t, http.MethodGet, srv.URL+"/")

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil)
	req.Header.Set("Accept", "application/openmetrics-text; version=1.0.0")
	rec := httptest.NewRecorder()
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		t.Fatal(err)
	}
	var ready atomic.Bool
	newHandler(static, &ready).ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), `# {trace_id="`) {
		t.Error("OpenMetrics output has no trace_id exemplar")
	}
}

func TestNewLoggerValidatesInput(t *testing.T) {
	for _, tc := range []struct{ format, level string }{{"xml", ""}, {"", "verbose"}} {
		if _, err := newLogger(&bytes.Buffer{}, tc.format, tc.level); err == nil {
			t.Errorf("newLogger(%q, %q) should fail", tc.format, tc.level)
		}
	}
}
