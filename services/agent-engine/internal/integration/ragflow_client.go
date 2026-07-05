package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

// RAGFlowClient is a client for the RAGFlow knowledge base API.
//
// It manages datasets (with documents and chunks), chat assistants, and document
// retrieval for RAG (Retrieval-Augmented Generation) workflows. The client uses
// bearer token authentication and includes a circuit breaker for fault tolerance.
//
// Example usage:
//
//	client := NewRAGFlowClient("https://ragflow.example.com", "your-api-key")
//	defer client.Close()
//
//	datasets, err := client.ListDatasetsDetailed(ctx)
//	if err != nil {
//		return err
//	}
//
//	req := RetrievalRequest{
//		DatasetID: datasets[0].ID,
//		Question: "What is the capital of France?",
//		TopK: 5,
//	}
//	result, err := client.Retrieve(ctx, req)
type RAGFlowClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	breaker    *CircuitBreaker
	logger     *zap.Logger
}

// NewRAGFlowClient creates a new RAGFlow API client.
//
// baseURL is the base URL of the RAGFlow server (e.g., "https://ragflow.example.com").
// apiKey is the bearer token for authentication.
//
// The client sets a 60-second timeout for HTTP requests and uses a circuit breaker
// with a threshold of 3 failures and 60-second reset duration.
func NewRAGFlowClient(baseURL, apiKey string) *RAGFlowClient {
	return &RAGFlowClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		breaker:    NewCircuitBreaker(3, 60*time.Second),
		logger:     observability.Logger().Named("ragflow-client"),
	}
}

// RetrievalRequest is a request to retrieve relevant chunks from a dataset.
//
// Example:
//
//	req := RetrievalRequest{
//		DatasetID: "dataset123",
//		Question: "What are the benefits of cloud computing?",
//		TopK: 5,
//		SimilarityThreshold: 0.5,
//		Reranking: true,
//	}
type RetrievalRequest struct {
	DatasetID           string  `json:"dataset_id"`
	Question            string  `json:"question"`
	TopK                int     `json:"top_k"`
	SimilarityThreshold float64 `json:"similarity_threshold"`
	Reranking           bool    `json:"reranking"`
}

// RetrievalResult is the result of a retrieval request.
// It contains matching chunks ranked by relevance.
type RetrievalResult struct {
	Chunks []RetrievedChunk `json:"chunks"`
}

// RetrievedChunk is a single chunk retrieved from a document.
type RetrievedChunk struct {
	Content string  `json:"content"`
	DocName string  `json:"doc_name"`
	Page    int     `json:"page"`
	Score   float64 `json:"score"`
}

// Dataset is a simple dataset representation (used by ListDatasets).
type Dataset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DocCount    int    `json:"doc_count"`
}

// Retrieve queries a dataset for chunks most relevant to a question.
//
// It uses semantic similarity and optional reranking to find the top-k most relevant chunks.
// The circuit breaker is checked before making the request.
//
// Example:
//
//	req := RetrievalRequest{
//		DatasetID: "dataset123",
//		Question: "What are the main features of our product?",
//		TopK: 10,
//	}
//	result, err := client.Retrieve(ctx, req)
//	if err != nil {
//		return err
//	}
//	for _, chunk := range result.Chunks {
//		fmt.Printf("From %s: %s\n", chunk.DocName, chunk.Content)
//	}
func (c *RAGFlowClient) Retrieve(ctx context.Context, req RetrievalRequest) (*RetrievalResult, error) {
	if !c.breaker.Allow() {
		return nil, fmt.Errorf("RAGFlow circuit breaker open")
	}

	bodyJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/retrieval", bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.breaker.RecordFailure()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("RAGFlow error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var result RetrievalResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	c.breaker.RecordSuccess()
	return &result, nil
}

// ListDatasets lists all datasets available in RAGFlow.
//
// This returns a simpler dataset list with basic info.
// Use ListDatasetsDetailed for more comprehensive information.
//
// Returns an error if the circuit breaker is open or the API request fails.
func (c *RAGFlowClient) ListDatasets(ctx context.Context) ([]Dataset, error) {
	if !c.breaker.Allow() {
		return nil, fmt.Errorf("RAGFlow circuit breaker open")
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/datasets", nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.breaker.RecordFailure()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("RAGFlow error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var datasets []Dataset
	if err := json.NewDecoder(resp.Body).Decode(&datasets); err != nil {
		return nil, fmt.Errorf("decoding datasets: %w", err)
	}

	c.breaker.RecordSuccess()
	return datasets, nil
}

// ConversationRequest is a request to chat with a RAGFlow assistant.
//
// ChatID identifies the assistant, SessionID is optional for continuing a conversation,
// and the Question is the user's input. Stream is set to false by the client.
type ConversationRequest struct {
	ChatID    string `json:"chat_id"`
	SessionID string `json:"session_id,omitempty"`
	Question  string `json:"question"`
	Stream    bool   `json:"stream"`
}

// ConversationResponse is the response from a chat/completion request.
//
// It includes the answer from the assistant and the session ID (which may be newly created).
type ConversationResponse struct {
	SessionID string `json:"session_id"`
	Answer    string `json:"answer"`
}

// ragflowAPIResponse wraps RAGFlow API responses with a code field.
type ragflowAPIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data"`
}

// CreateSession creates a new conversation session for a chat assistant.
//
// The session ID is used in subsequent Converse calls to maintain conversation context.
// Returns the session ID on success.
func (c *RAGFlowClient) CreateSession(ctx context.Context, chatID, name string) (string, error) {
	if !c.breaker.Allow() {
		return "", fmt.Errorf("RAGFlow circuit breaker open")
	}

	body := map[string]string{"name": name}
	bodyJSON, _ := json.Marshal(body)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/chats/%s/sessions", c.baseURL, chatID),
		bytes.NewReader(bodyJSON))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.breaker.RecordFailure()
		return "", fmt.Errorf("creating session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.breaker.RecordFailure()
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("RAGFlow session error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var apiResp ragflowAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		c.breaker.RecordFailure()
		return "", fmt.Errorf("decoding session response: %w", err)
	}

	var session struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(apiResp.Data, &session); err != nil {
		return "", fmt.Errorf("parsing session data: %w", err)
	}

	c.breaker.RecordSuccess()
	c.logger.Debug("created RAGFlow session", zap.String("chat_id", chatID), zap.String("session_id", session.ID))
	return session.ID, nil
}

// Converse sends a question to a chat assistant and receives a response.
//
// The response includes both the assistant's answer and the session ID.
// Use CreateSession to get a session ID, or provide an existing one to continue a conversation.
//
// Example:
//
//	sessionID, err := client.CreateSession(ctx, chatID, "my-session")
//	if err != nil {
//		return err
//	}
//	req := ConversationRequest{
//		ChatID: chatID,
//		SessionID: sessionID,
//		Question: "What are the main benefits?",
//	}
//	resp, err := client.Converse(ctx, req)
//	if err != nil {
//		return err
//	}
//	fmt.Println(resp.Answer)
func (c *RAGFlowClient) Converse(ctx context.Context, req ConversationRequest) (*ConversationResponse, error) {
	if !c.breaker.Allow() {
		return nil, fmt.Errorf("RAGFlow circuit breaker open")
	}

	req.Stream = false
	bodyJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/api/v1/chat/completions",
		bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("sending conversation request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.breaker.RecordFailure()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("RAGFlow conversation error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var apiResp ragflowAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("decoding conversation response: %w", err)
	}

	var convResp ConversationResponse
	if err := json.Unmarshal(apiResp.Data, &convResp); err != nil {
		return nil, fmt.Errorf("parsing conversation data: %w", err)
	}

	c.breaker.RecordSuccess()
	return &convResp, nil
}

// DeleteSession deletes a conversation session.
//
// The session is immediately cleared; it cannot be reused.
func (c *RAGFlowClient) DeleteSession(ctx context.Context, chatID, sessionID string) error {
	body := map[string][]string{"ids": {sessionID}}
	bodyJSON, _ := json.Marshal(body)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		fmt.Sprintf("%s/api/v1/chats/%s/sessions", c.baseURL, chatID),
		bytes.NewReader(bodyJSON))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	defer resp.Body.Close()

	return nil
}

// HealthCheck verifies that the RAGFlow server is healthy and accessible.
//
// Returns an error if the server is unreachable or returns an error status code.
func (c *RAGFlowClient) HealthCheck(ctx context.Context) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/health", nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("RAGFlow unhealthy: HTTP %d", resp.StatusCode)
	}

	return nil
}

// Close closes idle HTTP connections. The client should not be used after Close is called.
func (c *RAGFlowClient) Close() {
	c.httpClient.CloseIdleConnections()
}

// doRequest is a helper method that sends an HTTP request to the RAGFlow API.
//
// It handles authentication, marshaling/unmarshaling, circuit breaker management,
// and error handling. The circuit breaker is recorded as success/failure based on
// HTTP status and RAGFlow API response codes.
func (c *RAGFlowClient) doRequest(ctx context.Context, method, path string, body interface{}) (*ragflowAPIResponse, error) {
	if !c.breaker.Allow() {
		return nil, fmt.Errorf("RAGFlow circuit breaker open")
	}

	var reqBody io.Reader
	if body != nil {
		bodyJSON, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request: %w", err)
		}
		reqBody = bytes.NewReader(bodyJSON)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		c.breaker.RecordFailure()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("RAGFlow error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var apiResp ragflowAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if apiResp.Code != 0 {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("RAGFlow API error (code %d): %s", apiResp.Code, apiResp.Message)
	}

	c.breaker.RecordSuccess()
	return &apiResp, nil
}

// CreateDataset creates a new dataset for document storage and retrieval.
//
// Returns the created DatasetDetail with ID and other metadata.
//
// Example:
//
//	req := CreateDatasetRequest{
//		Name: "sales-documents",
//		Description: "Company sales and marketing materials",
//		EmbeddingModel: "BAAI/bge-base-en-v1.5",
//	}
//	dataset, err := client.CreateDataset(ctx, req)
func (c *RAGFlowClient) CreateDataset(ctx context.Context, req CreateDatasetRequest) (*DatasetDetail, error) {
	apiResp, err := c.doRequest(ctx, http.MethodPost, "/api/v1/datasets", req)
	if err != nil {
		return nil, err
	}
	var dataset DatasetDetail
	if err := json.Unmarshal(apiResp.Data, &dataset); err != nil {
		return nil, fmt.Errorf("parsing dataset: %w", err)
	}
	return &dataset, nil
}

// ListDatasetsDetailed lists all datasets with detailed information.
//
// Use this instead of ListDatasets for comprehensive metadata including
// embedding model, chunk count, and creation timestamps.
func (c *RAGFlowClient) ListDatasetsDetailed(ctx context.Context) ([]DatasetDetail, error) {
	apiResp, err := c.doRequest(ctx, http.MethodGet, "/api/v1/datasets", nil)
	if err != nil {
		return nil, err
	}
	var datasets []DatasetDetail
	if err := json.Unmarshal(apiResp.Data, &datasets); err != nil {
		return nil, fmt.Errorf("parsing datasets: %w", err)
	}
	if datasets == nil {
		datasets = []DatasetDetail{}
	}
	return datasets, nil
}

// UpdateDataset updates metadata and configuration for an existing dataset.
//
// Use pointer fields in UpdateDatasetRequest to only update desired fields.
func (c *RAGFlowClient) UpdateDataset(ctx context.Context, datasetID string, req UpdateDatasetRequest) (*DatasetDetail, error) {
	apiResp, err := c.doRequest(ctx, http.MethodPut, "/api/v1/datasets/"+datasetID, req)
	if err != nil {
		return nil, err
	}
	var dataset DatasetDetail
	if err := json.Unmarshal(apiResp.Data, &dataset); err != nil {
		return nil, fmt.Errorf("parsing dataset: %w", err)
	}
	return &dataset, nil
}

// DeleteDatasets deletes one or more datasets and all associated documents and chunks.
//
// This operation is permanent and cannot be undone.
func (c *RAGFlowClient) DeleteDatasets(ctx context.Context, ids []string) error {
	body := map[string][]string{"ids": ids}
	_, err := c.doRequest(ctx, http.MethodDelete, "/api/v1/datasets", body)
	return err
}

// UploadDocuments uploads one or more files to a dataset.
//
// Files are provided as UploadFile structs with Name and Reader fields.
// The upload uses multipart/form-data and has a 120-second timeout.
//
// Returns metadata for the uploaded documents. The documents will be in "parsing" state
// and will need to be parsed (see StartParsing) before chunks are available.
//
// Example:
//
//	files := []UploadFile{
//		{Name: "report.pdf", Reader: os.Open("report.pdf")},
//		{Name: "guide.txt", Reader: os.Open("guide.txt")},
//	}
//	docs, err := client.UploadDocuments(ctx, datasetID, files)
//	if err != nil {
//		return err
//	}
//	for _, doc := range docs {
//		fmt.Printf("Uploaded: %s (ID: %s)\n", doc.Name, doc.ID)
//	}
func (c *RAGFlowClient) UploadDocuments(ctx context.Context, datasetID string, files []UploadFile) ([]Document, error) {
	if !c.breaker.Allow() {
		return nil, fmt.Errorf("RAGFlow circuit breaker open")
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for _, f := range files {
		part, err := writer.CreateFormFile("file", f.Name)
		if err != nil {
			return nil, fmt.Errorf("creating form file: %w", err)
		}
		if _, err := io.Copy(part, f.Reader); err != nil {
			return nil, fmt.Errorf("copying file data: %w", err)
		}
	}
	writer.Close()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/datasets/%s/documents", c.baseURL, datasetID), body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	uploadClient := &http.Client{Timeout: 120 * time.Second}
	resp, err := uploadClient.Do(httpReq)
	if err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("uploading documents: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		c.breaker.RecordFailure()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("RAGFlow upload error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var apiResp ragflowAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("decoding upload response: %w", err)
	}

	if apiResp.Code != 0 {
		c.breaker.RecordFailure()
		return nil, fmt.Errorf("RAGFlow upload error (code %d): %s", apiResp.Code, apiResp.Message)
	}

	var docs []Document
	if err := json.Unmarshal(apiResp.Data, &docs); err != nil {
		return nil, fmt.Errorf("parsing documents: %w", err)
	}

	c.breaker.RecordSuccess()
	if docs == nil {
		docs = []Document{}
	}
	return docs, nil
}

// ListDocuments lists all documents in a dataset, with automatic pagination.
//
// It handles pagination internally, returning all documents in the dataset.
// Large datasets may take time to list completely.
func (c *RAGFlowClient) ListDocuments(ctx context.Context, datasetID string) ([]Document, error) {
	var allDocs []Document
	page := 1
	pageSize := 100
	for {
		path := fmt.Sprintf("/api/v1/datasets/%s/documents?page=%d&page_size=%d", datasetID, page, pageSize)
		apiResp, err := c.doRequest(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}
		var wrapper struct {
			Docs  []Document `json:"docs"`
			Total int        `json:"total"`
		}
		if err := json.Unmarshal(apiResp.Data, &wrapper); err != nil {
			return nil, fmt.Errorf("parsing documents: %w", err)
		}
		allDocs = append(allDocs, wrapper.Docs...)
		if len(allDocs) >= wrapper.Total || len(wrapper.Docs) == 0 {
			break
		}
		page++
	}
	if allDocs == nil {
		allDocs = []Document{}
	}
	return allDocs, nil
}

// DeleteDocuments deletes one or more documents from a dataset.
//
// Deleted documents cannot be recovered. Associated chunks are also deleted.
func (c *RAGFlowClient) DeleteDocuments(ctx context.Context, datasetID string, docIDs []string) error {
	body := map[string][]string{"ids": docIDs}
	_, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/datasets/%s/documents", datasetID), body)
	return err
}

// StartParsing begins document parsing (chunking and embedding) for one or more documents.
//
// After uploading documents, this must be called to extract chunks and create embeddings.
// This is an asynchronous operation; check document status to monitor progress.
//
// Example:
//
//	docs, err := client.UploadDocuments(ctx, datasetID, files)
//	if err != nil {
//		return err
//	}
//	docIDs := make([]string, len(docs))
//	for i, doc := range docs {
//		docIDs[i] = doc.ID
//	}
//	if err := client.StartParsing(ctx, datasetID, docIDs); err != nil {
//		return err
//	}
func (c *RAGFlowClient) StartParsing(ctx context.Context, datasetID string, docIDs []string) error {
	body := map[string][]string{"document_ids": docIDs}
	_, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/api/v1/datasets/%s/documents/parse", datasetID), body)
	return err
}

// StopParsing stops an ongoing parsing operation for one or more documents.
//
// This can be used to cancel parsing that is in progress.
func (c *RAGFlowClient) StopParsing(ctx context.Context, datasetID string, docIDs []string) error {
	body := map[string][]string{"document_ids": docIDs}
	_, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/api/v1/datasets/%s/documents/stop", datasetID), body)
	return err
}

// CreateChat creates a new chat assistant.
//
// The chat is bound to one or more datasets and can be configured with
// LLM settings and prompt templates.
//
// Example:
//
//	req := CreateChatRequest{
//		Name: "Product Q&A",
//		DatasetIDs: []string{datasetID1, datasetID2},
//		LLM: map[string]interface{}{
//			"model": "gpt-4",
//		},
//	}
//	chat, err := client.CreateChat(ctx, req)
func (c *RAGFlowClient) CreateChat(ctx context.Context, req CreateChatRequest) (*ChatAssistant, error) {
	apiResp, err := c.doRequest(ctx, http.MethodPost, "/api/v1/chats", req)
	if err != nil {
		return nil, err
	}
	var chat ChatAssistant
	if err := json.Unmarshal(apiResp.Data, &chat); err != nil {
		return nil, fmt.Errorf("parsing chat: %w", err)
	}
	return &chat, nil
}

// ListChats lists all chat assistants.
//
// Returns an empty slice if no chats exist (never returns nil).
func (c *RAGFlowClient) ListChats(ctx context.Context) ([]ChatAssistant, error) {
	apiResp, err := c.doRequest(ctx, http.MethodGet, "/api/v1/chats", nil)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Chats []ChatAssistant `json:"chats"`
		Total int             `json:"total"`
	}
	if err := json.Unmarshal(apiResp.Data, &wrapper); err != nil {
		return nil, fmt.Errorf("parsing chats: %w", err)
	}
	if wrapper.Chats == nil {
		wrapper.Chats = []ChatAssistant{}
	}
	return wrapper.Chats, nil
}

// UpdateChat updates metadata and configuration for an existing chat.
//
// Use pointer fields in UpdateChatRequest to only update desired fields.
func (c *RAGFlowClient) UpdateChat(ctx context.Context, chatID string, req UpdateChatRequest) (*ChatAssistant, error) {
	apiResp, err := c.doRequest(ctx, http.MethodPut, "/api/v1/chats/"+chatID, req)
	if err != nil {
		return nil, err
	}
	var chat ChatAssistant
	if err := json.Unmarshal(apiResp.Data, &chat); err != nil {
		return nil, fmt.Errorf("parsing chat: %w", err)
	}
	return &chat, nil
}

// DeleteChats deletes one or more chat assistants.
//
// Deleted chats cannot be recovered. Associated sessions are also deleted.
func (c *RAGFlowClient) DeleteChats(ctx context.Context, ids []string) error {
	body := map[string][]string{"ids": ids}
	_, err := c.doRequest(ctx, http.MethodDelete, "/api/v1/chats", body)
	return err
}

// ListChunks lists all chunks for a specific document, with automatic pagination.
//
// Chunks are the atomic units of retrieval and must be present in a document
// before Retrieve can find results.
func (c *RAGFlowClient) ListChunks(ctx context.Context, datasetID, docID string) ([]Chunk, error) {
	var allChunks []Chunk
	page := 1
	pageSize := 100
	for {
		path := fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks?page=%d&page_size=%d", datasetID, docID, page, pageSize)
		apiResp, err := c.doRequest(ctx, http.MethodGet, path, nil)
		if err != nil {
			return nil, err
		}
		var wrapper struct {
			Chunks []Chunk `json:"chunks"`
			Total  int     `json:"total"`
		}
		if err := json.Unmarshal(apiResp.Data, &wrapper); err != nil {
			return nil, fmt.Errorf("parsing chunks: %w", err)
		}
		allChunks = append(allChunks, wrapper.Chunks...)
		if len(allChunks) >= wrapper.Total || len(wrapper.Chunks) == 0 {
			break
		}
		page++
	}
	if allChunks == nil {
		allChunks = []Chunk{}
	}
	return allChunks, nil
}

// FetchAllChunks retrieves all chunks from all documents in a dataset.
//
// This is a convenience method that lists all documents and then all their chunks.
// For large datasets, this may take time and make many API requests.
// Failures to retrieve chunks for individual documents are logged but do not
// prevent retrieval of chunks from other documents.
func (c *RAGFlowClient) FetchAllChunks(ctx context.Context, datasetID string) ([]RetrievedChunk, error) {
	docs, err := c.ListDocuments(ctx, datasetID)
	if err != nil {
		return nil, fmt.Errorf("listing documents: %w", err)
	}

	var allChunks []RetrievedChunk
	for _, doc := range docs {
		chunks, err := c.ListChunks(ctx, datasetID, doc.ID)
		if err != nil {
			c.logger.Warn("failed to list chunks for document", zap.String("doc_id", doc.ID), zap.Error(err))
			continue
		}
		for _, chunk := range chunks {
			allChunks = append(allChunks, RetrievedChunk{
				Content: chunk.Content,
				DocName: doc.Name,
			})
		}
	}

	return allChunks, nil
}

// AddChunk manually adds a new chunk to a document.
//
// Normally chunks are created automatically during document parsing.
// Use this to add manually-crafted chunks or supplementary text.
func (c *RAGFlowClient) AddChunk(ctx context.Context, datasetID, docID, content string) (*Chunk, error) {
	path := fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks", datasetID, docID)
	body := map[string]string{"content": content}
	apiResp, err := c.doRequest(ctx, http.MethodPost, path, body)
	if err != nil {
		return nil, err
	}
	var chunk Chunk
	if err := json.Unmarshal(apiResp.Data, &chunk); err != nil {
		return nil, fmt.Errorf("parsing chunk: %w", err)
	}
	return &chunk, nil
}

// UpdateChunk modifies chunk content or availability.
//
// Use pointer fields in UpdateChunkRequest to only update desired fields.
// If Available is false, the chunk will not be returned in retrievals.
func (c *RAGFlowClient) UpdateChunk(ctx context.Context, datasetID, docID, chunkID string, req UpdateChunkRequest) error {
	path := fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks/%s", datasetID, docID, chunkID)
	_, err := c.doRequest(ctx, http.MethodPatch, path, req)
	return err
}

// DeleteChunks removes one or more chunks from a document.
//
// Deleted chunks cannot be recovered.
func (c *RAGFlowClient) DeleteChunks(ctx context.Context, datasetID, docID string, chunkIDs []string) error {
	path := fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks", datasetID, docID)
	body := map[string][]string{"ids": chunkIDs}
	_, err := c.doRequest(ctx, http.MethodDelete, path, body)
	return err
}
