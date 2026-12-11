// Command countdown serves a stateless countdown timer web application.
//
// The frontend (HTML/CSS/JS) is embedded in the binary, so the program has
// no runtime file dependencies. It exposes liveness (/health) and readiness
// (/ready) endpoints for Kubernetes probes, Prometheus metrics (/metrics),
// JSON logs correlated with traces and, when configured through the standard
// OTEL_* variables, OpenTelemetry traces over OTLP/HTTP.
//
// Environment variables:
//
//	PORT                         listen port (default 8080)
//	SHUTDOWN_DELAY               time to report "not ready" before closing (default 5s)
//	LOG_FORMAT                   json (default) or text
//	LOG_LEVEL                    debug, info (default), warn or error
//	OTEL_EXPORTER_OTLP_ENDPOINT  enables tracing, e.g. http://alloy:4318
package main

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	defaultPort = "8080"
	// defaultShutdownDelay is how long the server keeps serving after SIGTERM
	// while reporting "not ready", so Kubernetes can remove the pod from the
	// Service endpoints before connections start being refused.
	defaultShutdownDelay = "5s"
	shutdownTimeout      = 10 * time.Second
)

var errShutdownTimeout = errors.New("graceful shutdown timed out")

//go:embed static
var staticFiles embed.FS

func main() {
	logger, err := newLogger(os.Stdout, os.Getenv("LOG_FORMAT"), os.Getenv("LOG_LEVEL"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run configures telemetry and the HTTP server, starts it and blocks until
// the process receives SIGINT/SIGTERM, then shuts everything down gracefully.
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return fmt.Errorf("loading embedded static files: %w", err)
	}

	port := cmp.Or(os.Getenv("PORT"), defaultPort)
	shutdownDelay, err := time.ParseDuration(cmp.Or(os.Getenv("SHUTDOWN_DELAY"), defaultShutdownDelay))
	if err != nil || shutdownDelay < 0 {
		return fmt.Errorf("invalid SHUTDOWN_DELAY %q: must be a non-negative duration such as 5s", os.Getenv("SHUTDOWN_DELAY"))
	}

	shutdownTracing, err := setupTracing(ctx)
	if err != nil {
		return err
	}
	defer func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTracing(flushCtx); err != nil {
			slog.Warn("flushing traces", "error", err)
		}
	}()
	buildInfo.WithLabelValues(version).Set(1)

	var ready atomic.Bool
	srv := &http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           newHandler(static, &ready),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Bind the port before reporting ready, so a busy port fails right away
	// instead of logging "started" and marking the pod as ready.
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", srv.Addr, err)
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.Serve(ln)
	}()
	ready.Store(true)
	slog.Info("⏳ countdown server started",
		"version", version,
		"url", "http://localhost:"+port,
		"liveness", "/health",
		"readiness", "/ready",
		"metrics", "/metrics",
		"tracing", tracingEnabled(),
	)

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serving on %s: %w", srv.Addr, err)
		}
		return nil
	case <-ctx.Done():
		stop() // a second Ctrl+C/SIGTERM now kills the process immediately
	}

	// Fail readiness first and keep serving for a while, so the load balancer
	// stops sending new traffic before the listener is closed.
	ready.Store(false)
	slog.Info("shutdown signal received, marked as not ready", "delay", shutdownDelay.String())
	time.Sleep(shutdownDelay)

	slog.Info("draining connections")
	shutdownCtx, cancel := context.WithTimeoutCause(context.Background(), shutdownTimeout, errShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", errors.Join(err, context.Cause(shutdownCtx)))
	}
	slog.Info("server stopped")
	return nil
}
