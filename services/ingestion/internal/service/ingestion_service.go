package service

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	apperrors "github.com/unifiedvoice/pkg/errors"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/ingestion/internal/domain"
	"github.com/unifiedvoice/services/ingestion/internal/repository"

	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
)

type FileUploader interface {
	Upload(ctx context.Context, bucket, objectPath string, data []byte, contentType string) (etag string, err error)
}

type EventPublisher interface {
	PublishJobCreated(ctx context.Context, event *ingestionv1.JobCreatedEvent) error
}

type ingestionService struct {
	jobRepo      repository.JobRepository
	uploader     FileUploader
	publisher    EventPublisher
	quotaChecker QuotaChecker
	bucket       string
}

func NewIngestionService(
	jobRepo repository.JobRepository,
	uploader FileUploader,
	publisher EventPublisher,
	bucket string,
	opts ...Option,
) IngestionService {
	svc := &ingestionService{
		jobRepo:      jobRepo,
		uploader:     uploader,
		publisher:    publisher,
		quotaChecker: NewNoopQuotaChecker(),
		bucket:       bucket,
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

type Option func(*ingestionService)

func WithQuotaChecker(qc QuotaChecker) Option {
	return func(s *ingestionService) {
		s.quotaChecker = qc
	}
}

func (s *ingestionService) UploadFile(ctx context.Context, req UploadRequest) (*UploadResponse, error) {
	logger := observability.ContextLogger(ctx)

	if !CheckQuotaFailOpen(ctx, s.quotaChecker, req.TenantID) {
		return nil, apperrors.QuotaExceeded("stt_minutes", 0)
	}

	ext := strings.ToLower(filepath.Ext(req.FileName))
	if !domain.AllowedExtensions[ext] {
		return nil, apperrors.InvalidInput(fmt.Sprintf("unsupported file extension: %s", ext))
	}

	jobID := "job_" + uuid.New().String()[:21]

	pipeline := domain.PipelineStandard
	if req.Pipeline != "" {
		pipeline = domain.PipelinePreset(req.Pipeline)
	}

	priority := domain.PriorityNormal
	if req.Priority != "" {
		priority = domain.Priority(req.Priority)
	}

	provider := "auto"
	if req.Provider != "" {
		provider = req.Provider
	}

	language := "auto"
	if req.Language != "" {
		language = req.Language
	}

	pipelineCfg := buildPipelineConfig(pipeline, req.Diarization, req.ExpectedSpeakers, req.TranslationTargets)

	objectPath := fmt.Sprintf("%s/raw/%s/%s", req.TenantID, jobID, req.FileName)

	data, err := io.ReadAll(req.File)
	if err != nil {
		return nil, apperrors.Internal("failed to read file", err)
	}

	contentType := req.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	if _, err := s.uploader.Upload(ctx, s.bucket, objectPath, data, contentType); err != nil {
		return nil, apperrors.Internal("failed to upload file", err)
	}

	logger.Info("file uploaded to storage", zap.String("job_id", jobID), zap.String("path", objectPath))

	now := time.Now()

	// Set retention days (default to 90 if not specified)
	retentionDays := req.RetentionDays
	if retentionDays <= 0 {
		retentionDays = 90
	}
	expiresAt := now.AddDate(0, 0, retentionDays)

	job := &domain.Job{
		ID:             jobID,
		TenantID:       req.TenantID,
		UserID:         req.UserID,
		Status:         domain.JobStatusQueued,
		FileName:       req.FileName,
		FilePath:       objectPath,
		FileSizeBytes:  int64(len(data)),
		Language:       language,
		Pipeline:       pipeline,
		Priority:       priority,
		Provider:       provider,
		PipelineConfig: pipelineCfg,
		CallbackURL:    req.CallbackURL,
		CustomMetadata: req.Metadata,
		RetentionDays:  retentionDays,
		ExpiresAt:      &expiresAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, apperrors.Internal("failed to create job", err)
	}

	event := &ingestionv1.JobCreatedEvent{
		JobId:    jobID,
		TenantId: req.TenantID,
		UserId:   req.UserID,
		FilePath: objectPath,
		Metadata: &ingestionv1.AudioMetadata{
			FileSizeBytes: int64(len(data)),
		},
		PipelineConfig: &ingestionv1.PipelineConfig{
			Steps:              pipelineCfg.Steps,
			Diarization:        pipelineCfg.Diarization,
			ExpectedSpeakers:   int32(pipelineCfg.ExpectedSpeakers),
			TranslationTargets: pipelineCfg.TranslationTargets,
			LlmEnrichments:     pipelineCfg.LLMEnrichments,
		},
		Priority:    string(priority),
		Provider:    provider,
		Language:    language,
		CallbackUrl:  req.CallbackURL,
		CreatedAt:    timestamppb.New(now),
		PipelineType: string(pipeline),
	}

	if err := s.publisher.PublishJobCreated(ctx, event); err != nil {
		logger.Error("failed to publish job created event", zap.String("job_id", jobID), zap.Error(err))
	}

	return &UploadResponse{
		JobID:         jobID,
		Status:        string(domain.JobStatusQueued),
		FileName:      req.FileName,
		FileSizeBytes: int64(len(data)),
		Pipeline:      string(pipeline),
		Priority:      string(priority),
		Provider:      provider,
		Language:      language,
		RetentionDays: retentionDays,
		ExpiresAt:     &expiresAt,
		CreatedAt:     now,
	}, nil
}

func (s *ingestionService) GetJob(ctx context.Context, tenantID, jobID string) (*domain.Job, error) {
	return s.jobRepo.GetByID(ctx, tenantID, jobID)
}

func (s *ingestionService) ListJobs(ctx context.Context, tenantID string, filter ListFilter) ([]domain.Job, int, error) {
	repoFilter := repository.JobFilter{
		Page:      filter.Page,
		PageSize:  filter.PageSize,
		SortBy:    filter.SortBy,
		SortOrder: filter.SortOrder,
	}

	if filter.Status != nil {
		s := domain.JobStatus(*filter.Status)
		repoFilter.Status = &s
	}
	if filter.Priority != nil {
		p := domain.Priority(*filter.Priority)
		repoFilter.Priority = &p
	}

	return s.jobRepo.ListByTenant(ctx, tenantID, repoFilter)
}

func (s *ingestionService) CancelJob(ctx context.Context, tenantID, jobID string) error {
	job, err := s.jobRepo.GetByID(ctx, tenantID, jobID)
	if err != nil {
		return apperrors.Wrap(err, "getting job")
	}

	if job.Status != domain.JobStatusQueued && job.Status != domain.JobStatusProcessing {
		return apperrors.InvalidInput(fmt.Sprintf("cannot cancel job in status: %s", job.Status))
	}

	return s.jobRepo.UpdateStatus(ctx, jobID, domain.JobStatusCancelled, "cancelled by user")
}

func buildPipelineConfig(preset domain.PipelinePreset, diarization *bool, speakers *int, translations []string) domain.PipelineConfig {
	cfg := domain.PipelineConfig{}

	switch preset {
	case domain.PipelineQuick:
		cfg.Steps = []string{"preprocess", "stt"}
	case domain.PipelineFull:
		cfg.Steps = []string{"preprocess", "langdetect", "stt", "diarize", "translate", "llm"}
		cfg.Diarization = true
	default:
		cfg.Steps = []string{"preprocess", "langdetect", "stt", "diarize", "llm"}
		cfg.Diarization = true
	}

	if diarization != nil {
		cfg.Diarization = *diarization
		if !*diarization {
			var filtered []string
			for _, step := range cfg.Steps {
				if step != "diarize" {
					filtered = append(filtered, step)
				}
			}
			cfg.Steps = filtered
		}
	}

	if speakers != nil {
		cfg.ExpectedSpeakers = *speakers
	}

	if len(translations) > 0 {
		cfg.TranslationTargets = translations
		hasTranslate := false
		for _, step := range cfg.Steps {
			if step == "translate" {
				hasTranslate = true
				break
			}
		}
		if !hasTranslate {
			insertIdx := len(cfg.Steps)
			for i, step := range cfg.Steps {
				if step == "llm" {
					insertIdx = i
					break
				}
			}
			cfg.Steps = append(cfg.Steps[:insertIdx+1], cfg.Steps[insertIdx:]...)
			cfg.Steps[insertIdx] = "translate"
		}
	}

	return cfg
}
