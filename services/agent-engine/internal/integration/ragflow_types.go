package integration

import "io"

// DatasetDetail represents comprehensive metadata about a RAGFlow dataset.
//
// It includes document and chunk counts, embedding model configuration,
// parser settings, and timestamps.
type DatasetDetail struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	EmbeddingModel string                 `json:"embedding_model"`
	ChunkMethod    string                 `json:"chunk_method"`
	ParserConfig   map[string]interface{} `json:"parser_config"`
	DocCount       int                    `json:"document_count"`
	ChunkCount     int                    `json:"chunk_count"`
	CreatedAt      int64                  `json:"create_time"`
	UpdatedAt      int64                  `json:"update_time"`
}

// CreateDatasetRequest is the request payload for creating a new dataset.
//
// Only Name is required; other fields are optional with server defaults.
type CreateDatasetRequest struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description,omitempty"`
	EmbeddingModel string                 `json:"embedding_model,omitempty"`
	ChunkMethod    string                 `json:"chunk_method,omitempty"`
	ParserConfig   map[string]interface{} `json:"parser_config,omitempty"`
}

// UpdateDatasetRequest is the request payload for updating a dataset.
//
// Use pointers for optional fields; omitted fields will not be updated.
type UpdateDatasetRequest struct {
	Name           *string                `json:"name,omitempty"`
	Description    *string                `json:"description,omitempty"`
	EmbeddingModel *string                `json:"embedding_model,omitempty"`
	ChunkMethod    *string                `json:"chunk_method,omitempty"`
	ParserConfig   map[string]interface{} `json:"parser_config,omitempty"`
}

// Document represents a file uploaded to a dataset.
//
// Status can be "parsing", "parsed", "failed", or "empty".
// Progress ranges from 0.0 to 1.0 during parsing.
// Run is an internal identifier for parsing operations.
type Document struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Size        int64   `json:"size"`
	ChunkCount  int     `json:"chunk_count"`
	Run         string  `json:"run"`
	Progress    float64 `json:"progress"`
	ProgressMsg string  `json:"progress_msg,omitempty"`
	Status      string  `json:"status"`
	CreatedAt   int64   `json:"create_time"`
}

// ChatAssistant represents a conversational AI assistant bound to one or more datasets.
//
// The assistant uses RAG (Retrieval-Augmented Generation) to provide answers
// based on document content. LLM and Prompt contain server-specific configuration.
type ChatAssistant struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	DatasetIDs []string               `json:"dataset_ids"`
	LLM        map[string]interface{} `json:"llm"`
	Prompt     map[string]interface{} `json:"prompt"`
	CreatedAt  int64                  `json:"create_time"`
	UpdatedAt  int64                  `json:"update_time"`
}

// CreateChatRequest is the request payload for creating a chat assistant.
//
// Name and DatasetIDs are required. LLM and Prompt are optional configuration overrides.
type CreateChatRequest struct {
	Name       string                 `json:"name"`
	DatasetIDs []string               `json:"dataset_ids"`
	LLM        map[string]interface{} `json:"llm,omitempty"`
	Prompt     map[string]interface{} `json:"prompt,omitempty"`
}

// UpdateChatRequest is the request payload for updating a chat assistant.
//
// Use pointers for optional fields; omitted fields will not be updated.
type UpdateChatRequest struct {
	Name       *string                `json:"name,omitempty"`
	DatasetIDs []string               `json:"dataset_ids,omitempty"`
	LLM        map[string]interface{} `json:"llm,omitempty"`
	Prompt     map[string]interface{} `json:"prompt,omitempty"`
}

// Chunk represents an atomic unit of text from a parsed document.
//
// Chunks are created during document parsing and are the units returned
// by retrieval. Available=false means the chunk is hidden from retrieval
// but not deleted.
type Chunk struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	DocName   string `json:"docnm_kwd"`
	Available bool   `json:"available"`
}

// UpdateChunkRequest is the request payload for updating a chunk.
//
// Use pointers for optional fields; omitted fields will not be updated.
type UpdateChunkRequest struct {
	Content   *string `json:"content,omitempty"`
	Available *bool   `json:"available,omitempty"`
}

// UploadFile represents a file to be uploaded to RAGFlow.
//
// Name is the filename and Reader provides the file content.
type UploadFile struct {
	Name   string
	Reader io.Reader
}
