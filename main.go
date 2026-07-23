package main

import (
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	serverAddr     = "127.0.0.1:8080"
	minNameLength    = 2
	minAddressLength = 5
)

// HealthResponse is returned by GET /api/health.
type HealthResponse struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// loggingMiddleware logs the HTTP method, path, and request duration.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET requests are allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Hello from Go Server! Your request was successful.")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET requests are allowed", http.StatusMethodNotAllowed)
		return
	}

	response := HealthResponse{
		Status:    "ok",
		Message:   "Go Server is running properly",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to write health response: %v", err)
	}
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not read form data. Please try again.", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	address := strings.TrimSpace(r.FormValue("address"))

	if name == "" {
		http.Error(w, "Name is required.", http.StatusBadRequest)
		return
	}
	if len(name) < minNameLength {
		http.Error(w, fmt.Sprintf("Name must be at least %d characters.", minNameLength), http.StatusBadRequest)
		return
	}
	if address == "" {
		http.Error(w, "Address is required.", http.StatusBadRequest)
		return
	}
	if len(address) < minAddressLength {
		http.Error(w, fmt.Sprintf("Address must be at least %d characters.", minAddressLength), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Form Submitted</title>
    <link rel="stylesheet" href="/style.css">
</head>
<body>
    <main class="container">
        <section class="card success-card">
            <h1>Form Submitted Successfully</h1>
            <p>Thank you! We received your details.</p>
            <dl class="details">
                <dt>Name</dt>
                <dd>%s</dd>
                <dt>Address</dt>
                <dd>%s</dd>
            </dl>
            <a class="button" href="/form.html">Submit Another Response</a>
            <a class="button button-secondary" href="/">Back to Home</a>
        </section>
    </main>
</body>
</html>`, html.EscapeString(name), html.EscapeString(address))
}

func main() {
	mux := http.NewServeMux()

	staticFiles := http.FileServer(http.Dir("./static"))
	mux.Handle("/", staticFiles)
	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/form", formHandler)
	mux.HandleFunc("/api/health", healthHandler)

	server := &http.Server{
		Addr:         serverAddr,
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting Go Server at http://%s", serverAddr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
