// main.go
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

//go:embed static
var staticFiles embed.FS

// Define Prometheus metrics globally
var (
	// Counter: total number of requests served by the application.
	// We use promauto to automatically register this metric.
	opsProcessed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "countdown_processed_ops_total",
		Help: "The total number of processed requests.",
	})
)

func main() {
	// Create a filesystem subtree from the embedded "static" folder
	contentStatic, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err) // Critical failure if static files cannot be loaded
	}

	// --- Health Check Endpoint ---
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// --- Metrics Endpoint (Prometheus Standard) ---
	// promhttp.Handler() automatically includes the Default Registry,
	// which contains the `opsProcessed` counter AND the standard Go and Process collectors.
	http.Handle("/metrics", promhttp.Handler())

	// --- Static Files Handler (with middleware) ---
	fileHandler := http.FileServer(http.FS(contentStatic))

	// Wrap the file handler with instrumentation to count requests and increment the Prometheus counter
	http.Handle("/", instrument(fileHandler))

	// Set port (default 8080 or via environment variable)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("⏳ Countdown Server started at http://localhost:%s", port)
	log.Printf("💓 Health check available at http://localhost:%s/health", port)
	log.Printf("📊 Prometheus Metrics available at http://localhost:%s/metrics", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

// instrument is a middleware that increments the Prometheus counter
func instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Increment Prometheus Counter
		opsProcessed.Inc()

		next.ServeHTTP(w, r)
	})
}
