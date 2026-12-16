package handlers

import "net/http"

// Step 1: Define what should happen when someone visits /health
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"OLX API is running !"}`))
}
