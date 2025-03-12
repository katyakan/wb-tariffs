package handlers

import (
	"encoding/json"
	"net/http"

	"gophkeeper/internal/shared/types"

	"github.com/google/uuid"
)


func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}


func writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}


func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := types.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Code:    statusCode,
		Message: message,
	}
	writeJSONResponse(w, statusCode, response)
}


func getUserIDFromContext(r *http.Request) (uuid.UUID, error) {
	userIDStr, ok := r.Context().Value("user_id").(string)
	if !ok {
		return uuid.Nil, ErrUnauthorized
	}
	return parseUUID(userIDStr)
}

func getUsernameFromContext(r *http.Request) (string, error) {
	username, ok := r.Context().Value("username").(string)
	if !ok {
		return "", ErrUnauthorized
	}
	return username, nil
}
