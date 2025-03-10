package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gophkeeper/internal/shared/types"
)


type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
}


func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}


func (c *Client) SetToken(token string) {
	c.token = token
}


func (c *Client) Register(username, password string) (*types.AuthResponse, error) {
	req := types.AuthRequest{
		Username: username,
		Password: password,
	}

	var resp types.AuthResponse
	if err := c.makeRequest("POST", "/api/v1/register", req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}


func (c *Client) Login(username, password string) (*types.AuthResponse, error) {
	req := types.AuthRequest{
		Username: username,
		Password: password,
	}

	var resp types.AuthResponse
	if err := c.makeRequest("POST", "/api/v1/login", req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}


func (c *Client) CreateData(req types.CreateDataRequest) (*types.DataEntry, error) {
	var resp types.DataEntry
	if err := c.makeAuthenticatedRequest("POST", "/api/v1/data", req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}


func (c *Client) GetData(entryID string) (*types.DataEntry, error) {
	var resp types.DataEntry
	if err := c.makeAuthenticatedRequest("GET", fmt.Sprintf("/api/v1/data/%s", entryID), nil, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}


func (c *Client) UpdateData(entryID string, req types.UpdateDataRequest) (*types.DataEntry, error) {
	var resp types.DataEntry
	if err := c.makeAuthenticatedRequest("PUT", fmt.Sprintf("/api/v1/data/%s", entryID), req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}


func (c *Client) DeleteData(entryID string) error {
	return c.makeAuthenticatedRequest("DELETE", fmt.Sprintf("/api/v1/data/%s", entryID), nil, nil)
}


func (c *Client) ListData() ([]types.DataEntry, error) {
	var resp []types.DataEntry
	if err := c.makeAuthenticatedRequest("GET", "/api/v1/data", nil, &resp); err != nil {
		return nil, err
	}

	return resp, nil
}


func (c *Client) SyncData(lastSyncVersion int64) (*types.SyncResponse, error) {
	req := types.SyncRequest{
		LastSyncVersion: lastSyncVersion,
	}

	var resp types.SyncResponse
	if err := c.makeAuthenticatedRequest("POST", "/api/v1/sync", req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}


func (c *Client) makeRequest(method, path string, body interface{}, result interface{}) error {
	return c.doRequest(method, path, body, result, false)
}


func (c *Client) makeAuthenticatedRequest(method, path string, body interface{}, result interface{}) error {
	return c.doRequest(method, path, body, result, true)
}


func (c *Client) doRequest(method, path string, body interface{}, result interface{}, authenticated bool) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	if authenticated && c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errorResp types.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, errorResp.Message)
	}

	if result != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}
