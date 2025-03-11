// Package handlers provides HTTP handlers for the GophKeeper server.
package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"gophkeeper/internal/server/storage"
	"gophkeeper/internal/shared/auth"
	"gophkeeper/internal/shared/crypto"
	"gophkeeper/internal/shared/types"
)

// AuthHandler handles authentication-related requests
type AuthHandler struct {
	storage    storage.Storage
	jwtManager *auth.JWTManager
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(storage storage.Storage, jwtManager *auth.JWTManager) *AuthHandler {
	return &AuthHandler{
		storage:    storage,
		jwtManager: jwtManager,
	}
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req types.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if strings.TrimSpace(req.Username) == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		http.Error(w, "Password must be at least 8 characters long", http.StatusBadRequest)
		return
	}

	// Check if user already exists
	_, _, err := h.storage.GetUserByUsername(req.Username)
	if err == nil {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}
	if err != storage.ErrUserNotFound {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Generate salt and hash password
	salt, err := crypto.GenerateSalt()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	passwordHash := crypto.HashPassword(req.Password, salt)

	// Create user
	user, err := h.storage.CreateUser(req.Username, passwordHash, salt)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Generate JWT token
	token, expiresAt, err := h.jwtManager.Generate(user.ID, user.Username)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Return response
	response := types.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// Login handles user authentication
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req types.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate input
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		http.Error(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	// Get user from database
	user, salt, err := h.storage.GetUserByUsername(req.Username)
	if err != nil {
		if err == storage.ErrUserNotFound {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Verify password
	expectedHash := crypto.HashPassword(req.Password, salt)
	if string(expectedHash) != user.PasswordHash {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Generate JWT token
	token, expiresAt, err := h.jwtManager.Generate(user.ID, user.Username)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Return response
	response := types.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Refresh handles token refresh
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	userID, ok := r.Context().Value("user_id").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	username, ok := r.Context().Value("username").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse user ID
	uid, err := parseUUID(userID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Generate new token
	token, expiresAt, err := h.jwtManager.Generate(uid, username)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Get user details
	user, err := h.storage.GetUserByID(uid)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Return response
	response := types.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
