// main.go
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed static
var staticFiles embed.FS

func main() {
	// Creates a file subsystem from the embedded "static" folder.
	contentStatic, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err) // If the files cannot be loaded, the app will not even start (critical failure).
	}

	/* --- Health Check Endpoint ---
		  Returns 200 OK. Since the application is stateless, if the process is running
	    and managed to load the static files above, it is considered healthy.
	*/
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Configure the File Server to serve the frontend files.
	http.Handle("/", http.FileServer(http.FS(contentStatic)))

	// Define the port (default 8080 or via environment variable)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("⏳ Countdown app running in http://localhost:%s", port)
	log.Printf("💓 Health check in http://localhost:%s/health", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
