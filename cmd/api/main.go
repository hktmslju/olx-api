package main

import (
	"log"
	"net/http"
	"time"

	"github.com/hktmslju/olx-api/internal/config"
	"github.com/hktmslju/olx-api/internal/db"
	"github.com/hktmslju/olx-api/internal/handlers"
)

// // Step 1: Define what should happen when someone visits /health
// func healthHandler(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusCreated)
// 	w.Write([]byte(`{"status":"OLX API is running!"}`))
// }

func main() {

	cfg := config.MustLoad()

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	log.Println("Successfully connected to the database!")

	// Load environment variables from .env file and inject it into our current process
	// err := godotenv.Load() // := -> declare a new variable and assign a value
	// if err != nil {
	// 	log.Fatal("Error loading .env file")
	// }

	// Step 2: Connect the /health URL to healthHandler
	// http.HandleFunc("/health", healthHandler)
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handlers.HealthHandler)

	mux.HandleFunc("/listings", func(w http.ResponseWriter, r *http.Request) {
		handlers.ListingHandler(database, w, r)
	})

	mux.HandleFunc(
		"DELETE /listings/{id}",
		handlers.NewDeleteListingHandler(database),
	)

	// Step 3: Display a message in the terminal
	// log.Println("Server is running on %s", srv.Addr)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server is running on %s", srv.Addr)

	// Step 4: Start the HTTP server
	err = srv.ListenAndServe() // same Go variable used above but assigned with a new value

	if err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
