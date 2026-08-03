package response

import (
	"encoding/json"
	"net/http"
)

type ErrorBody struct {
	Error APIError `json:"error"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type SuccessBody struct {
	Data any `json:"data"`
	Meta any `json:"meta,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data any, meta any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(SuccessBody{
		Data: data,
		Meta: meta,
	})
}

func Error(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(ErrorBody{
		Error: APIError{
			Code:    code,
			Message: message,
		},
	})
}
