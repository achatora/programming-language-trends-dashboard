package handler

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"programming-language-trends/backend/internal/response"
)

func writeError(w http.ResponseWriter, err error) {
	var validationErr queryValidationError
	switch {
	case errors.As(err, &validationErr):
		response.Error(w, http.StatusBadRequest, validationErr.code, validationErr.message)
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, http.StatusNotFound, "not_found", "requested resource was not found")
	default:
		response.Error(w, http.StatusInternalServerError, "internal_server_error", "an unexpected error occurred")
	}
}
