package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type RAGFlowHandler struct {
	ragflowSvc service.RAGFlowManagementService
}

func NewRAGFlowHandler(ragflowSvc service.RAGFlowManagementService) *RAGFlowHandler {
	return &RAGFlowHandler{ragflowSvc: ragflowSvc}
}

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

		v1.GET("/datasets/:dataset_id/fields", h.GetDatasetFields)
		v1.GET("/datasets/:dataset_id/documents/:document_id/chunks", h.ListChunks)
		v1.POST("/datasets/:dataset_id/documents/:document_id/chunks", h.AddChunk)
		v1.PATCH("/datasets/:dataset_id/documents/:document_id/chunks/:chunk_id", h.UpdateChunk)
		v1.DELETE("/datasets/:dataset_id/documents/:document_id/chunks", h.DeleteChunks)
	}
}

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
