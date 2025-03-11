package storage

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gophkeeper/internal/shared/types"
)

// Note: These tests require a running PostgreSQL database
// In a real project, you would use a test database or mocking

func TestPostgresStorage_CreateUser(t *testing.T) {
	// Skip if no test database available
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	username := "testuser"
	password := "testpassword"
	salt := []byte("testsalt12345678901234567890123")
	passwordHash := []byte("hashedpassword")

	user, err := storage.CreateUser(username, passwordHash, salt)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if user.Username != username {
		t.Errorf("Expected username %s, got %s", username, user.Username)
	}

	if user.ID == uuid.Nil {
		t.Error("User ID should not be nil")
	}

	if user.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}

	if user.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}
}

func TestPostgresStorage_GetUserByUsername(t *testing.T) {
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	// First create a user
	username := "testuser"
	salt := []byte("testsalt12345678901234567890123")
	passwordHash := []byte("hashedpassword")

	createdUser, err := storage.CreateUser(username, passwordHash, salt)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// Then retrieve it
	retrievedUser, retrievedSalt, err := storage.GetUserByUsername(username)
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}

	if retrievedUser.ID != createdUser.ID {
		t.Errorf("Expected user ID %s, got %s", createdUser.ID, retrievedUser.ID)
	}

	if retrievedUser.Username != username {
		t.Errorf("Expected username %s, got %s", username, retrievedUser.Username)
	}

	if string(retrievedSalt) != string(salt) {
		t.Error("Retrieved salt doesn't match original")
	}
}

func TestPostgresStorage_GetUserByUsernameNotFound(t *testing.T) {
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	_, _, err = storage.GetUserByUsername("nonexistentuser")
	if err != ErrUserNotFound {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestPostgresStorage_CreateDataEntry(t *testing.T) {
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	// Create a user first
	user, err := storage.CreateUser("testuser", []byte("hash"), []byte("salt12345678901234567890123"))
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// Create data entry
	entry := &types.DataEntry{
		UserID:   user.ID,
		Name:     "Test Entry",
		Type:     types.DataTypeText,
		Data:     []byte("encrypted data"),
		Metadata: "encrypted metadata",
	}

	err = storage.CreateDataEntry(entry)
	if err != nil {
		t.Fatalf("CreateDataEntry failed: %v", err)
	}

	if entry.ID == uuid.Nil {
		t.Error("Entry ID should not be nil")
	}

	if entry.Version != 1 {
		t.Errorf("Expected version 1, got %d", entry.Version)
	}

	if entry.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}

	if entry.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}
}

func TestPostgresStorage_GetDataEntry(t *testing.T) {
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	// Create user and data entry
	user, err := storage.CreateUser("testuser", []byte("hash"), []byte("salt12345678901234567890123"))
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	originalEntry := &types.DataEntry{
		UserID:   user.ID,
		Name:     "Test Entry",
		Type:     types.DataTypeText,
		Data:     []byte("encrypted data"),
		Metadata: "encrypted metadata",
	}

	err = storage.CreateDataEntry(originalEntry)
	if err != nil {
		t.Fatalf("CreateDataEntry failed: %v", err)
	}

	// Retrieve the entry
	retrievedEntry, err := storage.GetDataEntry(originalEntry.ID, user.ID)
	if err != nil {
		t.Fatalf("GetDataEntry failed: %v", err)
	}

	if retrievedEntry.ID != originalEntry.ID {
		t.Error("Entry IDs don't match")
	}

	if retrievedEntry.Name != originalEntry.Name {
		t.Error("Entry names don't match")
	}

	if retrievedEntry.Type != originalEntry.Type {
		t.Error("Entry types don't match")
	}

	if string(retrievedEntry.Data) != string(originalEntry.Data) {
		t.Error("Entry data doesn't match")
	}
}

func TestPostgresStorage_UpdateDataEntry(t *testing.T) {
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	// Create user and data entry
	user, err := storage.CreateUser("testuser", []byte("hash"), []byte("salt12345678901234567890123"))
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	entry := &types.DataEntry{
		UserID:   user.ID,
		Name:     "Test Entry",
		Type:     types.DataTypeText,
		Data:     []byte("encrypted data"),
		Metadata: "encrypted metadata",
	}

	err = storage.CreateDataEntry(entry)
	if err != nil {
		t.Fatalf("CreateDataEntry failed: %v", err)
	}

	originalVersion := entry.Version
	originalUpdatedAt := entry.UpdatedAt

	// Update the entry
	entry.Name = "Updated Entry"
	entry.Data = []byte("updated encrypted data")

	// Wait a bit to ensure UpdatedAt changes
	time.Sleep(time.Millisecond * 10)

	err = storage.UpdateDataEntry(entry)
	if err != nil {
		t.Fatalf("UpdateDataEntry failed: %v", err)
	}

	if entry.Version != originalVersion+1 {
		t.Errorf("Expected version %d, got %d", originalVersion+1, entry.Version)
	}

	if !entry.UpdatedAt.After(originalUpdatedAt) {
		t.Error("UpdatedAt should be updated")
	}
}

func TestPostgresStorage_DeleteDataEntry(t *testing.T) {
	t.Skip("Requires test database setup")

	storage, err := NewPostgresStorage("postgres://test:test@localhost/gophkeeper_test?sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer storage.Close()

	// Create user and data entry
	user, err := storage.CreateUser("testuser", []byte("hash"), []byte("salt12345678901234567890123"))
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	entry := &types.DataEntry{
		UserID:   user.ID,
		Name:     "Test Entry",
		Type:     types.DataTypeText,
		Data:     []byte("encrypted data"),
		Metadata: "encrypted metadata",
	}

	err = storage.CreateDataEntry(entry)
	if err != nil {
		t.Fatalf("CreateDataEntry failed: %v", err)
	}

	// Delete the entry
	err = storage.DeleteDataEntry(entry.ID, user.ID)
	if err != nil {
		t.Fatalf("DeleteDataEntry failed: %v", err)
	}

	// Try to retrieve deleted entry
	_, err = storage.GetDataEntry(entry.ID, user.ID)
	if err != ErrDataEntryNotFound {
		t.Errorf("Expected ErrDataEntryNotFound, got %v", err)
	}
}
