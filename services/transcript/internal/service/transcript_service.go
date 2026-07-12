package service

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/transcript/internal/domain"
	"github.com/unifiedvoice/services/transcript/internal/repository"
)

type transcriptService struct {
	repo   repository.TranscriptRepository
	logger *zap.Logger
}

func NewTranscriptService(repo repository.TranscriptRepository) TranscriptService {
	return &transcriptService{
		repo:   repo,
		logger: observability.Logger().Named("transcript"),
	}
}

func (s *transcriptService) Create(ctx context.Context, t *domain.Transcript) error {
	return s.repo.Create(ctx, t)
}

func (s *transcriptService) GetByID(ctx context.Context, tenantID, id string) (*domain.Transcript, error) {
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *transcriptService) GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.Transcript, error) {
	return s.repo.GetByJobID(ctx, tenantID, jobID)
}

func (s *transcriptService) GetTextByJobID(ctx context.Context, jobID string) (string, error) {
	return s.repo.GetTextByJobID(ctx, jobID)
}

func (s *transcriptService) Update(ctx context.Context, tenantID, id string, req UpdateRequest) (*domain.Transcript, error) {
	t, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, apperrors.Wrap(err, "fetching transcript")
	}

	if req.Status != nil {
		s := domain.TranscriptStatus(*req.Status)
		if s == domain.StatusDraft || s == domain.StatusFinalized {
			t.Status = s
		}
	}

	if req.FullText != nil {
		t.FullText = *req.FullText
		t.WordCount = len(strings.Fields(*req.FullText))
	}

	if len(req.Segments) > 0 {
		t.Segments = req.Segments
		var fullText strings.Builder
		for _, seg := range req.Segments {
			if fullText.Len() > 0 {
				fullText.WriteString(" ")
			}
			fullText.WriteString(strings.TrimSpace(seg.Text))
		}
		t.FullText = fullText.String()
		t.WordCount = len(strings.Fields(t.FullText))
	}

	if err := s.repo.Update(ctx, t); err != nil {
		return nil, apperrors.Wrap(err, "updating transcript")
	}

	return t, nil
}

func (s *transcriptService) MergeSpeakers(ctx context.Context, tenantID, jobID string, speakers []SpeakerSegment) error {
	t, err := s.repo.GetByJobID(ctx, tenantID, jobID)
	if err != nil {
		return apperrors.Wrap(err, "fetching transcript for speaker merge")
	}

	merged := 0
	for i := range t.Segments {
		seg := &t.Segments[i]
		bestSpeaker := ""
		var bestOverlap int64

		for _, sp := range speakers {
			overlapStart := seg.StartMs
			if sp.StartMs > overlapStart {
				overlapStart = sp.StartMs
			}
			overlapEnd := seg.EndMs
			if sp.EndMs < overlapEnd {
				overlapEnd = sp.EndMs
			}
			overlap := overlapEnd - overlapStart
			if overlap > bestOverlap {
				bestOverlap = overlap
				bestSpeaker = sp.SpeakerID
			}
		}

		if bestSpeaker != "" {
			seg.Speaker = bestSpeaker
			merged++
		}
	}

	if err := s.repo.Update(ctx, t); err != nil {
		return apperrors.Wrap(err, "updating transcript with speakers")
	}

	s.logger.Info("merged speakers into transcript",
		zap.String("job_id", jobID),
		zap.Int("merged_segments", merged),
		zap.Int("total_segments", len(t.Segments)),
	)
	return nil
}

func (s *transcriptService) List(ctx context.Context, tenantID string, filter ListFilter) ([]domain.Transcript, int, error) {
	repoFilter := repository.TranscriptFilter{
		Status:    filter.Status,
		Language:  filter.Language,
		Page:      filter.Page,
		PageSize:  filter.PageSize,
		SortBy:    filter.SortBy,
		SortOrder: filter.SortOrder,
	}
	return s.repo.ListByTenant(ctx, tenantID, repoFilter)
}

func (s *transcriptService) Search(ctx context.Context, tenantID string, filter SearchFilter) ([]domain.SearchResult, int, error) {
	if len(strings.TrimSpace(filter.Query)) < 2 {
		return nil, 0, apperrors.InvalidInput("search query must be at least 2 characters")
	}
	repoFilter := repository.SearchFilter{
		Query:    filter.Query,
		Language: filter.Language,
		From:     filter.From,
		To:       filter.To,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}
	return s.repo.Search(ctx, tenantID, repoFilter)
}

func (s *transcriptService) Export(ctx context.Context, tenantID, id, format string) ([]byte, string, error) {
	t, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, "", apperrors.Wrap(err, "fetching transcript")
	}

	switch format {
	case "txt":
		return []byte(t.FullText), "text/plain", nil
	case "srt":
		return exportSRT(t), "text/srt", nil
	case "vtt":
		return exportVTT(t), "text/vtt", nil
	case "json":
		return exportJSON(t), "application/json", nil
	default:
		return nil, "", apperrors.InvalidInput(fmt.Sprintf("unsupported export format: %s", format))
	}
}
