package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// RAGFlowHandler exposes REST endpoints for managing RAGFlow knowledge bases.
// RAGFlow provides retrieval-augmented generation: upload documents, parse them
// into searchable chunks, and retrieve relevant context during agent conversations.
//
// All endpoints require JWT auth and a `?credential_id=...` query parameter that
// identifies which RAGFlow credential (API key + server URL) to use. This allows
// tenants to connect to different RAGFlow instances.
//
// Resource hierarchy:
//
//	Datasets
//	  └── Documents (uploaded files: PDF, DOCX, TXT, etc.)
//	        └── Chunks (parsed text segments, the retrieval unit)
//	Chat Assistants (RAGFlow chat configs linked to datasets)
//
// Typical workflow:
//  1. Create a dataset:         POST /v1/ragflow/datasets?credential_id=CRED
//  2. Upload documents to it:   POST /v1/ragflow/datasets/DS_ID/documents?credential_id=CRED
//  3. Parse the documents:      POST /v1/ragflow/datasets/DS_ID/documents/parse?credential_id=CRED
//  4. Use in agent graph:       Add a "ragflow" node referencing the dataset_id
type RAGFlowHandler struct {
	ragflowSvc service.RAGFlowManagementService
	reranker   *integration.RerankerClient
}

// NewRAGFlowHandler creates a RAGFlow management handler.
//
// Example (from cmd/server/main.go):
//
//	ragflowHandler := handler.NewRAGFlowHandler(ragflowMgmtSvc, rerankerURL)
//	ragflowHandler.RegisterRoutes(router, jwtValidator)
func NewRAGFlowHandler(ragflowSvc service.RAGFlowManagementService, rerankerURL string) *RAGFlowHandler {
	var reranker *integration.RerankerClient
	if rerankerURL != "" {
		reranker = integration.NewRerankerClient(rerankerURL)
	}
	return &RAGFlowHandler{ragflowSvc: ragflowSvc, reranker: reranker}
}

// RegisterRoutes mounts all RAGFlow management endpoints with JWT middleware.
//
// Dataset routes:
//
//	POST   /v1/ragflow/datasets                         — Create dataset
//	GET    /v1/ragflow/datasets                         — List datasets
//	PUT    /v1/ragflow/datasets/:dataset_id             — Update dataset
//	DELETE /v1/ragflow/datasets                         — Delete datasets (bulk)
//
// Document routes:
//
//	POST   /v1/ragflow/datasets/:dataset_id/documents          — Upload files (multipart)
//	GET    /v1/ragflow/datasets/:dataset_id/documents           — List documents
//	DELETE /v1/ragflow/datasets/:dataset_id/documents           — Delete documents (bulk)
//	POST   /v1/ragflow/datasets/:dataset_id/documents/parse     — Start document parsing
//	DELETE /v1/ragflow/datasets/:dataset_id/documents/parse     — Stop parsing
//
// Chat assistant routes:
//
//	POST   /v1/ragflow/chats              — Create chat assistant
//	GET    /v1/ragflow/chats              — List chat assistants
//	PUT    /v1/ragflow/chats/:chat_id     — Update chat assistant
//	DELETE /v1/ragflow/chats              — Delete chat assistants (bulk)
//
// Chunk routes:
//
//	GET    /v1/ragflow/datasets/:dataset_id/fields                                    — Dataset fields
//	GET    /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks             — List chunks
//	POST   /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks             — Add chunk
//	PATCH  /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks/:chunk_id   — Update chunk
//	DELETE /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks             — Delete chunks (bulk)
func (h *RAGFlowHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/ragflow")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/datasets", h.CreateDataset)
		v1.GET("/datasets", h.ListDatasets)
		v1.PUT("/datasets/:dataset_id", h.UpdateDataset)
		v1.DELETE("/datasets", h.DeleteDatasets)

		v1.POST("/datasets/:dataset_id/documents", h.UploadDocuments)
		v1.GET("/datasets/:dataset_id/documents", h.ListDocuments)
		v1.DELETE("/datasets/:dataset_id/documents", h.DeleteDocuments)
		v1.POST("/datasets/:dataset_id/documents/parse", h.StartParsing)
		v1.DELETE("/datasets/:dataset_id/documents/parse", h.StopParsing)

		v1.POST("/chats", h.CreateChat)
		v1.GET("/chats", h.ListChats)
		v1.PUT("/chats/:chat_id", h.UpdateChat)
		v1.DELETE("/chats", h.DeleteChats)

		v1.POST("/datasets/:dataset_id/retrieve", h.RetrieveChunks)

		v1.GET("/datasets/:dataset_id/fields", h.GetDatasetFields)
		v1.GET("/datasets/:dataset_id/documents/:document_id/chunks", h.ListChunks)
		v1.POST("/datasets/:dataset_id/documents/:document_id/chunks", h.AddChunk)
		v1.PATCH("/datasets/:dataset_id/documents/:document_id/chunks/:chunk_id", h.UpdateChunk)
		v1.DELETE("/datasets/:dataset_id/documents/:document_id/chunks", h.DeleteChunks)
	}
}

// extractContext pulls tenant ID from JWT and credential_id from the query string.
// Every RAGFlow endpoint requires both — the credential resolves which RAGFlow
// server and API key to use.
//
// Example URL: GET /v1/ragflow/datasets?credential_id=01J4CRED...
func (h *RAGFlowHandler) extractContext(c *gin.Context) (tenantID, credentialID string, err error) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		return "", "", apperrors.Unauthorized("authentication required")
	}
	credentialID = c.Query("credential_id")
	if credentialID == "" {
		return "", "", apperrors.InvalidInput("credential_id query parameter required")
	}
	return uc.TenantID, credentialID, nil
}

// --- Datasets ---
// Datasets are top-level knowledge base containers in RAGFlow. Each dataset holds
// documents that are parsed into chunks for retrieval during agent conversations.

// CreateDataset creates a new knowledge base dataset in RAGFlow.
//
//	POST /v1/ragflow/datasets?credential_id=CRED_ID
//
// Request body (CreateDatasetRequest):
//
//	{
//	  "name": "Product FAQ",
//	  "description": "Customer-facing product documentation",
//	  "language": "English",
//	  "chunk_method": "naive"
//	}
//
// Returns 201 with the created dataset object.
//
// Example curl:
//
//	curl -X POST "http://localhost:8097/v1/ragflow/datasets?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Product FAQ","language":"English"}'
func (h *RAGFlowHandler) CreateDataset(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	req, err := httputil.BindAndValidate[integration.CreateDatasetRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	dataset, err := h.ragflowSvc.CreateDataset(c.Request.Context(), tenantID, credID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "creating dataset"))
		return
	}
	httputil.Created(c, dataset)
}

// ListDatasets returns all datasets accessible via the given credential.
//
//	GET /v1/ragflow/datasets?credential_id=CRED_ID
//
// Returns 200 with an array of dataset objects.
//
// Example curl:
//
//	curl "http://localhost:8097/v1/ragflow/datasets?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN"
func (h *RAGFlowHandler) ListDatasets(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasets, err := h.ragflowSvc.ListDatasets(c.Request.Context(), tenantID, credID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing datasets"))
		return
	}
	httputil.OK(c, datasets)
}

// UpdateDataset modifies a dataset's name, description, or configuration.
//
//	PUT /v1/ragflow/datasets/:dataset_id?credential_id=CRED_ID
//
// Example curl:
//
//	curl -X PUT "http://localhost:8097/v1/ragflow/datasets/DS123?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Updated FAQ"}'
func (h *RAGFlowHandler) UpdateDataset(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	req, err := httputil.BindAndValidate[integration.UpdateDatasetRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	dataset, err := h.ragflowSvc.UpdateDataset(c.Request.Context(), tenantID, credID, datasetID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating dataset"))
		return
	}
	httputil.OK(c, dataset)
}

// DeleteDatasets removes one or more datasets by ID. This also deletes all
// documents and chunks within the datasets.
//
//	DELETE /v1/ragflow/datasets?credential_id=CRED_ID
//
// Request body:
//
//	{"ids": ["DS123", "DS456"]}
//
// Example curl:
//
//	curl -X DELETE "http://localhost:8097/v1/ragflow/datasets?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"ids":["DS123"]}'
func (h *RAGFlowHandler) DeleteDatasets(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	var body struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("ids required"))
		return
	}
	if err := h.ragflowSvc.DeleteDatasets(c.Request.Context(), tenantID, credID, body.IDs); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting datasets"))
		return
	}
	httputil.OK(c, gin.H{"deleted": true})
}

// --- Documents ---
// Documents are files uploaded to a dataset. After upload, they must be parsed
// to generate searchable chunks. Supported formats: PDF, DOCX, TXT, MD, HTML, etc.

// UploadDocuments uploads one or more files to a dataset via multipart form.
//
//	POST /v1/ragflow/datasets/:dataset_id/documents?credential_id=CRED_ID
//
// The files are sent as multipart form fields named "file". Multiple files
// can be uploaded in a single request.
//
// Example curl (upload two files):
//
//	curl -X POST "http://localhost:8097/v1/ragflow/datasets/DS123/documents?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -F "file=@product-guide.pdf" \
//	  -F "file=@faq.docx"
//
// Returns 201 with an array of created document objects.
// After upload, call StartParsing to extract chunks from the documents.
func (h *RAGFlowHandler) UploadDocuments(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")

	form, err := c.MultipartForm()
	if err != nil {
		httputil.Error(c, apperrors.InvalidInput("multipart form required"))
		return
	}

	fileHeaders := form.File["file"]
	if len(fileHeaders) == 0 {
		httputil.Error(c, apperrors.InvalidInput("at least one file required"))
		return
	}

	var files []integration.UploadFile
	for _, fh := range fileHeaders {
		f, err := fh.Open()
		if err != nil {
			httputil.Error(c, apperrors.Wrap(err, "opening uploaded file"))
			return
		}
		defer f.Close()
		files = append(files, integration.UploadFile{Name: fh.Filename, Reader: f})
	}

	docs, err := h.ragflowSvc.UploadDocuments(c.Request.Context(), tenantID, credID, datasetID, files)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "uploading documents"))
		return
	}
	httputil.Created(c, docs)
}

// ListDocuments returns all documents in a dataset.
//
//	GET /v1/ragflow/datasets/:dataset_id/documents?credential_id=CRED_ID
//
// Each document includes parse status (e.g. "pending", "parsing", "completed").
//
// Example curl:
//
//	curl "http://localhost:8097/v1/ragflow/datasets/DS123/documents?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN"
func (h *RAGFlowHandler) ListDocuments(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	docs, err := h.ragflowSvc.ListDocuments(c.Request.Context(), tenantID, credID, datasetID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing documents"))
		return
	}
	httputil.OK(c, docs)
}

// DeleteDocuments removes one or more documents from a dataset by ID.
// Also deletes all chunks generated from these documents.
//
//	DELETE /v1/ragflow/datasets/:dataset_id/documents?credential_id=CRED_ID
//
// Request body:
//
//	{"ids": ["DOC123", "DOC456"]}
//
// Example curl:
//
//	curl -X DELETE "http://localhost:8097/v1/ragflow/datasets/DS123/documents?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"ids":["DOC123"]}'
func (h *RAGFlowHandler) DeleteDocuments(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	var body struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("ids required"))
		return
	}
	if err := h.ragflowSvc.DeleteDocuments(c.Request.Context(), tenantID, credID, datasetID, body.IDs); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting documents"))
		return
	}
	httputil.OK(c, gin.H{"deleted": true})
}

// StartParsing triggers asynchronous parsing for the specified documents.
// Parsing extracts text content and splits it into chunks for retrieval.
// Documents must be parsed before they can be searched by agent ragflow nodes.
//
//	POST /v1/ragflow/datasets/:dataset_id/documents/parse?credential_id=CRED_ID
//
// Request body:
//
//	{"document_ids": ["DOC123", "DOC456"]}
//
// Returns 200 with {"parsing": true}. Parsing runs asynchronously in RAGFlow;
// check document status via ListDocuments to monitor progress.
//
// Example curl:
//
//	curl -X POST "http://localhost:8097/v1/ragflow/datasets/DS123/documents/parse?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"document_ids":["DOC123"]}'
func (h *RAGFlowHandler) StartParsing(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	var body struct {
		DocumentIDs []string `json:"document_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("document_ids required"))
		return
	}
	if err := h.ragflowSvc.StartParsing(c.Request.Context(), tenantID, credID, datasetID, body.DocumentIDs); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "starting parse"))
		return
	}
	httputil.OK(c, gin.H{"parsing": true})
}

// StopParsing cancels an in-progress parse for the specified documents.
//
//	DELETE /v1/ragflow/datasets/:dataset_id/documents/parse?credential_id=CRED_ID
//
// Request body:
//
//	{"document_ids": ["DOC123"]}
//
// Example curl:
//
//	curl -X DELETE "http://localhost:8097/v1/ragflow/datasets/DS123/documents/parse?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"document_ids":["DOC123"]}'
func (h *RAGFlowHandler) StopParsing(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	var body struct {
		DocumentIDs []string `json:"document_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("document_ids required"))
		return
	}
	if err := h.ragflowSvc.StopParsing(c.Request.Context(), tenantID, credID, datasetID, body.DocumentIDs); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "stopping parse"))
		return
	}
	httputil.OK(c, gin.H{"stopped": true})
}

// --- Chat Assistants ---
// Chat assistants are RAGFlow's conversation configurations that link datasets
// to retrieval parameters (top_k, similarity threshold, reranking model, etc.).

// CreateChat creates a new RAGFlow chat assistant linked to one or more datasets.
//
//	POST /v1/ragflow/chats?credential_id=CRED_ID
//
// Request body (CreateChatRequest):
//
//	{
//	  "name": "Support Assistant",
//	  "dataset_ids": ["DS123"],
//	  "llm": {"model_name": "gpt-4o"},
//	  "prompt": {"system": "You are a helpful support agent."}
//	}
//
// Returns 201 with the created chat assistant object.
//
// Example curl:
//
//	curl -X POST "http://localhost:8097/v1/ragflow/chats?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Support Assistant","dataset_ids":["DS123"]}'
func (h *RAGFlowHandler) CreateChat(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	req, err := httputil.BindAndValidate[integration.CreateChatRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	chat, err := h.ragflowSvc.CreateChat(c.Request.Context(), tenantID, credID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "creating chat assistant"))
		return
	}
	httputil.Created(c, chat)
}

// ListChats returns all chat assistants for the given credential.
//
//	GET /v1/ragflow/chats?credential_id=CRED_ID
//
// Example curl:
//
//	curl "http://localhost:8097/v1/ragflow/chats?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN"
func (h *RAGFlowHandler) ListChats(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	chats, err := h.ragflowSvc.ListChats(c.Request.Context(), tenantID, credID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing chat assistants"))
		return
	}
	httputil.OK(c, chats)
}

// UpdateChat modifies a chat assistant's configuration.
//
//	PUT /v1/ragflow/chats/:chat_id?credential_id=CRED_ID
//
// Example curl (update linked datasets):
//
//	curl -X PUT "http://localhost:8097/v1/ragflow/chats/CHAT123?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"dataset_ids":["DS123","DS456"]}'
func (h *RAGFlowHandler) UpdateChat(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	chatID := c.Param("chat_id")
	req, err := httputil.BindAndValidate[integration.UpdateChatRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	chat, err := h.ragflowSvc.UpdateChat(c.Request.Context(), tenantID, credID, chatID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating chat assistant"))
		return
	}
	httputil.OK(c, chat)
}

// DeleteChats removes one or more chat assistants by ID.
//
//	DELETE /v1/ragflow/chats?credential_id=CRED_ID
//
// Request body:
//
//	{"ids": ["CHAT123"]}
//
// Example curl:
//
//	curl -X DELETE "http://localhost:8097/v1/ragflow/chats?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"ids":["CHAT123"]}'
func (h *RAGFlowHandler) DeleteChats(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	var body struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("ids required"))
		return
	}
	if err := h.ragflowSvc.DeleteChats(c.Request.Context(), tenantID, credID, body.IDs); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting chat assistants"))
		return
	}
	httputil.OK(c, gin.H{"deleted": true})
}

// --- Chunks ---
// Chunks are the atomic retrieval units in RAGFlow. They're generated by parsing
// documents, but can also be manually added or edited. During agent execution,
// a ragflow node queries chunks by similarity to the user's question and injects
// the top results into the LLM context.

// GetDatasetFields returns the available metadata fields for a dataset.
// These fields can be used for filtering during retrieval.
//
//	GET /v1/ragflow/datasets/:dataset_id/fields?credential_id=CRED_ID
//
// Returns 200 with {"fields": ["title", "source", "page_number", ...]}.
//
// Example curl:
//
//	curl "http://localhost:8097/v1/ragflow/datasets/DS123/fields?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN"
func (h *RAGFlowHandler) GetDatasetFields(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	fields, err := h.ragflowSvc.GetDatasetFields(c.Request.Context(), tenantID, credID, datasetID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting dataset fields"))
		return
	}
	if fields == nil {
		fields = []string{}
	}
	httputil.OK(c, gin.H{"fields": fields})
}

// ListChunks returns all chunks for a specific document.
//
//	GET /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks?credential_id=CRED_ID
//
// Each chunk includes its text content, metadata, and embedding status.
//
// Example curl:
//
//	curl "http://localhost:8097/v1/ragflow/datasets/DS123/documents/DOC456/chunks?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN"
func (h *RAGFlowHandler) ListChunks(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	docID := c.Param("document_id")
	chunks, err := h.ragflowSvc.ListChunks(c.Request.Context(), tenantID, credID, datasetID, docID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing chunks"))
		return
	}
	httputil.OK(c, chunks)
}

// AddChunk manually adds a text chunk to a document. Useful for injecting
// curated knowledge that isn't part of the original document.
//
//	POST /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks?credential_id=CRED_ID
//
// Request body:
//
//	{"content": "Our return policy allows returns within 30 days of purchase."}
//
// Returns 201 with the created chunk object.
//
// Example curl:
//
//	curl -X POST "http://localhost:8097/v1/ragflow/datasets/DS123/documents/DOC456/chunks?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"content":"Our return policy allows returns within 30 days."}'
func (h *RAGFlowHandler) AddChunk(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	docID := c.Param("document_id")
	var body struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("content required"))
		return
	}
	chunk, err := h.ragflowSvc.AddChunk(c.Request.Context(), tenantID, credID, datasetID, docID, body.Content)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "adding chunk"))
		return
	}
	httputil.Created(c, chunk)
}

// UpdateChunk modifies a chunk's content or metadata.
//
//	PATCH /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks/:chunk_id?credential_id=CRED_ID
//
// Example curl:
//
//	curl -X PATCH "http://localhost:8097/v1/ragflow/datasets/DS123/documents/DOC456/chunks/CHK789?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"content":"Updated: Returns accepted within 60 days."}'
func (h *RAGFlowHandler) UpdateChunk(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	docID := c.Param("document_id")
	chunkID := c.Param("chunk_id")
	req, err := httputil.BindAndValidate[integration.UpdateChunkRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	if err := h.ragflowSvc.UpdateChunk(c.Request.Context(), tenantID, credID, datasetID, docID, chunkID, req); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating chunk"))
		return
	}
	httputil.OK(c, gin.H{"updated": true})
}

// DeleteChunks removes one or more chunks from a document by ID.
//
//	DELETE /v1/ragflow/datasets/:dataset_id/documents/:document_id/chunks?credential_id=CRED_ID
//
// Request body:
//
//	{"ids": ["CHK789"]}
//
// Example curl:
//
//	curl -X DELETE "http://localhost:8097/v1/ragflow/datasets/DS123/documents/DOC456/chunks?credential_id=01J4C..." \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"ids":["CHK789"]}'
func (h *RAGFlowHandler) DeleteChunks(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	docID := c.Param("document_id")
	var body struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("ids required"))
		return
	}
	if err := h.ragflowSvc.DeleteChunks(c.Request.Context(), tenantID, credID, datasetID, docID, body.IDs); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting chunks"))
		return
	}
	httputil.OK(c, gin.H{"deleted": true})
}

func (h *RAGFlowHandler) RetrieveChunks(c *gin.Context) {
	tenantID, credID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	datasetID := c.Param("dataset_id")
	var body struct {
		Question            string  `json:"question" binding:"required"`
		TopK                int     `json:"top_k"`
		SimilarityThreshold float64 `json:"similarity_threshold"`
		RerankID            string  `json:"rerank_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("question required"))
		return
	}
	if body.TopK <= 0 {
		body.TopK = 5
	}

	req := integration.RetrievalRequest{
		DatasetIDs:          []string{datasetID},
		Question:            body.Question,
		TopK:                body.TopK,
		SimilarityThreshold: body.SimilarityThreshold,
	}
	result, err := h.ragflowSvc.Retrieve(c.Request.Context(), tenantID, credID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "retrieving chunks"))
		return
	}

	if body.RerankID != "" && h.reranker != nil && len(result.Chunks) > 0 {
		reranked, rerr := h.reranker.Rerank(c.Request.Context(), body.Question, result.Chunks)
		if rerr == nil {
			result.Chunks = reranked
			if len(result.Chunks) > body.TopK {
				result.Chunks = result.Chunks[:body.TopK]
			}
		}
	}

	httputil.OK(c, result)
}
