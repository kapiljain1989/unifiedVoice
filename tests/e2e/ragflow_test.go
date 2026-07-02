package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
	"time"
)

func createRAGFlowCredential(t *testing.T, token string) string {
	t.Helper()
	apiKey := envOr("RAGFLOW_API_KEY", "ragflow-e2e-test-api-key-001")
	ragflowInternalURL := envOr("RAGFLOW_INTERNAL_URL", ragflowURL)
	resp := doJSON(t, "POST", agentEngineURL+"/v1/credentials", map[string]interface{}{
		"name":            "E2E RAGFlow Cred",
		"credential_type": "ragflow",
		"provider":        "ragflow",
		"secret_data": map[string]string{
			"api_key":  apiKey,
			"base_url": ragflowInternalURL,
		},
	}, token)
	if resp.Error != nil {
		t.Fatalf("create ragflow credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var cred struct {
		CredentialID string `json:"credential_id"`
	}
	json.Unmarshal(resp.Data, &cred)
	if cred.CredentialID == "" {
		t.Fatal("expected non-empty credential_id for ragflow credential")
	}
	return cred.CredentialID
}

func doMultipartUpload(t *testing.T, url string, fileName string, content []byte, token string) apiResponse {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(content)); err != nil {
		t.Fatalf("copy content: %v", err)
	}
	writer.Close()

	req, err := http.NewRequest(http.MethodPost, url, &body)
	if err != nil {
		t.Fatalf("create upload request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("upload request: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read upload response: %v", err)
	}

	var result apiResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		t.Fatalf("unmarshal upload response: %v\nbody: %s", err, string(respBody))
	}
	return result
}

func TestRAGFlow_HealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", ragflowURL+"/api/v1/system/version", "")
	if code != 200 {
		t.Fatalf("ragflow health check: expected 200, got %d", code)
	}
}

func TestRAGFlow_NoCredential(t *testing.T) {
	token := register(t, fmt.Sprintf("ragflow-nocred-%d@test.com", time.Now().UnixNano()), "Password123!", "RAGFlow Tester", "RAGFlow Org")

	resp := doJSON(t, "GET", agentEngineURL+"/v1/ragflow/datasets", nil, token)
	if resp.Error == nil {
		t.Fatal("expected error when credential_id is missing")
	}
	if resp.Error.Code != "INVALID_INPUT" {
		t.Fatalf("expected INVALID_INPUT, got %s", resp.Error.Code)
	}
}

func TestRAGFlow_Datasets(t *testing.T) {
	token := register(t, fmt.Sprintf("ragflow-ds-%d@test.com", time.Now().UnixNano()), "Password123!", "RAGFlow Tester", "RAGFlow Org")
	credID := createRAGFlowCredential(t, token)
	defer doJSON(t, "DELETE", agentEngineURL+"/v1/credentials/"+credID, nil, token)

	base := agentEngineURL + "/v1/ragflow"

	// Create dataset
	resp := doJSON(t, "POST", base+"/datasets?credential_id="+credID, map[string]interface{}{
		"name":        "E2E Test KB",
		"description": "Knowledge base for E2E testing",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create dataset failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var dataset struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	json.Unmarshal(resp.Data, &dataset)
	if dataset.ID == "" {
		t.Fatal("expected non-empty dataset id")
	}
	if dataset.Name != "E2E Test KB" {
		t.Fatalf("expected name 'E2E Test KB', got '%s'", dataset.Name)
	}
	dsID := dataset.ID

	// List datasets
	resp = doJSON(t, "GET", base+"/datasets?credential_id="+credID, nil, token)
	if resp.Error != nil {
		t.Fatalf("list datasets failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var datasets []json.RawMessage
	json.Unmarshal(resp.Data, &datasets)
	if len(datasets) == 0 {
		t.Fatal("expected at least one dataset in list")
	}

	// Update dataset
	resp = doJSON(t, "PUT", base+"/datasets/"+dsID+"?credential_id="+credID, map[string]interface{}{
		"name": "Updated KB",
	}, token)
	if resp.Error != nil {
		t.Fatalf("update dataset failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var updated struct {
		Name string `json:"name"`
	}
	json.Unmarshal(resp.Data, &updated)
	if updated.Name != "Updated KB" {
		t.Fatalf("expected updated name 'Updated KB', got '%s'", updated.Name)
	}

	// Delete dataset
	resp = doJSON(t, "DELETE", base+"/datasets?credential_id="+credID, map[string]interface{}{
		"ids": []string{dsID},
	}, token)
	if resp.Error != nil {
		t.Fatalf("delete dataset failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
}

func TestRAGFlow_Documents(t *testing.T) {
	token := register(t, fmt.Sprintf("ragflow-doc-%d@test.com", time.Now().UnixNano()), "Password123!", "RAGFlow Tester", "RAGFlow Org")
	credID := createRAGFlowCredential(t, token)
	defer doJSON(t, "DELETE", agentEngineURL+"/v1/credentials/"+credID, nil, token)

	base := agentEngineURL + "/v1/ragflow"

	// Create dataset first
	resp := doJSON(t, "POST", base+"/datasets?credential_id="+credID, map[string]interface{}{
		"name": "Doc Test KB",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create dataset failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var ds struct {
		ID string `json:"id"`
	}
	json.Unmarshal(resp.Data, &ds)
	dsID := ds.ID
	defer doJSON(t, "DELETE", base+"/datasets?credential_id="+credID, map[string]interface{}{"ids": []string{dsID}}, token)

	// Upload document
	testContent := []byte("This is a test document for E2E testing of the RAGFlow integration. It contains sample text for parsing.")
	uploadURL := base + "/datasets/" + dsID + "/documents?credential_id=" + credID
	resp = doMultipartUpload(t, uploadURL, "test-doc.txt", testContent, token)
	if resp.Error != nil {
		t.Fatalf("upload document failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var docs []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	json.Unmarshal(resp.Data, &docs)
	if len(docs) == 0 {
		t.Fatal("expected at least one document after upload")
	}
	docID := docs[0].ID
	if docID == "" {
		t.Fatal("expected non-empty document id")
	}

	// List documents
	resp = doJSON(t, "GET", base+"/datasets/"+dsID+"/documents?credential_id="+credID, nil, token)
	if resp.Error != nil {
		t.Fatalf("list documents failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var docList []json.RawMessage
	json.Unmarshal(resp.Data, &docList)
	if len(docList) == 0 {
		t.Fatal("expected at least one document in list")
	}

	// Start parsing (may fail if no embedding model configured — non-fatal)
	resp = doJSON(t, "POST", base+"/datasets/"+dsID+"/documents/parse?credential_id="+credID, map[string]interface{}{
		"document_ids": []string{docID},
	}, token)
	if resp.Error != nil {
		t.Logf("start parsing skipped (no embedding model): %s: %s", resp.Error.Code, resp.Error.Message)
	} else {
		// Stop parsing (may be a no-op if already finished)
		resp = doJSON(t, "DELETE", base+"/datasets/"+dsID+"/documents/parse?credential_id="+credID, map[string]interface{}{
			"document_ids": []string{docID},
		}, token)
		if resp.Error != nil {
			t.Logf("stop parsing skipped: %s: %s", resp.Error.Code, resp.Error.Message)
		}
	}

	// Delete document
	resp = doJSON(t, "DELETE", base+"/datasets/"+dsID+"/documents?credential_id="+credID, map[string]interface{}{
		"ids": []string{docID},
	}, token)
	if resp.Error != nil {
		t.Fatalf("delete document failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
}

func TestRAGFlow_AutoProvisioning(t *testing.T) {
	token := register(t, fmt.Sprintf("ragflow-autoprov-%d@test.com", time.Now().UnixNano()), "Password123!", "AutoProv Tester", "AutoProv Org")

	// Provisioning is fire-and-forget; wait for it to complete
	time.Sleep(5 * time.Second)

	resp := doJSON(t, "GET", agentEngineURL+"/v1/credentials", nil, token)
	if resp.Error != nil {
		t.Fatalf("list credentials failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var creds []struct {
		CredentialID   string `json:"credential_id"`
		CredentialType string `json:"credential_type"`
		Name           string `json:"name"`
	}
	json.Unmarshal(resp.Data, &creds)

	var ragflowCredID string
	for _, c := range creds {
		if c.CredentialType == "ragflow" {
			ragflowCredID = c.CredentialID
			break
		}
	}
	if ragflowCredID == "" {
		t.Fatal("expected auto-provisioned ragflow credential, found none")
	}

	// Verify the credential works by listing datasets
	resp = doJSON(t, "GET", agentEngineURL+"/v1/ragflow/datasets?credential_id="+ragflowCredID, nil, token)
	if resp.Error != nil {
		t.Fatalf("list datasets with auto-provisioned credential failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
}

func TestRAGFlow_Chats(t *testing.T) {
	token := register(t, fmt.Sprintf("ragflow-chat-%d@test.com", time.Now().UnixNano()), "Password123!", "RAGFlow Tester", "RAGFlow Org")
	credID := createRAGFlowCredential(t, token)
	defer doJSON(t, "DELETE", agentEngineURL+"/v1/credentials/"+credID, nil, token)

	base := agentEngineURL + "/v1/ragflow"

	// Create chat (without dataset_ids — RAGFlow requires parsed docs in datasets)
	resp := doJSON(t, "POST", base+"/chats?credential_id="+credID, map[string]interface{}{
		"name": "E2E Chat Assistant",
	}, token)
	if resp.Error != nil {
		t.Fatalf("create chat failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var chat struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	json.Unmarshal(resp.Data, &chat)
	if chat.ID == "" {
		t.Fatal("expected non-empty chat id")
	}
	if chat.Name != "E2E Chat Assistant" {
		t.Fatalf("expected chat name 'E2E Chat Assistant', got '%s'", chat.Name)
	}
	chatID := chat.ID

	// List chats
	resp = doJSON(t, "GET", base+"/chats?credential_id="+credID, nil, token)
	if resp.Error != nil {
		t.Fatalf("list chats failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var chats []json.RawMessage
	json.Unmarshal(resp.Data, &chats)
	if len(chats) == 0 {
		t.Fatal("expected at least one chat in list")
	}

	// Update chat
	resp = doJSON(t, "PUT", base+"/chats/"+chatID+"?credential_id="+credID, map[string]interface{}{
		"name": "Updated Chat",
	}, token)
	if resp.Error != nil {
		t.Fatalf("update chat failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
	var updatedChat struct {
		Name string `json:"name"`
	}
	json.Unmarshal(resp.Data, &updatedChat)
	if updatedChat.Name != "Updated Chat" {
		t.Fatalf("expected updated chat name, got '%s'", updatedChat.Name)
	}

	// Delete chat
	resp = doJSON(t, "DELETE", base+"/chats?credential_id="+credID, map[string]interface{}{
		"ids": []string{chatID},
	}, token)
	if resp.Error != nil {
		t.Fatalf("delete chat failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}
}
