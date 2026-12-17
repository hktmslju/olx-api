package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

type Listing struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
}

func ListingHandler(database *sql.DB, w http.ResponseWriter, r *http.Request) {

	rows, err := database.QueryContext(
		r.Context(),
		"SELECT id, title, description, price, city FROM listings",
	)

	if err != nil {
		log.Printf("Failed to fetch listings: %v", err)
		http.Error(w, "Failed to fetch listings", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	listings := make([]Listing, 0)

	for rows.Next() {
		var listing Listing

		err := rows.Scan(
			&listing.ID,
			&listing.Title,
			&listing.Description,
			&listing.Price,
			&listing.City,
		)

		if err != nil {
			log.Printf("Failed to scan listing: %v", err)
			http.Error(w, "Failed to read listings", http.StatusInternalServerError)
			return
		}

		listings = append(listings, listing)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Error iterating listings: %v", err)
		http.Error(w, "Failed to read listings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(listings)
}
