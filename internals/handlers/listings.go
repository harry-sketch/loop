package handlers

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/harry-sketch/loop/internals/middleware"
	"github.com/harry-sketch/loop/internals/types"
)

type ListingHandler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewListingHandler(db *sql.DB, logger *slog.Logger) ListingHandler {
	return ListingHandler{
		db,
		logger,
	}
}

func (lh ListingHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	logger := lh.logger

	rows, rowsErr := lh.db.QueryContext(ctx, `SELECT id, title, description, price, city, created_at
			 FROM listings
			 ORDER BY created_at DESC
			 LIMIT 100`)

	if rowsErr != nil {
		logger.Error("db.queryContext", "row:error:", rowsErr)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	listings := []types.Listing{}

	for rows.Next() {
		list := types.Listing{}

		scanErr := rows.Scan(&list.ID, &list.Title, &list.Description, &list.Price, &list.City, &list.Created_at)

		if scanErr != nil {
			logger.Error("rows.scan", "error:", scanErr)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		listings = append(listings, list)

	}

	err := rows.Err()

	if err != nil {
		logger.Error("internal server error", "err:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(listings)

}

func (lh ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	requestCtxKeY := middleware.RequestIdFromConext(ctx)

	requestId := ctx.Value(requestCtxKeY).(string)

	logger := lh.logger

	deleteId := r.PathValue("id")

	_, deleteErr := lh.db.ExecContext(ctx, `DELETE FROM listings WHERE id = $1`, deleteId)

	if deleteErr != nil {
		logger.Error("delete failed", "listing_id:", deleteId, "requestId:", requestId, "err:", deleteErr)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (lh ListingHandler) Create(w http.ResponseWriter, r *http.Request) {}
