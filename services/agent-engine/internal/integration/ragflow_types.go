package integration

import "io"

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

type CreateDatasetRequest struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description,omitempty"`
	EmbeddingModel string                 `json:"embedding_model,omitempty"`
	ChunkMethod    string                 `json:"chunk_method,omitempty"`
	ParserConfig   map[string]interface{} `json:"parser_config,omitempty"`
}

type UpdateDatasetRequest struct {
	Name           *string                `json:"name,omitempty"`
	Description    *string                `json:"description,omitempty"`
	EmbeddingModel *string                `json:"embedding_model,omitempty"`
	ChunkMethod    *string                `json:"chunk_method,omitempty"`
	ParserConfig   map[string]interface{} `json:"parser_config,omitempty"`
}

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

type ChatAssistant struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	DatasetIDs []string               `json:"dataset_ids"`
	LLM        map[string]interface{} `json:"llm"`
	Prompt     map[string]interface{} `json:"prompt"`
	CreatedAt  int64                  `json:"create_time"`
	UpdatedAt  int64                  `json:"update_time"`
}

type CreateChatRequest struct {
	Name       string                 `json:"name"`
	DatasetIDs []string               `json:"dataset_ids"`
	LLM        map[string]interface{} `json:"llm,omitempty"`
	Prompt     map[string]interface{} `json:"prompt,omitempty"`
}

type UpdateChatRequest struct {
	Name       *string                `json:"name,omitempty"`
	DatasetIDs []string               `json:"dataset_ids,omitempty"`
	LLM        map[string]interface{} `json:"llm,omitempty"`
	Prompt     map[string]interface{} `json:"prompt,omitempty"`
}

type Chunk struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	DocName   string `json:"docnm_kwd"`
	Available bool   `json:"available"`
}

type UpdateChunkRequest struct {
	Content   *string `json:"content,omitempty"`
	Available *bool   `json:"available,omitempty"`
}

type UploadFile struct {
	Name   string
	Reader io.Reader
}
