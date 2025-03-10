// Package types defines common data types used across the GophKeeper system.
package types

import (
	"time"

	"github.com/google/uuid"
)

// DataType represents the type of stored data
type DataType string

const (
	// DataTypeLoginPassword represents login/password pairs
	DataTypeLoginPassword DataType = "login_password"
	// DataTypeText represents arbitrary text data
	DataTypeText DataType = "text"
	// DataTypeBinary represents binary data/files
	DataTypeBinary DataType = "binary"
	// DataTypeBankCard represents bank card information
	DataTypeBankCard DataType = "bank_card"
)

// User represents a system user
type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// DataEntry represents a stored data entry
type DataEntry struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Name        string    `json:"name" db:"name"`
	Type        DataType  `json:"type" db:"type"`
	Data        []byte    `json:"data" db:"data"`                   // Encrypted data
	Metadata    string    `json:"metadata" db:"metadata"`           // Encrypted metadata
	Version     int64     `json:"version" db:"version"`             // For conflict resolution
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"` // Soft delete
}

// LoginPasswordData represents login/password data structure
type LoginPasswordData struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	URL      string `json:"url,omitempty"`
}

// TextData represents arbitrary text data
type TextData struct {
	Content string `json:"content"`
}

// BinaryData represents binary data with filename
type BinaryData struct {
	Filename string `json:"filename"`
	Content  []byte `json:"content"`
	MimeType string `json:"mime_type,omitempty"`
}

// BankCardData represents bank card information
type BankCardData struct {
	Number     string `json:"number"`
	ExpiryDate string `json:"expiry_date"`
	CVV        string `json:"cvv"`
	CardHolder string `json:"card_holder"`
	BankName   string `json:"bank_name,omitempty"`
}

// AuthRequest represents authentication request
type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}

// SyncRequest represents synchronization request
type SyncRequest struct {
	LastSyncVersion int64 `json:"last_sync_version"`
}

// SyncResponse represents synchronization response
type SyncResponse struct {
	Entries     []DataEntry `json:"entries"`
	SyncVersion int64       `json:"sync_version"`
}

// CreateDataRequest represents request to create new data entry
type CreateDataRequest struct {
	Name     string   `json:"name"`
	Type     DataType `json:"type"`
	Data     []byte   `json:"data"`
	Metadata string   `json:"metadata,omitempty"`
}

// UpdateDataRequest represents request to update data entry
type UpdateDataRequest struct {
	Name     string `json:"name,omitempty"`
	Data     []byte `json:"data,omitempty"`
	Metadata string `json:"metadata,omitempty"`
	Version  int64  `json:"version"`
}

// ErrorResponse represents API error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}
