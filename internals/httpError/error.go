package httpError

import (
	"encoding/json"
	"net/http"
)

type Code struct {
	value string
}

var (
	CodeRateimited       = Code{value: "rate_limited"}
	CodeConflict         = Code{value: "conflict"}
	CodeForbidden        = Code{value: "forbidden"}
	CodeUnauthenticated  = Code{value: "unauthenticated"}
	CodeValidationFailed = Code{value: "validation_failed"}
	CodeMalformedJson    = Code{value: "malformed_json"}
	CodeNotFound         = Code{value: "not_found"}
	CodeInvalidID        = Code{value: "invalid_id"}
	CodeInternalError    = Code{value: "internal_error"}
	CodeBadRequest       = Code{value: "bad_request"}
)

type errorResponse struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

func Error(w http.ResponseWriter, statusCode int, message string, code Code) {

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(errorResponse{Error: errorPayload{Code: code, Message: message}})

}

func ValidationError(w http.ResponseWriter, statusCode int, message string, code Code, field string) {

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(errorResponse{Error: errorPayload{Code: code, Message: message, Field: field}})

}
