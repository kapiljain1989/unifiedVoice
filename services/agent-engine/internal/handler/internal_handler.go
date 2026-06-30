package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type InternalHandler struct {
	provisioningSvc service.RAGFlowProvisioningService
	dbSvc           service.DatabaseService
}

func NewInternalHandler(provisioningSvc service.RAGFlowProvisioningService, dbSvc service.DatabaseService) *InternalHandler {
	return &InternalHandler{provisioningSvc: provisioningSvc, dbSvc: dbSvc}
}

func (h *InternalHandler) RegisterRoutes(router *gin.Engine) {
	internal := router.Group("/internal/v1")
	internal.POST("/ragflow/provision-user", h.provisionUser)
	internal.POST("/database/context", h.getDatabaseContext)
}

type provisionUserRequest struct {
	TenantID string `json:"tenant_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
	Email    string `json:"email" binding:"required"`
	FullName string `json:"full_name"`
}

func (h *InternalHandler) provisionUser(c *gin.Context) {
	if h.provisioningSvc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ragflow provisioning not configured"})
		return
	}

	var req provisionUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.provisioningSvc.ProvisionUser(c.Request.Context(), req.TenantID, req.UserID, req.Email, req.FullName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type databaseContextRequest struct {
	TenantID     string `json:"tenant_id" binding:"required"`
	CredentialID string `json:"credential_id" binding:"required"`
	Question     string `json:"question" binding:"required"`
}

func (h *InternalHandler) getDatabaseContext(c *gin.Context) {
	if h.dbSvc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database service not configured"})
		return
	}

	var req databaseContextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.dbSvc.TextToSQL(c.Request.Context(), req.TenantID, "system", req.CredentialID, req.Question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("SQL: %s\n", result.GeneratedSQL))
	sb.WriteString(fmt.Sprintf("Rows returned: %d (in %dms)\n\n", result.RowCount, result.ExecutionMs))
	for i, row := range result.Rows {
		if i >= 20 {
			sb.WriteString(fmt.Sprintf("... and %d more rows\n", result.RowCount-20))
			break
		}
		for _, col := range result.Columns {
			sb.WriteString(fmt.Sprintf("%s: %v  ", col, row[col]))
		}
		sb.WriteString("\n")
	}

	c.JSON(http.StatusOK, gin.H{"context": sb.String()})
}
