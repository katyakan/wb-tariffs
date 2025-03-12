package sync

import (
	"fmt"
	"time"

	"gophkeeper/internal/client/api"
	"gophkeeper/internal/client/config"
	"gophkeeper/internal/shared/types"
)


type SyncManager struct {
	client *api.Client
	config *config.Config
}


func NewSyncManager(client *api.Client, config *config.Config) *SyncManager {
	return &SyncManager{
		client: client,
		config: config,
	}
}

// SyncResult represents the result of a synchronization operation
type SyncResult struct {
	EntriesReceived int
	EntriesSent     int
	Conflicts       []ConflictInfo
	LastSyncTime    int64
}

type ConflictInfo struct {
	EntryID      string
	EntryName    string
	LocalVersion int64
	ServerVersion int64
	Resolution   ConflictResolution
}


type ConflictResolution string

const (
	// ConflictResolvedServerWins indicates server version was kept
	ConflictResolvedServerWins ConflictResolution = "server_wins"
	// ConflictResolvedClientWins indicates client version was kept
	ConflictResolvedClientWins ConflictResolution = "client_wins"
	// ConflictResolvedManual indicates manual resolution is required
	ConflictResolvedManual ConflictResolution = "manual"
)


func (sm *SyncManager) Sync() (*SyncResult, error) {
	result := &SyncResult{
		Conflicts: make([]ConflictInfo, 0),
	}

	
	resp, err := sm.client.SyncData(sm.config.LastSyncTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get server changes: %w", err)
	}

	result.EntriesReceived = len(resp.Entries)
	result.LastSyncTime = resp.SyncVersion


	for _, entry := range resp.Entries {
		if err := sm.processServerEntry(entry, result); err != nil {
			return nil, fmt.Errorf("failed to process server entry %s: %w", entry.ID, err)
		}
	}


	sm.config.LastSyncTime = resp.SyncVersion
	if err := sm.config.SaveConfig(); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	return result, nil
}


func (sm *SyncManager) processServerEntry(entry types.DataEntry, result *SyncResult) error {
	


	fmt.Printf("Processing server entry: %s (version %d)\n", entry.Name, entry.Version)


	if entry.Version > 1 {
		conflict := ConflictInfo{
			EntryID:       entry.ID.String(),
			EntryName:     entry.Name,
			LocalVersion:  entry.Version - 1, // Simulated local version
			ServerVersion: entry.Version,
			Resolution:    ConflictResolvedServerWins, // Default resolution
		}
		result.Conflicts = append(result.Conflicts, conflict)
	}

	return nil
}


func (sm *SyncManager) AutoSync(interval time.Duration, stopCh <-chan struct{}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if _, err := sm.Sync(); err != nil {
				fmt.Printf("Auto-sync failed: %v\n", err)
			}
		case <-stopCh:
			return
		}
	}
}


func (sm *SyncManager) ResolveConflict(entryID string, resolution ConflictResolution) error {
	switch resolution {
	case ConflictResolvedServerWins:
	
		return sm.acceptServerVersion(entryID)
	case ConflictResolvedClientWins:
		
		return sm.pushClientVersion(entryID)
	case ConflictResolvedManual:
	
		return fmt.Errorf("manual conflict resolution not implemented")
	default:
		return fmt.Errorf("unknown conflict resolution: %s", resolution)
	}
}


func (sm *SyncManager) acceptServerVersion(entryID string) error {

	fmt.Printf("Accepting server version for entry %s\n", entryID)
	return nil
}


func (sm *SyncManager) pushClientVersion(entryID string) error {


	fmt.Printf("Pushing client version for entry %s\n", entryID)
	return nil
}


func (sm *SyncManager) GetConflicts() ([]ConflictInfo, error) {
	
	return []ConflictInfo{}, nil
}


func (sm *SyncManager) HasPendingChanges() (bool, error) {
	
	return false, nil
}
