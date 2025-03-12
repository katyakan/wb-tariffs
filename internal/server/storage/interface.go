package storage

import (
	"gophkeeper/internal/shared/types"

	"github.com/google/uuid"
)


type Storage interface {

	CreateUser(username string, passwordHash, salt []byte) (*types.User, error)
	GetUserByUsername(username string) (*types.User, []byte, error)
	GetUserByID(userID uuid.UUID) (*types.User, error)


	CreateDataEntry(entry *types.DataEntry) error
	GetDataEntry(entryID, userID uuid.UUID) (*types.DataEntry, error)
	UpdateDataEntry(entry *types.DataEntry) error
	DeleteDataEntry(entryID, userID uuid.UUID) error
	ListDataEntries(userID uuid.UUID) ([]types.DataEntry, error)

	
	GetDataEntriesForSync(userID uuid.UUID, lastSyncVersion int64) ([]types.DataEntry, error)
	GetCurrentSyncVersion() (int64, error)

	
	Close() error
}
