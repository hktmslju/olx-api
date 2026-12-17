package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

func NewDeleteListingHandler(database *sql.DB) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		result, err := database.ExecContext( //result: information about the execution.
			r.Context(),
			"DELETE FROM listings WHERE id = $1",
			id,
		)

		if err != nil {
			log.Printf("Failed to delete listing: %v", err)
			http.Error(w, "Failed to delete listing", http.StatusInternalServerError)
			return
		}

		rowsAffected, err := result.RowsAffected() //Checks whether Go could retrieve the number of affected rows from the result.
		if err != nil {
			log.Printf("Failed to check deleted listing: %v", err)
			http.Error(w, "Failed to delete listing", http.StatusInternalServerError)
			return
		}

		if rowsAffected == 0 {
			http.Error(w, "Listing not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Listing deleted successfully",
		})
	}
}

// -> Think of it like asking a shopkeeper to remove a product from inventory:
// 1. You ask the shopkeeper to remove product ID 2.
// 2. The shopkeeper attempts the operation.
// 3. You ask, "How many products did you actually remove?"
// 4. If the answer is 1, success.
// 5. If the answer is 0, that product wasn't there.
// 6. If the operation itself failed, it's a server error.
