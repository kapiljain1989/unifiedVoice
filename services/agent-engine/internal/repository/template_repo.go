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

// PostgresTemplateRepo implements TemplateRepo using PostgreSQL (pgxpool).
// It provides read-only access to pre-built agent templates that serve as starter
// configurations for new agents. Templates are system-wide and shared across tenants.
// Table: agent_templates (template_id ULID PRIMARY KEY, tenant-agnostic).
type PostgresTemplateRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresTemplateRepo creates a new PostgreSQL-backed template repository.
// Example usage in cmd/server/main.go:
//
//	pool, _ := pgxpool.New(ctx, dbURL)
//	templateRepo := repository.NewPostgresTemplateRepo(pool)
func NewPostgresTemplateRepo(pool *pgxpool.Pool) *PostgresTemplateRepo {
	return &PostgresTemplateRepo{pool: pool}
}

// ListActive retrieves all active agent templates sorted by sort_order ascending, then name.
// Returns empty slice if no active templates exist.
// Deserializes GraphData from JSONB.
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

// GetByID retrieves a template by ID (without checking is_active status).
// Returns nil (no error) if the template does not exist.
// Deserializes GraphData from JSONB.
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
