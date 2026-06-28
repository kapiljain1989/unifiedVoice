package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestAPIKeyCreate(t *testing.T) {
	email := fmt.Sprintf("apikey-create-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Key Tester", "KeyOrg")

	resp := doJSON(t, "POST", authURL+"/v1/api-keys", map[string]string{
		"name": "test-key-create",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create api key failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var created struct {
		KeyID     string `json:"key_id"`
		Name      string `json:"name"`
		KeyPrefix string `json:"key_prefix"`
		Key       string `json:"key"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(resp.Data, &created); err != nil {
		t.Fatalf("unmarshal created key: %v", err)
	}

	if created.KeyID == "" {
		t.Error("expected non-empty key_id")
	}
	if created.Name != "test-key-create" {
		t.Errorf("expected name=test-key-create, got %s", created.Name)
	}
	if created.Key == "" {
		t.Error("expected raw key in create response")
	}
	if len(created.Key) < 10 {
		t.Errorf("expected key length > 10, got %d", len(created.Key))
	}
	if created.KeyPrefix == "" {
		t.Error("expected non-empty key_prefix")
	}
}

func TestAPIKeyList(t *testing.T) {
	email := fmt.Sprintf("apikey-list-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Key Lister", "KeyListOrg")

	// Create two keys
	for _, name := range []string{"key-alpha", "key-beta"} {
		resp := doJSON(t, "POST", authURL+"/v1/api-keys", map[string]string{
			"name": name,
		}, token)
		if resp.Error != nil {
			t.Fatalf("create key %s failed: %s", name, resp.Error.Message)
		}
	}

	// List
	resp := doJSON(t, "GET", authURL+"/v1/api-keys", nil, token)
	if resp.Error != nil {
		t.Fatalf("list api keys failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		APIKeys []struct {
			KeyID     string  `json:"key_id"`
			Name      string  `json:"name"`
			KeyPrefix string  `json:"key_prefix"`
			Key       *string `json:"key"`
		} `json:"api_keys"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal key list: %v", err)
	}

	if len(data.APIKeys) < 2 {
		t.Fatalf("expected at least 2 keys, got %d", len(data.APIKeys))
	}

	// Raw key must NOT be returned in list
	for _, k := range data.APIKeys {
		if k.Key != nil {
			t.Errorf("key %s: raw key should not be in list response", k.KeyID)
		}
	}
}

func TestAPIKeyRevoke(t *testing.T) {
	email := fmt.Sprintf("apikey-revoke-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Key Revoker", "KeyRevokeOrg")

	// Create a key
	createResp := doJSON(t, "POST", authURL+"/v1/api-keys", map[string]string{
		"name": "revoke-me",
	}, token)
	if createResp.Error != nil {
		t.Fatalf("create key failed: %s", createResp.Error.Message)
	}

	var created struct {
		KeyID string `json:"key_id"`
	}
	json.Unmarshal(createResp.Data, &created)

	// Revoke
	revokeResp := doJSON(t, "DELETE", authURL+"/v1/api-keys/"+created.KeyID, nil, token)
	if revokeResp.Error != nil {
		t.Fatalf("revoke key failed: %s — %s", revokeResp.Error.Code, revokeResp.Error.Message)
	}

	// List and verify revoked
	listResp := doJSON(t, "GET", authURL+"/v1/api-keys", nil, token)
	if listResp.Error != nil {
		t.Fatalf("list keys failed: %s", listResp.Error.Message)
	}

	var data struct {
		APIKeys []struct {
			KeyID     string  `json:"key_id"`
			RevokedAt *string `json:"revoked_at"`
		} `json:"api_keys"`
	}
	json.Unmarshal(listResp.Data, &data)

	found := false
	for _, k := range data.APIKeys {
		if k.KeyID == created.KeyID {
			found = true
			if k.RevokedAt == nil {
				t.Error("expected revoked_at to be set after revoke")
			}
		}
	}
	if !found {
		t.Errorf("revoked key %s not found in list", created.KeyID)
	}
}

func TestAPIKeyAuth(t *testing.T) {
	email := fmt.Sprintf("apikey-auth-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Key Auth", "KeyAuthOrg")

	// Create a key
	createResp := doJSON(t, "POST", authURL+"/v1/api-keys", map[string]string{
		"name": "auth-test-key",
	}, token)
	if createResp.Error != nil {
		t.Fatalf("create key failed: %s", createResp.Error.Message)
	}

	var created struct {
		Key string `json:"key"`
	}
	json.Unmarshal(createResp.Data, &created)

	// Use X-API-Key header to call /v1/users/me
	req, err := http.NewRequest("GET", authURL+"/v1/users/me", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("X-API-Key", created.Key)

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("api key auth request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with API key auth, got %d: %s", resp.StatusCode, string(body))
	}

	var result apiResponse
	json.Unmarshal(body, &result)
	if result.Error != nil {
		t.Fatalf("api key auth returned error: %s", result.Error.Message)
	}

	var user struct {
		Email string `json:"email"`
	}
	json.Unmarshal(result.Data, &user)
	if user.Email != email {
		t.Errorf("expected email=%s, got %s", email, user.Email)
	}
}

func TestAPIKeyAuthRevoked(t *testing.T) {
	email := fmt.Sprintf("apikey-revoked-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Revoked Auth", "RevokedOrg")

	// Create and revoke a key
	createResp := doJSON(t, "POST", authURL+"/v1/api-keys", map[string]string{
		"name": "will-be-revoked",
	}, token)
	if createResp.Error != nil {
		t.Fatalf("create key failed: %s", createResp.Error.Message)
	}

	var created struct {
		KeyID string `json:"key_id"`
		Key   string `json:"key"`
	}
	json.Unmarshal(createResp.Data, &created)

	doJSON(t, "DELETE", authURL+"/v1/api-keys/"+created.KeyID, nil, token)

	// Try using the revoked key
	req, err := http.NewRequest("GET", authURL+"/v1/users/me", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("X-API-Key", created.Key)

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("revoked key request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 with revoked key, got %d", resp.StatusCode)
	}
}

func TestAPIKeyAuthApiKeyHeader(t *testing.T) {
	email := fmt.Sprintf("apikey-hdr-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Header Auth", "HeaderOrg")

	createResp := doJSON(t, "POST", authURL+"/v1/api-keys", map[string]string{
		"name": "header-format-key",
	}, token)
	if createResp.Error != nil {
		t.Fatalf("create key failed: %s", createResp.Error.Message)
	}

	var created struct {
		Key string `json:"key"`
	}
	json.Unmarshal(createResp.Data, &created)

	// Use Authorization: ApiKey <key> format
	req, err := http.NewRequest("GET", authURL+"/v1/users/me", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Authorization", "ApiKey "+created.Key)

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("api key auth request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with ApiKey auth header, got %d: %s", resp.StatusCode, string(body))
	}
}

func TestAPIKeyCreateNoAuth(t *testing.T) {
	// Creating a key without authentication should fail
	b, _ := json.Marshal(map[string]string{"name": "no-auth-key"})
	req, err := http.NewRequest("POST", authURL+"/v1/api-keys", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth, got %d", resp.StatusCode)
	}
}
