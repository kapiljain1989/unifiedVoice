package service

import (
	"context"

	"github.com/unifiedvoice/services/llm-enrichment/internal/domain"
)

type LLMProvider interface {
	Name() string
	Enrich(ctx context.Context, text string, opts EnrichOptions) (*EnrichmentOutput, error)
}

type EnrichOptions struct {
	MaxSummaryWords      int
	ExtractEntities      bool
	ExtractActions       bool
	AnalyzeSentiment     bool
	DatabaseCredentialID string
	DatabaseQuestion     string
}

type EnrichmentOutput struct {
	Summary     string
	Entities    []domain.Entity
	ActionItems []string
	Sentiment   string
	Model       string
}

type EnrichmentService interface {
	Enrich(ctx context.Context, jobID, tenantID string, opts EnrichOptions) (*domain.EnrichmentResult, error)
	GetByJobID(ctx context.Context, jobID string) (*domain.EnrichmentResult, error)
}
