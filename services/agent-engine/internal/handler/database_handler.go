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

// DatabaseHandler provides endpoints for querying external tenant databases
// via natural language (text-to-SQL) or raw SQL. It also manages saved queries
// (reusable parameterized SQL templates), query history, and user feedback on
// LLM-generated queries.
//
// All operations target a tenant's external database identified by a credential_id
// (a "database" type credential containing host, port, user, password, dbname).
// This is NOT the agent-engine's own database — it connects to whatever database
// the tenant has configured for their agent to query.
//
// Typical workflow:
//  1. Create a "database" credential via POST /v1/credentials
//  2. Test the connection:    POST /v1/database/test-connection
//  3. Explore the schema:     GET  /v1/database/schema?credential_id=...
//  4. Ask a question:         POST /v1/database/text-to-sql (LLM generates + executes SQL)
//  5. Save useful queries:    POST /v1/database/text-to-sql/:history_id/save
//  6. Re-execute with params: POST /v1/database/saved-queries/:id/execute
type DatabaseHandler struct {
	dbSvc service.DatabaseService
}

// NewDatabaseHandler creates a handler for database query operations.
//
// Example (from cmd/server/main.go):
//
//	dbHandler := handler.NewDatabaseHandler(dbSvc)
//	dbHandler.RegisterRoutes(router, jwtValidator)
func NewDatabaseHandler(dbSvc service.DatabaseService) *DatabaseHandler {
	return &DatabaseHandler{dbSvc: dbSvc}
}

// RegisterRoutes mounts database endpoints under /v1/database with JWT middleware.
//
// Core operations:
//
//	POST /v1/database/test-connection              — Test DB credential connectivity
//	GET  /v1/database/schema                       — Introspect DB schema (tables, columns)
//	POST /v1/database/query                        — Execute raw SQL
//	POST /v1/database/text-to-sql                  — Natural language → SQL → execute
//	POST /v1/database/text-to-sql/:history_id/save — Save a generated query for reuse
//
// Saved queries (parameterized SQL templates):
//
//	POST   /v1/database/saved-queries              — Create saved query
//	GET    /v1/database/saved-queries              — List saved queries
//	PUT    /v1/database/saved-queries/:id          — Update saved query
//	DELETE /v1/database/saved-queries/:id          — Delete saved query
//	POST   /v1/database/saved-queries/:id/execute  — Execute with parameters
//
// History & feedback:
//
//	GET  /v1/database/history                      — Query execution history
//	POST /v1/database/history/:id/feedback         — Rate a generated query
//	GET  /v1/database/stats                        — Feedback statistics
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

// extractContext pulls tenant and user IDs from the JWT-authenticated Gin context.
func (h *DatabaseHandler) extractContext(c *gin.Context) (tenantID, userID string, err error) {
	uc, ok := auth.FromGinContext(c)
	if !ok {
		return "", "", apperrors.Unauthorized("authentication required")
	}
	return uc.TenantID, uc.UserID, nil
}

// TestConnection verifies that a database credential can establish a connection
// to the tenant's external database.
//
//	POST /v1/database/test-connection
//
// Request body:
//
//	{"credential_id": "01J4CRED..."}
//
// Returns 200 with {"connected": true} on success, or an error with details.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/test-connection \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"credential_id":"01J4CRED..."}'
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

// GetSchema introspects the tenant's database and returns its structure
// (tables, columns, types). Used by the UI to display schema for query building
// and by the text-to-SQL LLM for context.
//
//	GET /v1/database/schema?credential_id=01J4CRED...
//
// Example curl:
//
//	curl "http://localhost:8097/v1/database/schema?credential_id=01J4CRED..." \
//	  -H "Authorization: Bearer $TOKEN"
//
// Example response:
//
//	{
//	  "tables": [
//	    {
//	      "name": "orders",
//	      "columns": [
//	        {"name": "id", "type": "integer"},
//	        {"name": "customer_id", "type": "integer"},
//	        {"name": "total", "type": "numeric"},
//	        {"name": "created_at", "type": "timestamp"}
//	      ]
//	    }
//	  ]
//	}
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

// ExecuteQuery runs raw SQL against the tenant's database and returns results.
// The query is recorded in history with execution metrics.
//
//	POST /v1/database/query
//
// Request body:
//
//	{
//	  "credential_id": "01J4CRED...",
//	  "sql": "SELECT id, name, total FROM orders WHERE total > 100 LIMIT 10"
//	}
//
// Returns 200 with columns, rows, row count, and execution time.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/query \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"credential_id":"01J4C...","sql":"SELECT COUNT(*) FROM orders"}'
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

// TextToSQL converts a natural language question into SQL using the LLM, then
// executes the generated query. The DB schema is automatically provided as
// context to the LLM. The result is recorded in query history.
//
//	POST /v1/database/text-to-sql
//
// Request body:
//
//	{
//	  "credential_id": "01J4CRED...",
//	  "question": "How many orders were placed last month?"
//	}
//
// Returns 200 with generated SQL, columns, rows, row count, and execution time.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/text-to-sql \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"credential_id":"01J4C...","question":"Top 5 customers by revenue"}'
//
// Example response:
//
//	{
//	  "generated_sql": "SELECT c.name, SUM(o.total) as revenue FROM customers c JOIN orders o ON c.id = o.customer_id GROUP BY c.name ORDER BY revenue DESC LIMIT 5",
//	  "columns": ["name", "revenue"],
//	  "rows": [{"name": "Acme Corp", "revenue": 50000}, ...],
//	  "row_count": 5,
//	  "execution_ms": 45,
//	  "history_id": "01J5HIST..."
//	}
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

// SaveGeneratedQuery promotes an LLM-generated query from history into a saved
// query (reusable template). The SQL and credential are copied from the history entry.
//
//	POST /v1/database/text-to-sql/:history_id/save
//
// Request body:
//
//	{
//	  "name": "Top customers by revenue",
//	  "description": "Shows top 5 customers ranked by total order value"
//	}
//
// Returns 201 with the created saved query (DatabaseQuery).
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/text-to-sql/01J5HIST.../save \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Top customers","description":"Revenue ranking"}'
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

// CreateSavedQuery manually creates a parameterized SQL template. Parameters
// use {{param_name}} placeholder syntax and are substituted at execution time.
//
//	POST /v1/database/saved-queries
//
// Request body (CreateSavedQueryRequest):
//
//	{
//	  "credential_id": "01J4CRED...",
//	  "name": "Orders by customer",
//	  "description": "Lookup orders for a specific customer",
//	  "sql": "SELECT * FROM orders WHERE customer_id = {{customer_id}} ORDER BY created_at DESC LIMIT {{limit}}"
//	}
//
// Returns 201 with the created DatabaseQuery.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/saved-queries \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"credential_id":"01J4C...","name":"Orders by customer","sql":"SELECT * FROM orders WHERE customer_id = {{customer_id}}"}'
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

// ListSavedQueries returns all saved queries for a specific database credential.
//
//	GET /v1/database/saved-queries?credential_id=01J4CRED...
//
// Example curl:
//
//	curl "http://localhost:8097/v1/database/saved-queries?credential_id=01J4CRED..." \
//	  -H "Authorization: Bearer $TOKEN"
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

// UpdateSavedQuery modifies a saved query's name, description, or SQL.
//
//	PUT /v1/database/saved-queries/:id
//
// Example curl:
//
//	curl -X PUT http://localhost:8097/v1/database/saved-queries/01J5QRY... \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"name":"Updated query name","sql":"SELECT * FROM orders LIMIT 20"}'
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

// DeleteSavedQuery removes a saved query by ID.
//
//	DELETE /v1/database/saved-queries/:id
//
// Example curl:
//
//	curl -X DELETE http://localhost:8097/v1/database/saved-queries/01J5QRY... \
//	  -H "Authorization: Bearer $TOKEN"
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

// ExecuteSavedQuery runs a saved query with parameter substitution. Parameters
// replace {{param_name}} placeholders in the saved SQL template.
//
//	POST /v1/database/saved-queries/:id/execute
//
// Request body:
//
//	{"params": {"customer_id": "42", "limit": "10"}}
//
// Returns 200 with columns, rows, row count, and execution time.
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/saved-queries/01J5QRY.../execute \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"params":{"customer_id":"42","limit":"10"}}'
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

// ListHistory returns recent query executions for a database credential,
// ordered by most recent first. Includes both manual SQL and LLM-generated queries.
//
//	GET /v1/database/history?credential_id=01J4CRED...&limit=50
//
// Query parameters:
//   - credential_id: required
//   - limit:         max results (default: 50)
//
// Example curl:
//
//	curl "http://localhost:8097/v1/database/history?credential_id=01J4CRED...&limit=20" \
//	  -H "Authorization: Bearer $TOKEN"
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

// SubmitFeedback records user feedback on an LLM-generated query. This data
// can be used to improve text-to-SQL accuracy over time.
//
//	POST /v1/database/history/:id/feedback
//
// Request body:
//
//	{
//	  "rating": "positive",
//	  "comment": "Correct query, returned expected results"
//	}
//
// Rating values: "positive", "negative"
//
// Example curl:
//
//	curl -X POST http://localhost:8097/v1/database/history/01J5HIST.../feedback \
//	  -H "Authorization: Bearer $TOKEN" \
//	  -H "Content-Type: application/json" \
//	  -d '{"rating":"positive","comment":"Perfect query"}'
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

// GetFeedbackStats returns aggregated feedback statistics for a database credential.
// Shows counts of positive/negative ratings to assess text-to-SQL quality.
//
//	GET /v1/database/stats?credential_id=01J4CRED...
//
// Example curl:
//
//	curl "http://localhost:8097/v1/database/stats?credential_id=01J4CRED..." \
//	  -H "Authorization: Bearer $TOKEN"
//
// Example response:
//
//	{
//	  "total_queries": 150,
//	  "positive_ratings": 120,
//	  "negative_ratings": 15,
//	  "unrated": 15
//	}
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
