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

type RAGFlowClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	breaker    *CircuitBreaker
	logger     *zap.Logger
}

func NewRAGFlowClient(baseURL, apiKey string) *RAGFlowClient {
	return &RAGFlowClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		breaker:    NewCircuitBreaker(3, 60*time.Second),
		logger:     observability.Logger().Named("ragflow-client"),
	}
}

type RetrievalRequest struct {
	DatasetID           string  `json:"dataset_id"`
	Question            string  `json:"question"`
	TopK                int     `json:"top_k"`
	SimilarityThreshold float64 `json:"similarity_threshold"`
	Reranking           bool    `json:"reranking"`
}

type RetrievalResult struct {
	Chunks []RetrievedChunk `json:"chunks"`
}

type RetrievedChunk struct {
	Content string  `json:"content"`
	DocName string  `json:"doc_name"`
	Page    int     `json:"page"`
	Score   float64 `json:"score"`
}

type Dataset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DocCount    int    `json:"doc_count"`
}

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

type ConversationRequest struct {
	ChatID    string `json:"chat_id"`
	SessionID string `json:"session_id,omitempty"`
	Question  string `json:"question"`
	Stream    bool   `json:"stream"`
}

type ConversationResponse struct {
	SessionID string `json:"session_id"`
	Answer    string `json:"answer"`
}

type ragflowAPIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data"`
}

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

func (c *RAGFlowClient) Close() {
	c.httpClient.CloseIdleConnections()
}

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

func (c *RAGFlowClient) DeleteDatasets(ctx context.Context, ids []string) error {
	body := map[string][]string{"ids": ids}
	_, err := c.doRequest(ctx, http.MethodDelete, "/api/v1/datasets", body)
	return err
}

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

func (c *RAGFlowClient) DeleteDocuments(ctx context.Context, datasetID string, docIDs []string) error {
	body := map[string][]string{"ids": docIDs}
	_, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/datasets/%s/documents", datasetID), body)
	return err
}

func (c *RAGFlowClient) StartParsing(ctx context.Context, datasetID string, docIDs []string) error {
	body := map[string][]string{"document_ids": docIDs}
	_, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/api/v1/datasets/%s/documents/parse", datasetID), body)
	return err
}

func (c *RAGFlowClient) StopParsing(ctx context.Context, datasetID string, docIDs []string) error {
	body := map[string][]string{"document_ids": docIDs}
	_, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/api/v1/datasets/%s/documents/stop", datasetID), body)
	return err
}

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

func (c *RAGFlowClient) DeleteChats(ctx context.Context, ids []string) error {
	body := map[string][]string{"ids": ids}
	_, err := c.doRequest(ctx, http.MethodDelete, "/api/v1/chats", body)
	return err
}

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

func (c *RAGFlowClient) UpdateChunk(ctx context.Context, datasetID, docID, chunkID string, req UpdateChunkRequest) error {
	path := fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks/%s", datasetID, docID, chunkID)
	_, err := c.doRequest(ctx, http.MethodPatch, path, req)
	return err
}

func (c *RAGFlowClient) DeleteChunks(ctx context.Context, datasetID, docID string, chunkIDs []string) error {
	path := fmt.Sprintf("/api/v1/datasets/%s/documents/%s/chunks", datasetID, docID)
	body := map[string][]string{"ids": chunkIDs}
	_, err := c.doRequest(ctx, http.MethodDelete, path, body)
	return err
}
