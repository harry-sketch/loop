package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/harry-sketch/loop/internals/httpError"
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

	requestId := middleware.RequestIdFromConext(ctx)

	rows, rowsErr := lh.db.QueryContext(ctx, `SELECT id, title, description, price, city, created_at
			 FROM listings
			 ORDER BY created_at DESC
			 LIMIT 100`)

	if rowsErr != nil {
		logger.Error("db.queryContext", "row:error:", rowsErr)
		httpError.Error(w, http.StatusInternalServerError, "internal server error", httpError.CodeInternalError)
		return
	}

	defer rows.Close()

	listings := []types.Listing{}

	for rows.Next() {
		list := types.Listing{}

		scanErr := rows.Scan(&list.ID, &list.Title, &list.Description, &list.Price, &list.City, &list.Created_at)

		if scanErr != nil {
			logger.Error("failed to query listings", "error:", scanErr)
			httpError.Error(w, http.StatusInternalServerError, "internal server error", httpError.CodeInternalError)
			return
		}

		listings = append(listings, list)

	}

	err := rows.Err()

	if err != nil {
		lh.logger.Error("failed to insert listing", "requestId:", requestId, "err:", err)
		httpError.Error(w, http.StatusInternalServerError, "internal server error", httpError.CodeInternalError)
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
		httpError.Error(w, http.StatusInternalServerError, "Something went wrong", httpError.CodeInternalError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (lh ListingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var listing CreateListingRequest

	ctx := r.Context()

	requestId := middleware.RequestIdFromConext(ctx)

	if parsingErr := json.NewDecoder(r.Body).Decode(&listing); parsingErr != nil {
		lh.logger.Error("parsing failed", "requestId:", requestId, "err:", parsingErr)
		httpError.Error(w, http.StatusBadRequest, "Invalid Body", httpError.CodeMalformedJson)
		return
	}

	if err := listing.HandleValidation(); err != nil {
		var validationError *ValidationError
		errors.As(err, &validationError)

		httpError.ValidationError(w, http.StatusUnprocessableEntity, err.Error(), httpError.CodeValidationFailed, validationError.Field)
		return
	}

	row := lh.db.QueryRowContext(ctx,
		`INSERT INTO listings (title, description, price, city) VALUES ($1, $2, $3, $4) RETURNING id, title, created_at`,
		listing.Title, listing.Description, listing.Price, listing.City)

	var outputListing CreateListingResponse

	scanErr := row.Scan(&outputListing.ID, &outputListing.Title, &outputListing.Created_at)

	if scanErr != nil {
		lh.logger.Error("failed to insert listing", "requestId:", requestId, "err:", scanErr)
		httpError.Error(w, http.StatusInternalServerError, "internal server error", httpError.CodeInternalError)
		return
	}

	err := row.Err()

	if err != nil {
		lh.logger.Error("internal server error", "requestId:", requestId, "err:", err)
		httpError.Error(w, http.StatusInternalServerError, "internal server error", httpError.CodeInternalError)
		return
	}

	lh.logger.Info("Listing created", "requestId:", requestId, "listing_id", outputListing.ID)

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(outputListing)

}
