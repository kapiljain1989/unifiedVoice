package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/translation/internal/domain"
	"github.com/unifiedvoice/services/translation/internal/repository"
)

type translationService struct {
	provider   TranslationProvider
	repository repository.TranslationRepository
	logger     *zap.Logger
}

func NewTranslationService(
	provider TranslationProvider,
	repo repository.TranslationRepository,
) TranslationService {
	return &translationService{
		provider:   provider,
		repository: repo,
		logger:     observability.Logger().Named("translation_service"),
	}
}

func (s *translationService) Translate(ctx context.Context, req *domain.TranslateRequest) ([]domain.TranslateOutput, error) {
	var outputs []domain.TranslateOutput

	for _, targetLang := range req.TargetLanguages {
		var translatedSegments []domain.TranslatedSegment

		for _, segment := range req.Segments {
			translated, err := s.provider.Translate(ctx, segment.Text, req.SourceLanguage, targetLang)
			if err != nil {
				return nil, fmt.Errorf("translating segment: %w", err)
			}

			translatedSegments = append(translatedSegments, domain.TranslatedSegment{
				Text:    translated,
				StartMs: segment.StartMs,
				EndMs:   segment.EndMs,
			})
		}

		output := domain.TranslateOutput{
			Language: targetLang,
			Segments: translatedSegments,
		}
		outputs = append(outputs, output)

		// Save to repository
		translation := &domain.Translation{
			TranslationID: uuid.New().String(),
			JobID:         req.JobID,
			TenantID:      req.TenantID,
			SourceLang:    req.SourceLanguage,
			TargetLang:    targetLang,
			Provider:      "stub",
			SegmentCount:  len(translatedSegments),
			Segments:      translatedSegments,
			CreatedAt:     time.Now(),
		}

		if err := s.repository.Create(ctx, translation); err != nil {
			s.logger.Error("failed to save translation",
				zap.String("job_id", req.JobID),
				zap.String("target_lang", targetLang),
				zap.Error(err),
			)
			return nil, fmt.Errorf("saving translation: %w", err)
		}
	}

	return outputs, nil
}
