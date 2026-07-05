package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// InternalHandler provides service-to-service endpoints that are NOT exposed
// to external clients. These routes have no JWT authentication — they are
// intended to be called by other UnifiedVoice microservices (e.g. auth service
// provisioning a new user, or LLM enrichment service fetching database context).
//
// Routes are mounted under /internal/v1/ and should be blocked from external
// access at the ingress/load balancer level in production.
//
// Endpoints:
//
//	POST /internal/v1/ragflow/provision-user  — Create a RAGFlow user account
//	POST /internal/v1/database/context        — Get database query results as LLM context
type InternalHandler struct {
	provisioningSvc service.RAGFlowProvisioningService
	dbSvc           service.DatabaseService
}

// NewInternalHandler creates a handler for internal service-to-service APIs.
//
// Example (from cmd/server/main.go):
//
//	internalHandler := handler.NewInternalHandler(ragflowProvisioningSvc, dbSvc)
//	internalHandler.RegisterRoutes(router)
func NewInternalHandler(provisioningSvc service.RAGFlowProvisioningService, dbSvc service.DatabaseService) *InternalHandler {
	return &InternalHandler{provisioningSvc: provisioningSvc, dbSvc: dbSvc}
}

// RegisterRoutes mounts internal endpoints. No auth middleware is applied —
// these are trusted service-to-service calls.
func (h *InternalHandler) RegisterRoutes(router *gin.Engine) {
	internal := router.Group("/internal/v1")
	internal.POST("/ragflow/provision-user", h.provisionUser)
	internal.POST("/database/context", h.getDatabaseContext)
}

// provisionUserRequest is the payload for creating a RAGFlow user account.
//
// Example JSON:
//
//	{
//	  "tenant_id": "tenant_acme",
//	  "user_id": "user_123",
//	  "email": "alice@acme.com",
//	  "full_name": "Alice Smith"
//	}
type provisionUserRequest struct {
	TenantID string `json:"tenant_id" binding:"required"`
	UserID   string `json:"user_id" binding:"required"`
	Email    string `json:"email" binding:"required"`
	FullName string `json:"full_name"`
}

// provisionUser creates a RAGFlow user account so the tenant can manage
// knowledge bases. Called by the auth service when a new user registers
// or when RAGFlow access is first enabled for a tenant.
//
//	POST /internal/v1/ragflow/provision-user
//
// Request body:
//
//	{
//	  "tenant_id": "tenant_acme",
//	  "user_id": "user_123",
//	  "email": "alice@acme.com",
//	  "full_name": "Alice Smith"
//	}
//
// Returns 200 with {"status": "ok"} on success.
//
// Example curl (from another service):
//
//	curl -X POST http://localhost:8097/internal/v1/ragflow/provision-user \
//	  -H "Content-Type: application/json" \
//	  -d '{"tenant_id":"tenant_acme","user_id":"user_123","email":"alice@acme.com","full_name":"Alice Smith"}'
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

// databaseContextRequest is the payload for fetching database context for LLM use.
//
// Example JSON:
//
//	{
//	  "tenant_id": "tenant_acme",
//	  "credential_id": "01J4CRED...",
//	  "question": "How many orders were placed last month?"
//	}
type databaseContextRequest struct {
	TenantID     string `json:"tenant_id" binding:"required"`
	CredentialID string `json:"credential_id" binding:"required"`
	Question     string `json:"question" binding:"required"`
}

// getDatabaseContext converts a natural language question into SQL, executes it,
// and returns the results as a formatted text string suitable for injecting into
// an LLM prompt. Used by the LLM enrichment service or database nodes to provide
// real-time data context to the agent.
//
//	POST /internal/v1/database/context
//
// Request body:
//
//	{
//	  "tenant_id": "tenant_acme",
//	  "credential_id": "01J4CRED...",
//	  "question": "How many orders were placed last month?"
//	}
//
// Returns 200 with formatted context string (max 20 rows):
//
//	{
//	  "context": "SQL: SELECT COUNT(*) FROM orders WHERE created_at > ...\nRows returned: 1 (in 12ms)\n\ncount: 347  \n"
//	}
//
// Example curl:
//
//	curl -X POST http://localhost:8097/internal/v1/database/context \
//	  -H "Content-Type: application/json" \
//	  -d '{"tenant_id":"tenant_acme","credential_id":"01J4C...","question":"How many active users?"}'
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

	// TextToSQL uses the LLM to generate SQL from the question, then executes it
	// against the tenant's database identified by credential_id.
	result, err := h.dbSvc.TextToSQL(c.Request.Context(), req.TenantID, "system", req.CredentialID, req.Question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Format the result as a human-readable string for LLM context injection.
	// Caps at 20 rows to avoid overloading the LLM's context window.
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
