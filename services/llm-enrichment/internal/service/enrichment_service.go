package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/llm-enrichment/internal/domain"
	"github.com/unifiedvoice/services/llm-enrichment/internal/repository"
)

type enrichmentService struct {
	providers     map[string]LLMProvider
	defaultProvider string
	repo          repository.EnrichmentRepository
	transcriptURL string
	httpClient    *http.Client
	logger        *zap.Logger
}

func NewEnrichmentService(
	providers []LLMProvider,
	defaultProvider string,
	repo repository.EnrichmentRepository,
	transcriptURL string,
) EnrichmentService {
	pm := make(map[string]LLMProvider)
	for _, p := range providers {
		pm[p.Name()] = p
	}

	if defaultProvider == "" && len(providers) > 0 {
		defaultProvider = providers[0].Name()
	}

	return &enrichmentService{
		providers:       pm,
		defaultProvider: defaultProvider,
		repo:            repo,
		transcriptURL:   transcriptURL,
		httpClient:      &http.Client{Timeout: 30 * time.Second},
		logger:          observability.Logger().Named("enrichment-service"),
	}
}

func (s *enrichmentService) Enrich(ctx context.Context, jobID, tenantID string) (*domain.EnrichmentResult, error) {
	text, err := s.fetchTranscript(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("fetching transcript: %w", err)
	}

	provider, ok := s.providers[s.defaultProvider]
	if !ok {
		return nil, fmt.Errorf("provider %q not found", s.defaultProvider)
	}

	start := time.Now()
	output, err := provider.Enrich(ctx, text, EnrichOptions{
		MaxSummaryWords:  150,
		ExtractEntities:  true,
		ExtractActions:   true,
		AnalyzeSentiment: true,
	})
	if err != nil {
		return nil, fmt.Errorf("enrichment failed: %w", err)
	}

	result := &domain.EnrichmentResult{
		JobID:        jobID,
		TenantID:     tenantID,
		Summary:      output.Summary,
		Entities:     output.Entities,
		ActionItems:  output.ActionItems,
		Sentiment:    output.Sentiment,
		Provider:     provider.Name(),
		Model:        output.Model,
		ProcessingMs: time.Since(start).Milliseconds(),
	}

	if err := s.repo.Create(ctx, result); err != nil {
		return nil, fmt.Errorf("storing enrichment result: %w", err)
	}

	s.logger.Info("enrichment completed",
		zap.String("job_id", jobID),
		zap.String("provider", provider.Name()),
		zap.Int64("processing_ms", result.ProcessingMs),
	)

	return result, nil
}

func (s *enrichmentService) GetByJobID(ctx context.Context, jobID string) (*domain.EnrichmentResult, error) {
	return s.repo.GetByJobID(ctx, jobID)
}

type transcriptResponse struct {
	Data struct {
		FullText string `json:"full_text"`
	} `json:"data"`
}

func (s *enrichmentService) fetchTranscript(ctx context.Context, jobID string) (string, error) {
	url := fmt.Sprintf("%s/internal/transcripts/job/%s/text", s.transcriptURL, jobID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("requesting transcript: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("transcript service returned %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}

	var tr transcriptResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", fmt.Errorf("parsing transcript response: %w", err)
	}

	if tr.Data.FullText == "" {
		return "", fmt.Errorf("empty transcript for job %s", jobID)
	}

	return tr.Data.FullText, nil
}
