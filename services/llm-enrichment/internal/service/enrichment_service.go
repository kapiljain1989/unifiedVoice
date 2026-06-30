package service

import (
	"bytes"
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
	providers        map[string]LLMProvider
	defaultProvider  string
	repo             repository.EnrichmentRepository
	transcriptURL    string
	agentEngineURL   string
	httpClient       *http.Client
	logger           *zap.Logger
}

func NewEnrichmentService(
	providers []LLMProvider,
	defaultProvider string,
	repo repository.EnrichmentRepository,
	transcriptURL string,
	agentEngineURL string,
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
		agentEngineURL:  agentEngineURL,
		httpClient:      &http.Client{Timeout: 30 * time.Second},
		logger:          observability.Logger().Named("enrichment-service"),
	}
}

func (s *enrichmentService) Enrich(ctx context.Context, jobID, tenantID string, opts EnrichOptions) (*domain.EnrichmentResult, error) {
	text, err := s.fetchTranscript(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("fetching transcript: %w", err)
	}

	if opts.DatabaseCredentialID != "" && opts.DatabaseQuestion != "" {
		dbCtx, err := s.fetchDatabaseContext(ctx, tenantID, opts.DatabaseCredentialID, opts.DatabaseQuestion)
		if err != nil {
			s.logger.Warn("database context fetch failed, continuing without it",
				zap.String("job_id", jobID),
				zap.Error(err),
			)
		} else if dbCtx != "" {
			text = fmt.Sprintf("=== Database Context ===\n%s\n=== End Database Context ===\n\n%s", dbCtx, text)
		}
	}

	provider, ok := s.providers[s.defaultProvider]
	if !ok {
		return nil, fmt.Errorf("provider %q not found", s.defaultProvider)
	}

	start := time.Now()
	output, err := provider.Enrich(ctx, text, opts)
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

func (s *enrichmentService) fetchDatabaseContext(ctx context.Context, tenantID, credentialID, question string) (string, error) {
	if s.agentEngineURL == "" {
		return "", fmt.Errorf("agent-engine URL not configured")
	}

	body, err := json.Marshal(map[string]string{
		"tenant_id":     tenantID,
		"credential_id": credentialID,
		"question":      question,
	})
	if err != nil {
		return "", fmt.Errorf("marshaling request: %w", err)
	}

	url := fmt.Sprintf("%s/internal/v1/database/context", s.agentEngineURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("requesting database context: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("agent-engine returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Context string `json:"context"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	return result.Context, nil
}
