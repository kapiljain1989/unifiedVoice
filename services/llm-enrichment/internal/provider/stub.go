package provider

import (
	"context"
	"time"

	"github.com/unifiedvoice/services/llm-enrichment/internal/domain"
	"github.com/unifiedvoice/services/llm-enrichment/internal/service"
)

type stubProvider struct{}

func NewStubProvider() service.LLMProvider {
	return &stubProvider{}
}

func (p *stubProvider) Name() string { return "stub" }

func (p *stubProvider) Enrich(_ context.Context, text string, _ service.EnrichOptions) (*service.EnrichmentOutput, error) {
	time.Sleep(100 * time.Millisecond)

	wordCount := len([]rune(text))
	summary := "This is a stub summary of the transcript content."
	if wordCount > 200 {
		summary = "This is a stub summary. The transcript discusses several topics in detail, covering multiple speakers and key discussion points."
	}

	return &service.EnrichmentOutput{
		Summary: summary,
		Entities: []domain.Entity{
			{Text: "John Smith", Type: "person", Count: 3},
			{Text: "Acme Corp", Type: "organization", Count: 2},
			{Text: "New York", Type: "location", Count: 1},
		},
		ActionItems: []string{
			"Follow up on the project timeline",
			"Schedule a meeting for next week",
		},
		Sentiment: "neutral",
		Model:     "stub-v1",
	}, nil
}
