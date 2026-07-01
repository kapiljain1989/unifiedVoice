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

type QueryResult struct {
	Columns     []string                 `json:"columns"`
	Rows        []map[string]interface{} `json:"rows"`
	RowCount    int                      `json:"row_count"`
	ExecutionMs int                      `json:"execution_ms"`
	HistoryID   string                   `json:"history_id"`
}

type TextToSQLResult struct {
	HistoryID    string                   `json:"history_id"`
	GeneratedSQL string                   `json:"generated_sql"`
	Columns      []string                 `json:"columns"`
	Rows         []map[string]interface{} `json:"rows"`
	RowCount     int                      `json:"row_count"`
	ExecutionMs  int                      `json:"execution_ms"`
}

type CreateSavedQueryRequest struct {
	CredentialID string          `json:"credential_id" binding:"required"`
	Name         string          `json:"name" binding:"required"`
	Description  string          `json:"description"`
	SQLTemplate  string          `json:"sql_template" binding:"required"`
	Parameters   json.RawMessage `json:"parameters"`
}

type UpdateSavedQueryRequest struct {
	ID          string          `json:"id" binding:"required"`
	Name        string          `json:"name" binding:"required"`
	Description string          `json:"description"`
	SQLTemplate string          `json:"sql_template" binding:"required"`
	Parameters  json.RawMessage `json:"parameters"`
}

type databaseService struct {
	credSvc     CredentialService
	queryRepo   repository.DatabaseQueryRepoInterface
	historyRepo repository.QueryHistoryRepoInterface
	llmProvider provider.LLMStreamingProvider
	llmModel    string
	logger      *zap.Logger
}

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

func (s *databaseService) TestConnection(ctx context.Context, tenantID, credentialID string) error {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Ping(ctx)
}

func (s *databaseService) GetSchema(ctx context.Context, tenantID, credentialID string) ([]integration.TableSchema, error) {
	client, err := s.resolveClient(ctx, tenantID, credentialID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.GetSchema(ctx)
}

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

func (s *databaseService) ListSavedQueries(ctx context.Context, tenantID, credentialID string) ([]domain.DatabaseQuery, error) {
	return s.queryRepo.List(ctx, tenantID, credentialID)
}

func (s *databaseService) GetSavedQuery(ctx context.Context, tenantID, id string) (*domain.DatabaseQuery, error) {
	return s.queryRepo.GetByID(ctx, tenantID, id)
}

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

func (s *databaseService) DeleteSavedQuery(ctx context.Context, tenantID, id string) error {
	return s.queryRepo.Delete(ctx, tenantID, id)
}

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

func (s *databaseService) ListHistory(ctx context.Context, tenantID, credentialID string, limit int) ([]domain.QueryHistory, error) {
	return s.historyRepo.List(ctx, tenantID, credentialID, limit)
}

func (s *databaseService) SubmitFeedback(ctx context.Context, tenantID, userID, historyID, rating, comment string) error {
	if rating != "good" && rating != "bad" {
		return fmt.Errorf("rating must be 'good' or 'bad'")
	}
	feedbackID := ulid.Make().String()
	return s.historyRepo.SetFeedback(ctx, tenantID, historyID, userID, feedbackID, rating, comment)
}

func (s *databaseService) GetFeedbackStats(ctx context.Context, tenantID, credentialID string) (*domain.FeedbackStats, error) {
	return s.historyRepo.GetFeedbackStats(ctx, tenantID, credentialID)
}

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
