package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/harry-sketch/loop/internals/types"
)

type ListingHandler struct {
	db *sql.DB
}

func NewListingHandler(db *sql.DB) ListingHandler {
	return ListingHandler{
		db,
	}
}

func (lh ListingHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	rows, rowsErr := lh.db.QueryContext(ctx, `SELECT id, title, description, price, city, created_at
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

func (lh ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	deleteId := r.PathValue("id")

	_, deleteErr := lh.db.ExecContext(ctx, `DELETE FROM listings WHERE id = $1`, deleteId)

	if deleteErr != nil {
		log.Printf("delete.exec: %v", deleteErr)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (lh ListingHandler) Create(w http.ResponseWriter, r *http.Request) {}
