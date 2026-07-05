package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

// DatabaseService provides text-to-SQL, direct query execution, and saved query
// management against tenant databases. Each database is accessed through a
// credential (type: "database") that stores encrypted connection details.
//
// Text-to-SQL pipeline:
//
//	question → GetSchema() → buildTextToSQLPrompt() → LLM → cleanSQLResponse()
//	         → ValidateReadOnly() → Query() → record history → TextToSQLResult
//
// The LLM generates a SELECT-only query. The generated SQL is validated to be
// read-only before execution (no INSERT/UPDATE/DELETE/DROP). Previously
// successful queries with positive feedback are included as few-shot examples
// to improve accuracy over time.
//
// Saved queries support parameterized templates with {{param}} placeholders:
//
//	Template: "SELECT * FROM orders WHERE status = '{{status}}' LIMIT {{limit}}"
//	Params:   {"status": "shipped", "limit": "10"}
//
// All query executions (manual, text-to-sql, saved) are recorded in the
// history table for audit and feedback-driven learning.
//
// Usage (from database_handler.go):
//
//	svc := service.NewDatabaseService(credSvc, queryRepo, historyRepo, llmProvider, "")
//	result, err := svc.TextToSQL(ctx, tenantID, userID, credentialID, "How many orders last month?")
//	// result.GeneratedSQL, result.Rows, result.RowCount, result.ExecutionMs
type DatabaseService interface {
	TestConnection(ctx context.Context, tenantID, credentialID string) error
	GetSchema(ctx context.Context, tenantID, credentialID string) ([]integration.TableSchema, error)
	ExecuteQuery(ctx context.Context, tenantID, userID, credentialID, sqlStr string) (*QueryResult, error)
	TextToSQL(ctx context.Context, tenantID, userID, credentialID, question string) (*TextToSQLResult, error)

	CreateSavedQuery(ctx context.Context, tenantID, userID string, req CreateSavedQueryRequest) (*domain.DatabaseQuery, error)
	ListSavedQueries(ctx context.Context, tenantID, credentialID string) ([]domain.DatabaseQuery, error)
	GetSavedQuery(ctx context.Context, tenantID, id string) (*domain.DatabaseQuery, error)
	UpdateSavedQuery(ctx context.Context, tenantID string, req UpdateSavedQueryRequest) error
	DeleteSavedQuery(ctx context.Context, tenantID, id string) error
	ExecuteSavedQuery(ctx context.Context, tenantID, userID, queryID string, params map[string]string) (*QueryResult, error)
	SaveGeneratedQuery(ctx context.Context, tenantID, userID, historyID, name, description string) (*domain.DatabaseQuery, error)

	ListHistory(ctx context.Context, tenantID, credentialID string, limit int) ([]domain.QueryHistory, error)
	SubmitFeedback(ctx context.Context, tenantID, userID, historyID, rating, comment string) error
	GetFeedbackStats(ctx context.Context, tenantID, credentialID string) (*domain.FeedbackStats, error)
}

// QueryResult is returned by ExecuteQuery and ExecuteSavedQuery. HistoryID
// links to the query history entry for feedback submission.
//
// Example JSON:
//
//	{
//	  "columns": ["id", "name", "status"],
//	  "rows": [{"id": 1, "name": "Order A", "status": "shipped"}],
//	  "row_count": 1,
//	  "execution_ms": 12,
//	  "history_id": "01J4HIST..."
//	}
type QueryResult struct {
	Columns     []string                 `json:"columns"`
	Rows        []map[string]interface{} `json:"rows"`
	RowCount    int                      `json:"row_count"`
	ExecutionMs int                      `json:"execution_ms"`
	HistoryID   string                   `json:"history_id"`
}

// TextToSQLResult extends QueryResult with the LLM-generated SQL. The
// HistoryID can be used with SaveGeneratedQuery to promote the generated
// query into a saved query, or with SubmitFeedback to rate accuracy.
//
// Example JSON:
//
//	{
//	  "history_id": "01J4HIST...",
//	  "generated_sql": "SELECT COUNT(*) FROM orders WHERE created_at > '2024-06-01'",
//	  "columns": ["count"],
//	  "rows": [{"count": 347}],
//	  "row_count": 1,
//	  "execution_ms": 8
//	}
type TextToSQLResult struct {
	HistoryID    string                   `json:"history_id"`
	GeneratedSQL string                   `json:"generated_sql"`
	Columns      []string                 `json:"columns"`
	Rows         []map[string]interface{} `json:"rows"`
	RowCount     int                      `json:"row_count"`
	ExecutionMs  int                      `json:"execution_ms"`
}

// CreateSavedQueryRequest is the payload for saving a reusable query template.
// The SQLTemplate can contain {{param}} placeholders that are substituted at
// execution time.
//
// Example JSON:
//
//	{
//	  "credential_id": "01J4CRED...",
//	  "name": "Orders by status",
//	  "description": "Count orders filtered by status",
//	  "sql_template": "SELECT COUNT(*) FROM orders WHERE status = '{{status}}'",
//	  "parameters": [{"name": "status", "type": "string", "default": "active"}]
//	}
type CreateSavedQueryRequest struct {
	CredentialID string          `json:"credential_id" binding:"required"`
	Name         string          `json:"name" binding:"required"`
	Description  string          `json:"description"`
	SQLTemplate  string          `json:"sql_template" binding:"required"`
	Parameters   json.RawMessage `json:"parameters"`
}

// UpdateSavedQueryRequest replaces a saved query's name, description, SQL
// template, and parameters. Unlike agent/credential updates, this is a full
// replacement (not partial) — all fields are required.
type UpdateSavedQueryRequest struct {
	ID          string          `json:"id" binding:"required"`
	Name        string          `json:"name" binding:"required"`
	Description string          `json:"description"`
	SQLTemplate string          `json:"sql_template" binding:"required"`
	Parameters  json.RawMessage `json:"parameters"`
}

// databaseService implements DatabaseService. It uses CredentialService to
// resolve encrypted database credentials at runtime and an LLM provider for
// text-to-SQL generation.
type databaseService struct {
	credSvc     CredentialService
	queryRepo   repository.DatabaseQueryRepoInterface
	historyRepo repository.QueryHistoryRepoInterface
	llmProvider provider.LLMStreamingProvider
	llmModel    string
	logger      *zap.Logger
}

// NewDatabaseService creates a database service. The LLM provider and model are
// used for text-to-SQL generation. If model is empty, defaults to Claude Sonnet.
// The LLM provider can be nil if text-to-SQL is not needed (direct query and
// saved query features still work).
//
// Example (from cmd/server/main.go):
//
//	llmProvider := provider.NewOpenAIStreamingProvider(llmAPIKey, llmBaseURL)
//	dbSvc := service.NewDatabaseService(credSvc, queryRepo, historyRepo, llmProvider, "")
func NewDatabaseService(
	credSvc CredentialService,
	queryRepo repository.DatabaseQueryRepoInterface,
	historyRepo repository.QueryHistoryRepoInterface,
	llm provider.LLMStreamingProvider,
	model string,
) DatabaseService {
	if model == "" {
		model = "claude-sonnet-4@20250514"
	}
	return &databaseService{
		credSvc:     credSvc,
		queryRepo:   queryRepo,
		historyRepo: historyRepo,
		llmProvider: llm,
		llmModel:    model,
		logger:      observability.Logger().Named("database-svc"),
	}
}

// resolveClient decrypts the database credential and creates a short-lived
// database connection. Callers must defer client.Close(). Returns an error if
// the credential is not found or is not of type "database".
func (s *databaseService) resolveClient(ctx context.Context, tenantID, credentialID string) (*integration.DatabaseClient, error) {
	cred, decrypted, err := s.credSvc.GetDecrypted(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("resolving credential: %w", err)
	}
	if cred == nil {
		return nil, fmt.Errorf("credential %s not found for tenant %s", credentialID, tenantID)
	}
	if cred.CredentialType != domain.CredTypeDatabase {
		return nil, fmt.Errorf("credential %s is not a database credential (type: %s)", credentialID, cred.CredentialType)
	}
	return integration.NewDatabaseClient(*decrypted)
}

// TestConnection resolves the database credential and pings the database to
// verify connectivity. Returns nil on success.
func (s *databaseService) TestConnection(ctx context.Context, tenantID, credentialID string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Ping(ctx)
}

// GetSchema returns the database's table and column metadata. Used by the UI
// to display schema information and by TextToSQL to provide context to the LLM.
func (s *databaseService) GetSchema(ctx context.Context, tenantID, credentialID string) ([]integration.TableSchema, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.GetSchema(ctx)
}

// ExecuteQuery runs a raw SQL query against the tenant's database. The query
// and its outcome (success/error, row count, execution time) are recorded in
// the history table with source="manual". Returns the result set with column
// names and a history ID for feedback submission.
func (s *databaseService) ExecuteQuery(ctx context.Context, tenantID, userID, credentialID, sqlStr string) (*QueryResult, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	rows, rowCount, elapsed, queryErr := client.Query(ctx, sqlStr)

	historyID := ulid.Make().String()
	status := "success"
	var errMsg string
	if queryErr != nil {
		status = "error"
		errMsg = queryErr.Error()
	}

	s.recordHistory(ctx, historyID, tenantID, credentialID, userID, "", sqlStr,
		rowCount, int(elapsed.Milliseconds()), status, errMsg, "manual", "")

	if queryErr != nil {
		return nil, queryErr
	}

	columns := extractColumns(rows)
	return &QueryResult{
		Columns:     columns,
		Rows:        rows,
		RowCount:    rowCount,
		ExecutionMs: int(elapsed.Milliseconds()),
		HistoryID:   historyID,
	}, nil
}

// TextToSQL converts a natural language question into SQL and executes it.
//
// Pipeline:
//  1. Fetch the database schema (table/column definitions)
//  2. Load up to 5 previously successful queries with positive feedback as
//     few-shot examples for the LLM
//  3. Build a prompt with schema + examples + question
//  4. Call the LLM to generate a SQL query
//  5. Clean the response (strip markdown fences, trailing semicolons)
//  6. Validate the query is read-only (SELECT only, no mutations)
//  7. Execute the query and record results in history (source="text_to_sql")
//
// Example:
//
//	result, err := svc.TextToSQL(ctx, tenantID, userID, credID, "How many active users?")
//	// result.GeneratedSQL == "SELECT COUNT(*) FROM users WHERE status = 'active'"
//	// result.Rows == [{"count": 1234}]
func (s *databaseService) TextToSQL(ctx context.Context, tenantID, userID, credentialID, question string) (*TextToSQLResult, error) {
	if s.llmProvider == nil {
		return nil, fmt.Errorf("text-to-sql requires an LLM provider; set AGENT_ENGINE_LLM_API_KEY")
	}

	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	schema, err := client.GetSchema(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting schema for text-to-sql: %w", err)
	}

	examples, _ := s.historyRepo.GetPositiveExamples(ctx, tenantID, credentialID, 5)

	prompt := buildTextToSQLPrompt(schema, examples, question)

	generatedSQL, err := s.callLLM(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM call failed: %w", err)
	}

	generatedSQL = cleanSQLResponse(generatedSQL)

	if err := integration.ValidateReadOnly(generatedSQL); err != nil {
		return nil, fmt.Errorf("generated SQL is not read-only: %w", err)
	}

	rows, rowCount, elapsed, queryErr := client.Query(ctx, generatedSQL)

	historyID := ulid.Make().String()
	status := "success"
	var errMsg string
	if queryErr != nil {
		status = "error"
		errMsg = queryErr.Error()
	}

	s.recordHistory(ctx, historyID, tenantID, credentialID, userID, question, generatedSQL,
		rowCount, int(elapsed.Milliseconds()), status, errMsg, "text_to_sql", "")

	if queryErr != nil {
		return nil, queryErr
	}

	columns := extractColumns(rows)
	return &TextToSQLResult{
		HistoryID:    historyID,
		GeneratedSQL: generatedSQL,
		Columns:      columns,
		Rows:         rows,
		RowCount:     rowCount,
		ExecutionMs:  int(elapsed.Milliseconds()),
	}, nil
}

// callLLM sends the text-to-SQL prompt to the configured LLM provider and
// collects the streamed response into a single string. Uses temperature=0
// for deterministic SQL generation.
func (s *databaseService) callLLM(ctx context.Context, prompt string) (string, error) {
	messages := []provider.LLMMessage{
		{Role: "system", Content: "You are a SQL expert. Given a database schema and a natural language question, generate a read-only SQL SELECT query. Return ONLY the raw SQL query, no markdown, no explanation, no code fences."},
		{Role: "user", Content: prompt},
	}

	ch, err := s.llmProvider.StreamCompletion(ctx, messages, nil, provider.LLMConfig{
		Model:       s.llmModel,
		Temperature: 0,
		MaxTokens:   1024,
	})
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for chunk := range ch {
		switch chunk.Type {
		case provider.LLMChunkTextDelta:
			sb.WriteString(chunk.Text)
		case provider.LLMChunkError:
			return "", chunk.Error
		}
	}
	return sb.String(), nil
}

// cleanSQLResponse strips markdown code fences (```sql ... ```) and trailing
// semicolons from the LLM's response to extract the raw SQL query.
func cleanSQLResponse(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```sql") {
		s = strings.TrimPrefix(s, "```sql")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	}
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, ";")
	return strings.TrimSpace(s)
}

// CreateSavedQuery persists a reusable query template. Parameters default to
// an empty JSON array if not provided.
func (s *databaseService) CreateSavedQuery(ctx context.Context, tenantID, userID string, req CreateSavedQueryRequest) (*domain.DatabaseQuery, error) {
	q := &domain.DatabaseQuery{
		ID:           ulid.Make().String(),
		TenantID:     tenantID,
		CredentialID: req.CredentialID,
		Name:         req.Name,
		Description:  req.Description,
		SQLTemplate:  req.SQLTemplate,
		Parameters:   req.Parameters,
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if q.Parameters == nil {
		q.Parameters = json.RawMessage("[]")
	}
	if err := s.queryRepo.Create(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

// ListSavedQueries returns all saved queries for a tenant filtered by credential.
func (s *databaseService) ListSavedQueries(ctx context.Context, tenantID, credentialID string) ([]domain.DatabaseQuery, error) {
	return s.queryRepo.List(ctx, tenantID, credentialID)
}

// GetSavedQuery retrieves a saved query by ID. Returns nil if not found.
func (s *databaseService) GetSavedQuery(ctx context.Context, tenantID, id string) (*domain.DatabaseQuery, error) {
	return s.queryRepo.GetByID(ctx, tenantID, id)
}

// UpdateSavedQuery replaces the name, description, SQL template, and parameters
// of an existing saved query. This is a full replacement, not a partial update.
func (s *databaseService) UpdateSavedQuery(ctx context.Context, tenantID string, req UpdateSavedQueryRequest) error {
	q, err := s.queryRepo.GetByID(ctx, tenantID, req.ID)
	if err != nil {
		return err
	}
	if q == nil {
		return fmt.Errorf("saved query not found")
	}
	q.Name = req.Name
	q.Description = req.Description
	q.SQLTemplate = req.SQLTemplate
	if req.Parameters != nil {
		q.Parameters = req.Parameters
	}
	return s.queryRepo.Update(ctx, q)
}

// DeleteSavedQuery removes a saved query permanently.
func (s *databaseService) DeleteSavedQuery(ctx context.Context, tenantID, id string) error {
	return s.queryRepo.Delete(ctx, tenantID, id)
}

// ExecuteSavedQuery loads a saved query template, substitutes {{param}}
// placeholders with the provided params map, and executes the resulting SQL.
// Recorded in history with source="saved_query" and the saved query ID.
//
// Example:
//
//	result, err := svc.ExecuteSavedQuery(ctx, tenantID, userID, queryID, map[string]string{
//	    "status": "shipped",
//	    "limit":  "10",
//	})
func (s *databaseService) ExecuteSavedQuery(ctx context.Context, tenantID, userID, queryID string, params map[string]string) (*QueryResult, error) {
	q, err := s.queryRepo.GetByID(ctx, tenantID, queryID)
	if err != nil {
		return nil, err
	}
	if q == nil {
		return nil, fmt.Errorf("saved query not found")
	}

	sqlStr := q.SQLTemplate
	for k, v := range params {
		sqlStr = strings.ReplaceAll(sqlStr, "{{"+k+"}}", v)
	}

	client, err := s.resolveClient(ctx, tenantID, q.CredentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	rows, rowCount, elapsed, queryErr := client.Query(ctx, sqlStr)

	historyID := ulid.Make().String()
	status := "success"
	var errMsg string
	if queryErr != nil {
		status = "error"
		errMsg = queryErr.Error()
	}

	s.recordHistory(ctx, historyID, tenantID, q.CredentialID, userID, "", sqlStr,
		rowCount, int(elapsed.Milliseconds()), status, errMsg, "saved_query", queryID)

	if queryErr != nil {
		return nil, queryErr
	}

	columns := extractColumns(rows)
	return &QueryResult{
		Columns:     columns,
		Rows:        rows,
		RowCount:    rowCount,
		ExecutionMs: int(elapsed.Milliseconds()),
		HistoryID:   historyID,
	}, nil
}

// SaveGeneratedQuery promotes a text-to-SQL result into a saved query. Looks up
// the history entry by ID and copies its GeneratedSQL into a new saved query
// template. This allows users to "save" a successful LLM-generated query for
// repeated use.
func (s *databaseService) SaveGeneratedQuery(ctx context.Context, tenantID, userID, historyID, name, description string) (*domain.DatabaseQuery, error) {
	h, err := s.historyRepo.GetByID(ctx, tenantID, historyID)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, fmt.Errorf("query history entry not found")
	}

	q := &domain.DatabaseQuery{
		ID:           ulid.Make().String(),
		TenantID:     tenantID,
		CredentialID: h.CredentialID,
		Name:         name,
		Description:  description,
		SQLTemplate:  h.GeneratedSQL,
		Parameters:   json.RawMessage("[]"),
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.queryRepo.Create(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

// ListHistory returns recent query history entries for a credential, ordered by
// most recent first. The limit caps how many entries are returned.
func (s *databaseService) ListHistory(ctx context.Context, tenantID, credentialID string, limit int) ([]domain.QueryHistory, error) {
	return s.historyRepo.List(ctx, tenantID, credentialID, limit)
}

// SubmitFeedback records a user's rating on a query history entry. Rating must
// be "good" or "bad". Positive feedback ("good") causes the query to be
// included as a few-shot example in future TextToSQL prompts, improving
// accuracy over time.
func (s *databaseService) SubmitFeedback(ctx context.Context, tenantID, userID, historyID, rating, comment string) error {
	if rating != "good" && rating != "bad" {
		return fmt.Errorf("rating must be 'good' or 'bad'")
	}
	feedbackID := ulid.Make().String()
	return s.historyRepo.SetFeedback(ctx, tenantID, historyID, userID, feedbackID, rating, comment)
}

// GetFeedbackStats returns aggregate feedback metrics for a credential: total
// queries, good/bad ratings, and accuracy percentage.
func (s *databaseService) GetFeedbackStats(ctx context.Context, tenantID, credentialID string) (*domain.FeedbackStats, error) {
	return s.historyRepo.GetFeedbackStats(ctx, tenantID, credentialID)
}

// recordHistory persists a query execution record. Called by ExecuteQuery,
// TextToSQL, and ExecuteSavedQuery. Failures are logged but do not propagate —
// history recording should never block the query response.
func (s *databaseService) recordHistory(ctx context.Context, id, tenantID, credentialID, userID, naturalQuery, generatedSQL string, rowCount, executionMs int, status, errorMsg, source, savedQueryID string) {
	h := &domain.QueryHistory{
		ID:           id,
		TenantID:     tenantID,
		CredentialID: credentialID,
		UserID:       userID,
		NaturalQuery: naturalQuery,
		GeneratedSQL: generatedSQL,
		RowCount:     rowCount,
		ExecutionMs:  executionMs,
		Status:       status,
		ErrorMessage: errorMsg,
		Source:       source,
		SavedQueryID: savedQueryID,
		CreatedAt:    time.Now(),
	}
	if err := s.historyRepo.Record(ctx, h); err != nil {
		s.logger.Warn("failed to record query history", zap.Error(err))
	}
}

// extractColumns derives column names from the first row of the result set.
// Returns an empty slice if there are no rows.
func extractColumns(rows []map[string]interface{}) []string {
	if len(rows) == 0 {
		return []string{}
	}
	columns := make([]string, 0, len(rows[0]))
	for k := range rows[0] {
		columns = append(columns, k)
	}
	return columns
}

// buildTextToSQLPrompt constructs the LLM prompt with three sections:
//  1. Database schema as CREATE TABLE DDL statements
//  2. Up to 5 previously successful queries (few-shot examples from positive feedback)
//  3. The user's natural language question
//
// The prompt format is designed to produce a single raw SQL SELECT query.
func buildTextToSQLPrompt(schema []integration.TableSchema, examples []repository.PositiveExample, question string) string {
	var sb strings.Builder
	sb.WriteString("Database Schema:\n\n")
	for _, t := range schema {
		sb.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", t.Name))
		for i, c := range t.Columns {
			nullable := " NOT NULL"
			if c.Nullable {
				nullable = ""
			}
			comma := ","
			if i == len(t.Columns)-1 {
				comma = ""
			}
			sb.WriteString(fmt.Sprintf("  %s %s%s%s\n", c.Name, c.Type, nullable, comma))
		}
		sb.WriteString(");\n\n")
	}

	if len(examples) > 0 {
		sb.WriteString("Here are some previously successful queries for reference:\n\n")
		for i, ex := range examples {
			sb.WriteString(fmt.Sprintf("Example %d:\n", i+1))
			sb.WriteString(fmt.Sprintf("Question: %s\n", ex.NaturalQuery))
			sb.WriteString(fmt.Sprintf("SQL: %s\n\n", ex.GeneratedSQL))
		}
	}

	sb.WriteString(fmt.Sprintf("Question: %s\n", question))

	return sb.String()
}
