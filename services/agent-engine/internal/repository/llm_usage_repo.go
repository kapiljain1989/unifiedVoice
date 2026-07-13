package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type LLMUsageRepo interface {
	Record(ctx context.Context, record domain.LLMUsageRecord) error
	GetTenantUsage(ctx context.Context, tenantID string, from, to time.Time) ([]domain.LLMUsageSummary, error)
}

type PostgresLLMUsageRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresLLMUsageRepo(pool *pgxpool.Pool) *PostgresLLMUsageRepo {
	return &PostgresLLMUsageRepo{pool: pool}
}

func (r *PostgresLLMUsageRepo) Record(ctx context.Context, rec domain.LLMUsageRecord) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO llm_usage (tenant_id, credential_id, scope, purpose, provider, model,
		     prompt_tokens, completion_tokens, total_tokens, latency_ms, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		rec.TenantID, rec.CredentialID, rec.Scope, rec.Purpose, rec.Provider, rec.Model,
		rec.PromptTokens, rec.CompletionTokens, rec.TotalTokens, rec.LatencyMs, rec.Status,
	)
	if err != nil {
		return fmt.Errorf("recording llm usage: %w", err)
	}
	return nil
}

func (r *PostgresLLMUsageRepo) GetTenantUsage(ctx context.Context, tenantID string, from, to time.Time) ([]domain.LLMUsageSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT purpose, provider, model, scope,
		        COUNT(*) as request_count,
		        COALESCE(SUM(total_tokens), 0) as total_tokens,
		        COALESCE(SUM(prompt_tokens), 0) as prompt_tokens,
		        COALESCE(SUM(completion_tokens), 0) as completion_tokens
		 FROM llm_usage
		 WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3
		 GROUP BY purpose, provider, model, scope
		 ORDER BY purpose, provider`, tenantID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("querying llm usage: %w", err)
	}
	defer rows.Close()

	var summaries []domain.LLMUsageSummary
	for rows.Next() {
		var s domain.LLMUsageSummary
		if err := rows.Scan(&s.Purpose, &s.Provider, &s.Model, &s.Scope,
			&s.RequestCount, &s.TotalTokens, &s.PromptTokens, &s.CompletionTokens); err != nil {
			return nil, fmt.Errorf("scanning llm usage: %w", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, nil
}
