package main

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func newTestServer(t *testing.T, ready *atomic.Bool) *httptest.Server {
	t.Helper()
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	srv := httptest.NewServer(newHandler(static, ready))
	t.Cleanup(srv.Close)
	return srv
}

func newReadyServer(t *testing.T) *httptest.Server {
	t.Helper()
	var ready atomic.Bool
	ready.Store(true)
	return newTestServer(t, &ready)
}

func doRequest(t *testing.T, method, url string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	t.Cleanup(func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	})
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, string(body)
}

func TestRoutes(t *testing.T) {
	srv := newReadyServer(t)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"health", http.MethodGet, "/health", http.StatusOK, "OK"},
		{"health HEAD", http.MethodHead, "/health", http.StatusOK, ""},
		{"health POST not allowed", http.MethodPost, "/health", http.StatusMethodNotAllowed, ""},
		{"ready", http.MethodGet, "/ready", http.StatusOK, "READY"},
		{"ready POST not allowed", http.MethodPost, "/ready", http.StatusMethodNotAllowed, ""},
		{"index", http.MethodGet, "/", http.StatusOK, "<title>"},
		{"script", http.MethodGet, "/script.js", http.StatusOK, "startTimer"},
		{"style", http.MethodGet, "/style.css", http.StatusOK, ".display"},
		{"theme", http.MethodGet, "/theme.js", http.StatusOK, "data-theme"},
		{"logo", http.MethodGet, "/logo.svg", http.StatusOK, "<svg"},
		{"not found", http.MethodGet, "/does-not-exist", http.StatusNotFound, ""},
		{"metrics", http.MethodGet, "/metrics", http.StatusOK, "countdown_processed_ops_total"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, body := doRequest(t, tt.method, srv.URL+tt.path)
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if !strings.Contains(body, tt.wantBody) {
				t.Errorf("body does not contain %q", tt.wantBody)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	srv := newReadyServer(t)

	resp, _ := doRequest(t, http.MethodGet, srv.URL+"/")
	want := map[string]string{
		"Content-Security-Policy": contentSecurityPolicy,
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
	}
	for name, value := range want {
		if got := resp.Header.Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if !strings.Contains(contentSecurityPolicy, "default-src 'self'") {
		t.Errorf("CSP must only allow same-origin resources: %q", contentSecurityPolicy)
	}
}

// TestStaticIsSelfContained keeps the web interface free of external
// resources (CDNs, web fonts...): only the author's link may point outside.
func TestStaticIsSelfContained(t *testing.T) {
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	const allowed = "https://linktr.ee/aeciopires"
	err = fs.WalkDir(static, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(static, path)
		if err != nil {
			return err
		}
		content := strings.ReplaceAll(string(data), allowed, "")
		content = strings.ReplaceAll(content, "http://www.w3.org/2000/svg", "") // XML namespace, not a request
		for _, scheme := range []string{"http://", "https://", "//fonts.", "@import"} {
			if strings.Contains(content, scheme) {
				t.Errorf("%s references an external resource (%q)", path, scheme)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking static files: %v", err)
	}
}

func TestReadinessFollowsState(t *testing.T) {
	var ready atomic.Bool
	srv := newTestServer(t, &ready)

	steps := []struct {
		name       string
		ready      bool
		wantStatus int
		wantBody   string
	}{
		{"starting", false, http.StatusServiceUnavailable, "NOT READY"},
		{"serving", true, http.StatusOK, "READY"},
		{"shutting down", false, http.StatusServiceUnavailable, "NOT READY"},
	}
	for _, step := range steps {
		ready.Store(step.ready)
		resp, body := doRequest(t, http.MethodGet, srv.URL+"/ready")
		if resp.StatusCode != step.wantStatus || body != step.wantBody {
			t.Errorf("%s: got %d %q, want %d %q", step.name, resp.StatusCode, body, step.wantStatus, step.wantBody)
		}
		// Liveness must stay OK regardless of readiness.
		if resp, _ := doRequest(t, http.MethodGet, srv.URL+"/health"); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: /health status = %d, want 200", step.name, resp.StatusCode)
		}
	}
}

func TestInstrumentIncrementsCounter(t *testing.T) {
	srv := newReadyServer(t)

	before := testutil.ToFloat64(opsProcessed)
	doRequest(t, http.MethodGet, srv.URL+"/")
	doRequest(t, http.MethodGet, srv.URL+"/health") // not instrumented

	if got := testutil.ToFloat64(opsProcessed) - before; got != 1 {
		t.Errorf("counter delta = %v, want 1", got)
	}
}

// TestMain silences the default logger; tests that check logs install their own.
func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	os.Exit(m.Run())
}
