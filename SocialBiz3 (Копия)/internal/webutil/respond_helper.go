package webutil

import (
	"encoding/json"
	"net/http"
)

type APIError interface {
	error
	HTTPStatus() int
}

func RespondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {

	}
}

// 400 - BadRequest
func RespondWithError(w http.ResponseWriter, err error) {
	statusCode := http.StatusInternalServerError
	message := "Internal server error. Try again"

	if apiErr, ok := err.(APIError); ok {
		statusCode = apiErr.HTTPStatus()
		message = apiErr.Error()
	}

	RespondWithJSON(w, statusCode, map[string]string{"error": message})
}
