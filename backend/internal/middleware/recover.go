package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"programming-language-trends/backend/internal/response"
)

func Recover(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered", slog.String("panic", fmt.Sprint(rec)))
				response.Error(w, http.StatusInternalServerError, "internal_server_error", "an unexpected error occurred")
			}
		}()

		next.ServeHTTP(w, r)
	})
}
