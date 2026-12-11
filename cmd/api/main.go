package main

import (
	"log"
	"net/http"
	"time"
)

// Step 1: Define what should happen when someone visits /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"OLX API is running!"}`))
}

func main() {

	// Step 2: Connect the /health URL to healthHandler
	// http.HandleFunc("/health", healthHandler)
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)

	// Step 3: Display a message in the terminal
	log.Println("Server running on port 8090")

	srv := http.Server{
		Addr:         ":8090",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Step 4: Start the HTTP server
	err := srv.ListenAndServe()

	if err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
