package service

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
)

// RAGFlowManagementService manages knowledge base operations on RAGFlow: datasets, documents, chat assistants, and chunks.
// All methods are tenant-aware and credential-gated (each tenant has their own RAGFlow credentials).
type RAGFlowManagementService interface {
	// Dataset management
	CreateDataset(ctx context.Context, tenantID, credentialID string, req integration.CreateDatasetRequest) (*integration.DatasetDetail, error)
	ListDatasets(ctx context.Context, tenantID, credentialID string) ([]integration.DatasetDetail, error)
	UpdateDataset(ctx context.Context, tenantID, credentialID, datasetID string, req integration.UpdateDatasetRequest) (*integration.DatasetDetail, error)
	DeleteDatasets(ctx context.Context, tenantID, credentialID string, ids []string) error

	// Document management
	UploadDocuments(ctx context.Context, tenantID, credentialID, datasetID string, files []integration.UploadFile) ([]integration.Document, error)
	ListDocuments(ctx context.Context, tenantID, credentialID, datasetID string) ([]integration.Document, error)
	DeleteDocuments(ctx context.Context, tenantID, credentialID, datasetID string, docIDs []string) error
	StartParsing(ctx context.Context, tenantID, credentialID, datasetID string, docIDs []string) error
	StopParsing(ctx context.Context, tenantID, credentialID, datasetID string, docIDs []string) error

	// Chat assistant management
	CreateChat(ctx context.Context, tenantID, credentialID string, req integration.CreateChatRequest) (*integration.ChatAssistant, error)
	ListChats(ctx context.Context, tenantID, credentialID string) ([]integration.ChatAssistant, error)
	UpdateChat(ctx context.Context, tenantID, credentialID, chatID string, req integration.UpdateChatRequest) (*integration.ChatAssistant, error)
	DeleteChats(ctx context.Context, tenantID, credentialID string, ids []string) error

	// Retrieval
	Retrieve(ctx context.Context, tenantID, credentialID string, req integration.RetrievalRequest) (*integration.RetrievalResult, error)

	// Chunk management (fine-grained document content)
	GetDatasetFields(ctx context.Context, tenantID, credentialID, datasetID string) ([]string, error)
	ListChunks(ctx context.Context, tenantID, credentialID, datasetID, docID string) ([]integration.Chunk, error)
	AddChunk(ctx context.Context, tenantID, credentialID, datasetID, docID, content string) (*integration.Chunk, error)
	UpdateChunk(ctx context.Context, tenantID, credentialID, datasetID, docID, chunkID string, req integration.UpdateChunkRequest) error
	DeleteChunks(ctx context.Context, tenantID, credentialID, datasetID, docID string, chunkIDs []string) error
}

type ragflowManagementService struct {
	credSvc CredentialService
	logger  *zap.Logger
}

// NewRAGFlowManagementService creates a RAGFlow management service.
// credSvc resolves RAGFlow credentials from encrypted storage.
func NewRAGFlowManagementService(credSvc CredentialService) RAGFlowManagementService {
	return &ragflowManagementService{
		credSvc: credSvc,
		logger:  observability.Logger().Named("ragflow-mgmt"),
	}
}

// resolveClient creates a RAGFlow API client from a stored credential.
// Validates that the credential is actually a RAGFlow credential (not another type).
func (s *ragflowManagementService) resolveClient(ctx context.Context, tenantID, credentialID string) (*integration.RAGFlowClient, error) {
	cred, decrypted, err := s.credSvc.GetDecrypted(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("resolving credential: %w", err)
	}
	if cred.CredentialType != domain.CredTypeRAGFlow {
		return nil, fmt.Errorf("credential %s is not a RAGFlow credential (type: %s)", credentialID, cred.CredentialType)
	}
	return integration.NewRAGFlowClient(decrypted.BaseURL, decrypted.APIKey), nil
}

func (s *ragflowManagementService) CreateDataset(ctx context.Context, tenantID, credentialID string, req integration.CreateDatasetRequest) (*integration.DatasetDetail, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.CreateDataset(ctx, req)
}

func (s *ragflowManagementService) ListDatasets(ctx context.Context, tenantID, credentialID string) ([]integration.DatasetDetail, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.ListDatasetsDetailed(ctx)
}

func (s *ragflowManagementService) UpdateDataset(ctx context.Context, tenantID, credentialID, datasetID string, req integration.UpdateDatasetRequest) (*integration.DatasetDetail, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.UpdateDataset(ctx, datasetID, req)
}

func (s *ragflowManagementService) DeleteDatasets(ctx context.Context, tenantID, credentialID string, ids []string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.DeleteDatasets(ctx, ids)
}

func (s *ragflowManagementService) UploadDocuments(ctx context.Context, tenantID, credentialID, datasetID string, files []integration.UploadFile) ([]integration.Document, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.UploadDocuments(ctx, datasetID, files)
}

func (s *ragflowManagementService) ListDocuments(ctx context.Context, tenantID, credentialID, datasetID string) ([]integration.Document, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.ListDocuments(ctx, datasetID)
}

func (s *ragflowManagementService) DeleteDocuments(ctx context.Context, tenantID, credentialID, datasetID string, docIDs []string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.DeleteDocuments(ctx, datasetID, docIDs)
}

func (s *ragflowManagementService) StartParsing(ctx context.Context, tenantID, credentialID, datasetID string, docIDs []string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.StartParsing(ctx, datasetID, docIDs)
}

func (s *ragflowManagementService) StopParsing(ctx context.Context, tenantID, credentialID, datasetID string, docIDs []string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.StopParsing(ctx, datasetID, docIDs)
}

func (s *ragflowManagementService) CreateChat(ctx context.Context, tenantID, credentialID string, req integration.CreateChatRequest) (*integration.ChatAssistant, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.CreateChat(ctx, req)
}

func (s *ragflowManagementService) ListChats(ctx context.Context, tenantID, credentialID string) ([]integration.ChatAssistant, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.ListChats(ctx)
}

func (s *ragflowManagementService) UpdateChat(ctx context.Context, tenantID, credentialID, chatID string, req integration.UpdateChatRequest) (*integration.ChatAssistant, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.UpdateChat(ctx, chatID, req)
}

func (s *ragflowManagementService) DeleteChats(ctx context.Context, tenantID, credentialID string, ids []string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.DeleteChats(ctx, ids)
}

// GetDatasetFields extracts field names from the first chunk of the first document.
// Supports YAML key-value format, pipe-delimited markdown tables, and CSV headers.
// Used by the UI to enable output field mapping when creating RAG nodes.
func (s *ragflowManagementService) GetDatasetFields(ctx context.Context, tenantID, credentialID, datasetID string) ([]string, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	docs, err := client.ListDocuments(ctx, datasetID)
	if err != nil {
		return nil, fmt.Errorf("listing documents: %w", err)
	}
	if len(docs) == 0 {
		return nil, nil
	}

	chunks, err := client.ListChunks(ctx, datasetID, docs[0].ID)
	if err != nil {
		return nil, fmt.Errorf("listing chunks: %w", err)
	}
	if len(chunks) == 0 {
		return nil, nil
	}

	return extractFieldNames(chunks[0].Content), nil
}

// extractFieldNames parses field names from RAG chunk content in YAML, markdown table, or CSV format.
func extractFieldNames(content string) []string {
	var fields []string
	lines := strings.Split(strings.TrimSpace(content), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if idx := strings.Index(line, ": "); idx > 0 {
			fields = append(fields, strings.TrimSpace(line[:idx]))
		}
	}
	if len(fields) > 0 {
		return fields
	}

	// Pipe-delimited markdown table
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "|") && !strings.Contains(line, "---") {
			line = strings.TrimPrefix(strings.TrimSuffix(line, "|"), "|")
			for _, col := range strings.Split(line, "|") {
				col = strings.TrimSpace(col)
				if col != "" {
					fields = append(fields, col)
				}
			}
			return fields
		}
	}

	// CSV header row
	if len(lines) > 0 && strings.Contains(lines[0], ",") {
		for _, col := range strings.Split(lines[0], ",") {
			col = strings.TrimSpace(col)
			if col != "" {
				fields = append(fields, col)
			}
		}
	}

	return fields
}

func (s *ragflowManagementService) ListChunks(ctx context.Context, tenantID, credentialID, datasetID, docID string) ([]integration.Chunk, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.ListChunks(ctx, datasetID, docID)
}

func (s *ragflowManagementService) AddChunk(ctx context.Context, tenantID, credentialID, datasetID, docID, content string) (*integration.Chunk, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.AddChunk(ctx, datasetID, docID, content)
}

func (s *ragflowManagementService) UpdateChunk(ctx context.Context, tenantID, credentialID, datasetID, docID, chunkID string, req integration.UpdateChunkRequest) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.UpdateChunk(ctx, datasetID, docID, chunkID, req)
}

func (s *ragflowManagementService) DeleteChunks(ctx context.Context, tenantID, credentialID, datasetID, docID string, chunkIDs []string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.DeleteChunks(ctx, datasetID, docID, chunkIDs)
}

func (s *ragflowManagementService) Retrieve(ctx context.Context, tenantID, credentialID string, req integration.RetrievalRequest) (*integration.RetrievalResult, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.Retrieve(ctx, req)
}
