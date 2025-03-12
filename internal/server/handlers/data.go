package handlers

import (
	"encoding/json"
	"net/http"

	"gophkeeper/internal/server/storage"
	"gophkeeper/internal/shared/types"

	"github.com/gorilla/mux"
)


type DataHandler struct {
	storage storage.Storage
}


func NewDataHandler(storage storage.Storage) *DataHandler {
	return &DataHandler{
		storage: storage,
	}
}


func (h *DataHandler) CreateData(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r)
	if err != nil {
		writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req types.CreateDataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Name is required")
		return
	}

	if req.Type == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Type is required")
		return
	}

	if len(req.Data) == 0 {
		writeErrorResponse(w, http.StatusBadRequest, "Data is required")
		return
	}


	entry := &types.DataEntry{
		UserID:   userID,
		Name:     req.Name,
		Type:     req.Type,
		Data:     req.Data,
		Metadata: req.Metadata,
	}

	if err := h.storage.CreateDataEntry(entry); err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create data entry")
		return
	}

	writeJSONResponse(w, http.StatusCreated, entry)
}


func (h *DataHandler) GetData(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r)
	if err != nil {
		writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	entryID, err := parseUUID(vars["id"])
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid entry ID")
		return
	}

	entry, err := h.storage.GetDataEntry(entryID, userID)
	if err != nil {
		if err == storage.ErrDataEntryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Data entry not found")
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get data entry")
		return
	}

	writeJSONResponse(w, http.StatusOK, entry)
}


func (h *DataHandler) UpdateData(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r)
	if err != nil {
		writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	entryID, err := parseUUID(vars["id"])
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid entry ID")
		return
	}

	var req types.UpdateDataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}


	entry, err := h.storage.GetDataEntry(entryID, userID)
	if err != nil {
		if err == storage.ErrDataEntryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Data entry not found")
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get data entry")
		return
	}


	if req.Version != entry.Version {
		writeErrorResponse(w, http.StatusConflict, "Version conflict")
		return
	}

	if req.Name != "" {
		entry.Name = req.Name
	}
	if len(req.Data) > 0 {
		entry.Data = req.Data
	}
	if req.Metadata != "" {
		entry.Metadata = req.Metadata
	}

	if err := h.storage.UpdateDataEntry(entry); err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update data entry")
		return
	}

	writeJSONResponse(w, http.StatusOK, entry)
}


func (h *DataHandler) DeleteData(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r)
	if err != nil {
		writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	entryID, err := parseUUID(vars["id"])
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid entry ID")
		return
	}

	if err := h.storage.DeleteDataEntry(entryID, userID); err != nil {
		if err == storage.ErrDataEntryNotFound {
			writeErrorResponse(w, http.StatusNotFound, "Data entry not found")
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete data entry")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}


func (h *DataHandler) ListData(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r)
	if err != nil {
		writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	entries, err := h.storage.ListDataEntries(userID)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to list data entries")
		return
	}

	writeJSONResponse(w, http.StatusOK, entries)
}


func (h *DataHandler) SyncData(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r)
	if err != nil {
		writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req types.SyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	entries, err := h.storage.GetDataEntriesForSync(userID, req.LastSyncVersion)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get sync data")
		return
	}


	currentVersion, err := h.storage.GetCurrentSyncVersion()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get sync version")
		return
	}

	response := types.SyncResponse{
		Entries:     entries,
		SyncVersion: currentVersion,
	}

	writeJSONResponse(w, http.StatusOK, response)
}
