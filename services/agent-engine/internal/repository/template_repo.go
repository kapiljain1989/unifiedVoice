package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

const listActiveTemplatesSQL = `
	SELECT template_id, name, description, category, graph_data,
	       thumbnail_url, is_active, sort_order, created_at
	FROM agent_templates
	WHERE is_active = true
	ORDER BY sort_order ASC, name ASC`

const getTemplateSQL = `
	SELECT template_id, name, description, category, graph_data,
	       thumbnail_url, is_active, sort_order, created_at
	FROM agent_templates
	WHERE template_id = $1`

type PostgresTemplateRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresTemplateRepo(pool *pgxpool.Pool) *PostgresTemplateRepo {
	return &PostgresTemplateRepo{pool: pool}
}

func (r *PostgresTemplateRepo) ListActive(ctx context.Context) ([]domain.AgentTemplate, error) {
	rows, err := r.pool.Query(ctx, listActiveTemplatesSQL)
	if err != nil {
		return nil, fmt.Errorf("listing templates: %w", err)
	}
	defer rows.Close()

	var templates []domain.AgentTemplate
	for rows.Next() {
		var t domain.AgentTemplate
		var graphJSON []byte

		if err := rows.Scan(
			&t.TemplateID, &t.Name, &t.Description, &t.Category, &graphJSON,
			&t.ThumbnailURL, &t.IsActive, &t.SortOrder, &t.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning template: %w", err)
		}

		if err := json.Unmarshal(graphJSON, &t.GraphData); err != nil {
			return nil, fmt.Errorf("unmarshaling graph_data: %w", err)
		}

		templates = append(templates, t)
	}

	return templates, nil
}

func (r *PostgresTemplateRepo) GetByID(ctx context.Context, templateID string) (*domain.AgentTemplate, error) {
	var t domain.AgentTemplate
	var graphJSON []byte

	err := r.pool.QueryRow(ctx, getTemplateSQL, templateID).Scan(
		&t.TemplateID, &t.Name, &t.Description, &t.Category, &graphJSON,
		&t.ThumbnailURL, &t.IsActive, &t.SortOrder, &t.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("querying template: %w", err)
	}

	if err := json.Unmarshal(graphJSON, &t.GraphData); err != nil {
		return nil, fmt.Errorf("unmarshaling graph_data: %w", err)
	}

	return &t, nil
}
