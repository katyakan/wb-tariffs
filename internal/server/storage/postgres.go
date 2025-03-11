// Package storage provides database storage implementations for the GophKeeper server.
package storage

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"gophkeeper/internal/shared/types"
)

// PostgresStorage implements storage interface using PostgreSQL
type PostgresStorage struct {
	db *sql.DB
}

// NewPostgresStorage creates a new PostgreSQL storage instance
func NewPostgresStorage(connectionString string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &PostgresStorage{db: db}, nil
}

// Close closes the database connection
func (s *PostgresStorage) Close() error {
	return s.db.Close()
}

// CreateUser creates a new user in the database
func (s *PostgresStorage) CreateUser(username string, passwordHash, salt []byte) (*types.User, error) {
	user := &types.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	query := `
		INSERT INTO users (id, username, password_hash, salt, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.Exec(query, user.ID, user.Username, passwordHash, salt, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *PostgresStorage) GetUserByUsername(username string) (*types.User, []byte, error) {
	user := &types.User{}
	var passwordHash, salt []byte

	query := `
		SELECT id, username, password_hash, salt, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	err := s.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &passwordHash, &salt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, ErrUserNotFound
		}
		return nil, nil, fmt.Errorf("failed to get user: %w", err)
	}

	user.PasswordHash = string(passwordHash)
	return user, salt, nil
}

// GetUserByID retrieves a user by ID
func (s *PostgresStorage) GetUserByID(userID uuid.UUID) (*types.User, error) {
	user := &types.User{}
	var passwordHash []byte

	query := `
		SELECT id, username, password_hash, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	err := s.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &passwordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	user.PasswordHash = string(passwordHash)
	return user, nil
}

// CreateDataEntry creates a new data entry
func (s *PostgresStorage) CreateDataEntry(entry *types.DataEntry) error {
	entry.ID = uuid.New()
	entry.CreatedAt = time.Now()
	entry.UpdatedAt = time.Now()
	entry.Version = 1

	query := `
		INSERT INTO data_entries (id, user_id, name, type, data, metadata, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := s.db.Exec(query,
		entry.ID, entry.UserID, entry.Name, entry.Type, entry.Data,
		entry.Metadata, entry.Version, entry.CreatedAt, entry.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create data entry: %w", err)
	}

	return nil
}

// GetDataEntry retrieves a data entry by ID and user ID
func (s *PostgresStorage) GetDataEntry(entryID, userID uuid.UUID) (*types.DataEntry, error) {
	entry := &types.DataEntry{}

	query := `
		SELECT id, user_id, name, type, data, metadata, version, created_at, updated_at, deleted_at
		FROM data_entries
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`

	err := s.db.QueryRow(query, entryID, userID).Scan(
		&entry.ID, &entry.UserID, &entry.Name, &entry.Type, &entry.Data,
		&entry.Metadata, &entry.Version, &entry.CreatedAt, &entry.UpdatedAt, &entry.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrDataEntryNotFound
		}
		return nil, fmt.Errorf("failed to get data entry: %w", err)
	}

	return entry, nil
}

// UpdateDataEntry updates an existing data entry
func (s *PostgresStorage) UpdateDataEntry(entry *types.DataEntry) error {
	entry.UpdatedAt = time.Now()
	entry.Version++

	query := `
		UPDATE data_entries
		SET name = $1, data = $2, metadata = $3, version = $4, updated_at = $5
		WHERE id = $6 AND user_id = $7 AND deleted_at IS NULL
	`

	result, err := s.db.Exec(query,
		entry.Name, entry.Data, entry.Metadata, entry.Version, entry.UpdatedAt,
		entry.ID, entry.UserID,
	)
	if err != nil {
		return fmt.Errorf("failed to update data entry: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrDataEntryNotFound
	}

	return nil
}

// DeleteDataEntry soft deletes a data entry
func (s *PostgresStorage) DeleteDataEntry(entryID, userID uuid.UUID) error {
	query := `
		UPDATE data_entries
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
	`

	result, err := s.db.Exec(query, entryID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete data entry: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrDataEntryNotFound
	}

	return nil
}

// ListDataEntries retrieves all data entries for a user
func (s *PostgresStorage) ListDataEntries(userID uuid.UUID) ([]types.DataEntry, error) {
	query := `
		SELECT id, user_id, name, type, data, metadata, version, created_at, updated_at, deleted_at
		FROM data_entries
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list data entries: %w", err)
	}
	defer rows.Close()

	var entries []types.DataEntry
	for rows.Next() {
		var entry types.DataEntry
		err := rows.Scan(
			&entry.ID, &entry.UserID, &entry.Name, &entry.Type, &entry.Data,
			&entry.Metadata, &entry.Version, &entry.CreatedAt, &entry.UpdatedAt, &entry.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan data entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate rows: %w", err)
	}

	return entries, nil
}

// GetDataEntriesForSync retrieves data entries modified after a specific version
func (s *PostgresStorage) GetDataEntriesForSync(userID uuid.UUID, lastSyncVersion int64) ([]types.DataEntry, error) {
	query := `
		SELECT id, user_id, name, type, data, metadata, version, created_at, updated_at, deleted_at
		FROM data_entries
		WHERE user_id = $1 AND version > $2
		ORDER BY version ASC
	`

	rows, err := s.db.Query(query, userID, lastSyncVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get data entries for sync: %w", err)
	}
	defer rows.Close()

	var entries []types.DataEntry
	for rows.Next() {
		var entry types.DataEntry
		err := rows.Scan(
			&entry.ID, &entry.UserID, &entry.Name, &entry.Type, &entry.Data,
			&entry.Metadata, &entry.Version, &entry.CreatedAt, &entry.UpdatedAt, &entry.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan data entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate rows: %w", err)
	}

	return entries, nil
}

// GetCurrentSyncVersion retrieves the current sync version
func (s *PostgresStorage) GetCurrentSyncVersion() (int64, error) {
	var version int64
	query := `SELECT version FROM sync_versions ORDER BY id DESC LIMIT 1`

	err := s.db.QueryRow(query).Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get sync version: %w", err)
	}

	return version, nil
}
