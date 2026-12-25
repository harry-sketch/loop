package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/harry-sketch/loop/internals/types"
)

func List(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, rowsErr := db.Query(`SELECT id, title, description, price, city, created_at
		 FROM listings
		 ORDER BY created_at DESC
		 LIMIT 100`)

		if rowsErr != nil {
			log.Printf("db.query: %v", rowsErr)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		defer rows.Close()

		listings := []types.Listing{}

		for rows.Next() {
			list := types.Listing{}

			scanErr := rows.Scan(&list.ID, &list.Title, &list.Description, &list.Price, &list.City, &list.Created_at)

			if scanErr != nil {
				log.Printf("rows.scan: %v", scanErr)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			listings = append(listings, list)

		}

		err := rows.Err()

		if err != nil {
			log.Printf("rows.err: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(listings)

	}
}
