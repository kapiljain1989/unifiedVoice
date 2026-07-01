package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/auth"
	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/httputil"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type DatabaseHandler struct {
	dbSvc service.DatabaseService
}

func NewDatabaseHandler(dbSvc service.DatabaseService) *DatabaseHandler {
	return &DatabaseHandler{dbSvc: dbSvc}
}

func (h *DatabaseHandler) RegisterRoutes(r *gin.Engine, validator auth.TokenValidator) {
	v1 := r.Group("/v1/database")
	v1.Use(auth.GinMiddleware(validator))
	{
		v1.POST("/test-connection", h.TestConnection)
		v1.GET("/schema", h.GetSchema)
		v1.POST("/query", h.ExecuteQuery)
		v1.POST("/text-to-sql", h.TextToSQL)
		v1.POST("/text-to-sql/:history_id/save", h.SaveGeneratedQuery)

		v1.POST("/saved-queries", h.CreateSavedQuery)
		v1.GET("/saved-queries", h.ListSavedQueries)
		v1.PUT("/saved-queries/:id", h.UpdateSavedQuery)
		v1.DELETE("/saved-queries/:id", h.DeleteSavedQuery)
		v1.POST("/saved-queries/:id/execute", h.ExecuteSavedQuery)

		v1.GET("/history", h.ListHistory)
		v1.POST("/history/:id/feedback", h.SubmitFeedback)
		v1.GET("/stats", h.GetFeedbackStats)
	}
}

func (h *DatabaseHandler) extractContext(c *gin.Context) (tenantID, userID string, err error) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		return "", "", apperrors.Unauthorized("authentication required")
	}
	return uc.TenantID, uc.UserID, nil
}

func (h *DatabaseHandler) TestConnection(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	var body struct {
		CredentialID string `json:"credential_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("credential_id required"))
		return
	}
	if err := h.dbSvc.TestConnection(c.Request.Context(), tenantID, body.CredentialID); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "testing connection"))
		return
	}
	httputil.OK(c, gin.H{"connected": true})
}

func (h *DatabaseHandler) GetSchema(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	credentialID := c.Query("credential_id")
	if credentialID == "" {
		httputil.Error(c, apperrors.InvalidInput("credential_id required"))
		return
	}
	schema, err := h.dbSvc.GetSchema(c.Request.Context(), tenantID, credentialID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting schema"))
		return
	}
	httputil.OK(c, schema)
}

func (h *DatabaseHandler) ExecuteQuery(c *gin.Context) {
	tenantID, userID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	var body struct {
		CredentialID string `json:"credential_id" binding:"required"`
		SQL          string `json:"sql" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("credential_id and sql required"))
		return
	}
	result, err := h.dbSvc.ExecuteQuery(c.Request.Context(), tenantID, userID, body.CredentialID, body.SQL)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "executing query"))
		return
	}
	httputil.OK(c, result)
}

func (h *DatabaseHandler) TextToSQL(c *gin.Context) {
	tenantID, userID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	var body struct {
		CredentialID string `json:"credential_id" binding:"required"`
		Question     string `json:"question" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("credential_id and question required"))
		return
	}
	result, err := h.dbSvc.TextToSQL(c.Request.Context(), tenantID, userID, body.CredentialID, body.Question)
	if err != nil {
		observability.Logger().Error("text-to-sql failed", zap.Error(err), zap.String("credential_id", body.CredentialID))
		httputil.Error(c, apperrors.Wrap(err, "text-to-sql"))
		return
	}
	httputil.OK(c, result)
}

func (h *DatabaseHandler) SaveGeneratedQuery(c *gin.Context) {
	tenantID, userID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	historyID := c.Param("history_id")
	var body struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("name required"))
		return
	}
	query, err := h.dbSvc.SaveGeneratedQuery(c.Request.Context(), tenantID, userID, historyID, body.Name, body.Description)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "saving generated query"))
		return
	}
	httputil.Created(c, query)
}

func (h *DatabaseHandler) CreateSavedQuery(c *gin.Context) {
	tenantID, userID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	req, err := httputil.BindAndValidate[service.CreateSavedQueryRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	query, err := h.dbSvc.CreateSavedQuery(c.Request.Context(), tenantID, userID, req)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "creating saved query"))
		return
	}
	httputil.Created(c, query)
}

func (h *DatabaseHandler) ListSavedQueries(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	credentialID := c.Query("credential_id")
	if credentialID == "" {
		httputil.Error(c, apperrors.InvalidInput("credential_id required"))
		return
	}
	queries, err := h.dbSvc.ListSavedQueries(c.Request.Context(), tenantID, credentialID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing saved queries"))
		return
	}
	httputil.OK(c, queries)
}

func (h *DatabaseHandler) UpdateSavedQuery(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	req, err := httputil.BindAndValidate[service.UpdateSavedQueryRequest](c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	req.ID = c.Param("id")
	if err := h.dbSvc.UpdateSavedQuery(c.Request.Context(), tenantID, req); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "updating saved query"))
		return
	}
	httputil.OK(c, gin.H{"updated": true})
}

func (h *DatabaseHandler) DeleteSavedQuery(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	id := c.Param("id")
	if err := h.dbSvc.DeleteSavedQuery(c.Request.Context(), tenantID, id); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "deleting saved query"))
		return
	}
	httputil.OK(c, gin.H{"deleted": true})
}

func (h *DatabaseHandler) ExecuteSavedQuery(c *gin.Context) {
	tenantID, userID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	queryID := c.Param("id")
	var body struct {
		Params map[string]string `json:"params"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		body.Params = map[string]string{}
	}
	result, err := h.dbSvc.ExecuteSavedQuery(c.Request.Context(), tenantID, userID, queryID, body.Params)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "executing saved query"))
		return
	}
	httputil.OK(c, result)
}

func (h *DatabaseHandler) ListHistory(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	credentialID := c.Query("credential_id")
	if credentialID == "" {
		httputil.Error(c, apperrors.InvalidInput("credential_id required"))
		return
	}
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	history, err := h.dbSvc.ListHistory(c.Request.Context(), tenantID, credentialID, limit)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "listing history"))
		return
	}
	httputil.OK(c, history)
}

func (h *DatabaseHandler) SubmitFeedback(c *gin.Context) {
	tenantID, userID, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	historyID := c.Param("id")
	var body struct {
		Rating  string `json:"rating" binding:"required"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httputil.Error(c, apperrors.InvalidInput("rating required"))
		return
	}
	if err := h.dbSvc.SubmitFeedback(c.Request.Context(), tenantID, userID, historyID, body.Rating, body.Comment); err != nil {
		httputil.Error(c, apperrors.Wrap(err, "submitting feedback"))
		return
	}
	httputil.OK(c, gin.H{"submitted": true})
}

func (h *DatabaseHandler) GetFeedbackStats(c *gin.Context) {
	tenantID, _, err := h.extractContext(c)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	credentialID := c.Query("credential_id")
	if credentialID == "" {
		httputil.Error(c, apperrors.InvalidInput("credential_id required"))
		return
	}
	stats, err := h.dbSvc.GetFeedbackStats(c.Request.Context(), tenantID, credentialID)
	if err != nil {
		httputil.Error(c, apperrors.Wrap(err, "getting feedback stats"))
		return
	}
	httputil.OK(c, stats)
}
