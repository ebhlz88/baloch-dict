package utils

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type apiFunc func(w http.ResponseWriter, r *http.Request) error

func MakeHTTPHandlerFunc(f apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func WriteJSONResponse(w http.ResponseWriter, statusCode int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(v)
}

type APIError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// GenerateUUID returns a new UUID string
func GenerateUUID() string {
	return uuid.NewString() //dfasfsdfasdfs
}
