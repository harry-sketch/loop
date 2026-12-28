package handlers

import (
	"fmt"
	"strings"
	"time"
)

type CreateListingRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
}

type CreateListingResponse struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Created_at time.Time `json:"created_at"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (req *CreateListingRequest) HandleValidation() error {
	title := req.Title
	description := req.Description
	city := req.City

	if strings.TrimSpace(title) == "" {
		return &ValidationError{
			Field:   "title",
			Message: "title: must be required",
		}
	}

	if strings.TrimSpace(description) == "" {
		return &ValidationError{
			Field:   "description",
			Message: "description: must be required",
		}
	}

	if strings.TrimSpace(city) == "" {
		return &ValidationError{
			Field:   "city",
			Message: "city: must be required",
		}
	}

	return nil
}
