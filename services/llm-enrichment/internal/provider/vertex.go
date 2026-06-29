package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"cloud.google.com/go/vertexai/genai"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/llm-enrichment/internal/domain"
	"github.com/unifiedvoice/services/llm-enrichment/internal/service"
)

type VertexConfig struct {
	ProjectID string `mapstructure:"project_id"`
	Location  string `mapstructure:"location"`
	Model     string `mapstructure:"model"`
}

type vertexProvider struct {
	projectID string
	location  string
	model     string
	logger    *zap.Logger
}

func NewVertexProvider(cfg VertexConfig) service.LLMProvider {
	if cfg.Location == "" {
		cfg.Location = "us-central1"
	}
	if cfg.Model == "" {
		cfg.Model = "gemini-2.0-flash"
	}

	return &vertexProvider{
		projectID: cfg.ProjectID,
		location:  cfg.Location,
		model:     cfg.Model,
		logger:    observability.Logger().Named("vertex-provider"),
	}
}

func (p *vertexProvider) Name() string { return "vertex" }

func (p *vertexProvider) Enrich(ctx context.Context, text string, opts service.EnrichOptions) (*service.EnrichmentOutput, error) {
	client, err := genai.NewClient(ctx, p.projectID, p.location)
	if err != nil {
		return nil, fmt.Errorf("creating vertex client: %w", err)
	}
	defer client.Close()

	model := client.GenerativeModel(p.model)
	model.SetTemperature(0.2)
	model.SetTopP(0.8)
	model.SetMaxOutputTokens(2048)

	prompt := buildEnrichmentPrompt(text, opts.MaxSummaryWords)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("generating content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from vertex AI")
	}

	var rawText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if t, ok := part.(genai.Text); ok {
			rawText += string(t)
		}
	}

	return parseEnrichmentResponse(rawText, p.model)
}

func parseEnrichmentResponse(raw, model string) (*service.EnrichmentOutput, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var result struct {
		Summary     string          `json:"summary"`
		Entities    []domain.Entity `json:"entities"`
		ActionItems []string        `json:"action_items"`
		Sentiment   string          `json:"sentiment"`
	}

	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("parsing LLM response: %w (raw: %.200s)", err, raw)
	}

	if result.Entities == nil {
		result.Entities = []domain.Entity{}
	}
	if result.ActionItems == nil {
		result.ActionItems = []string{}
	}

	return &service.EnrichmentOutput{
		Summary:     result.Summary,
		Entities:    result.Entities,
		ActionItems: result.ActionItems,
		Sentiment:   result.Sentiment,
		Model:       model,
	}, nil
}
