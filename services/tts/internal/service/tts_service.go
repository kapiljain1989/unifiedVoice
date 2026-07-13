package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/tts/internal/domain"
	"github.com/unifiedvoice/services/tts/internal/repository"
)

const audioBucket = "audio-processed"

type ProviderFactory func(providerName, apiKey, baseURL, model string) (TTSProvider, error)

type ttsService struct {
	providers      map[string]TTSProvider
	credResolver   *CredentialResolver
	providerFactory ProviderFactory
	ttsRepo        repository.TTSRepository
	voiceRepo      repository.VoiceRepository
	storage        StorageClient
	usage          UsagePublisher
	logger         *zap.Logger
}

func NewTTSService(
	providers []TTSProvider,
	ttsRepo repository.TTSRepository,
	voiceRepo repository.VoiceRepository,
	storage StorageClient,
	usage UsagePublisher,
) TTSService {
	pm := make(map[string]TTSProvider)
	for _, p := range providers {
		pm[p.Name()] = p
	}
	return &ttsService{
		providers: pm,
		ttsRepo:   ttsRepo,
		voiceRepo: voiceRepo,
		storage:   storage,
		usage:     usage,
		logger:    observability.Logger().Named("tts"),
	}
}

func NewTTSServiceWithCredentials(
	providers []TTSProvider,
	ttsRepo repository.TTSRepository,
	voiceRepo repository.VoiceRepository,
	storage StorageClient,
	usage UsagePublisher,
	credResolver *CredentialResolver,
	factory ProviderFactory,
) TTSService {
	pm := make(map[string]TTSProvider)
	for _, p := range providers {
		pm[p.Name()] = p
	}
	return &ttsService{
		providers:       pm,
		credResolver:    credResolver,
		providerFactory: factory,
		ttsRepo:         ttsRepo,
		voiceRepo:       voiceRepo,
		storage:         storage,
		usage:           usage,
		logger:          observability.Logger().Named("tts"),
	}
}

func (s *ttsService) Synthesize(ctx context.Context, input SynthesizeInput) (*domain.TTSRequest, error) {
	providerName := input.Provider
	if providerName == "" || providerName == "auto" {
		providerName = providerForLanguage(input.Language)
	}
	provider, err := s.resolveProviderForTenant(ctx, input.TenantID, providerName)
	if err != nil {
		fallback := fallbackProvider(providerName)
		if fallback != "" {
			s.logger.Info("primary provider not available, trying fallback",
				zap.String("primary", providerName), zap.String("fallback", fallback))
			provider, err = s.resolveProviderForTenant(ctx, input.TenantID, fallback)
		}
		if err != nil {
			return nil, err
		}
	}

	now := time.Now()
	reqID := uuid.New().String()[:26]

	ttsReq := &domain.TTSRequest{
		ID:         reqID,
		TenantID:   input.TenantID,
		UserID:     input.UserID,
		Text:       input.Text,
		VoiceID:    input.VoiceID,
		Language:   input.Language,
		Format:     input.Format,
		Provider:   provider.Name(),
		Model:      "",
		Status:     domain.StatusProcessing,
		Characters: len(input.Text),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.ttsRepo.Create(ctx, ttsReq); err != nil {
		return nil, fmt.Errorf("creating TTS request: %w", err)
	}

	result, err := provider.Synthesize(ctx, input.Text, input.VoiceID, input.Format)
	if err != nil {
		fb := fallbackProvider(provider.Name())
		if fbProvider, fbErr := s.resolveProvider(fb); fbErr == nil {
			s.logger.Info("synthesis failed, trying fallback provider",
				zap.String("failed", provider.Name()), zap.String("fallback", fb), zap.Error(err))
			result, err = fbProvider.Synthesize(ctx, input.Text, input.VoiceID, input.Format)
			if err == nil {
				provider = fbProvider
				ttsReq.Provider = provider.Name()
			}
		}
		if err != nil {
			_ = s.ttsRepo.UpdateStatus(ctx, reqID, domain.StatusFailed, map[string]interface{}{
				"error_message": err.Error(),
			})
			return nil, fmt.Errorf("synthesis failed: %w", err)
		}
	}

	filePath := fmt.Sprintf("%s/tts/%s/audio.%s", input.TenantID, reqID, result.Format)
	contentType := formatToContentType(result.Format)

	if _, err := s.storage.Upload(ctx, audioBucket, filePath, result.AudioData, contentType); err != nil {
		_ = s.ttsRepo.UpdateStatus(ctx, reqID, domain.StatusFailed, map[string]interface{}{
			"error_message": fmt.Sprintf("upload failed: %v", err),
		})
		return nil, fmt.Errorf("uploading audio: %w", err)
	}

	audioURL, err := s.storage.GeneratePresignedURL(ctx, audioBucket, filePath)
	if err != nil {
		s.logger.Warn("failed to generate presigned URL", zap.Error(err))
		audioURL = ""
	}

	_ = s.ttsRepo.UpdateStatus(ctx, reqID, domain.StatusCompleted, map[string]interface{}{
		"duration_ms": result.DurationMs,
		"file_path":   filePath,
		"audio_url":   audioURL,
	})

	ttsReq.Status = domain.StatusCompleted
	ttsReq.DurationMs = &result.DurationMs
	ttsReq.FilePath = &filePath
	ttsReq.AudioURL = &audioURL
	ttsReq.Model = result.Model

	if s.usage != nil {
		if err := s.usage.PublishTTSCompleted(ctx, input.TenantID, reqID, len(input.Text),
			result.Provider, result.Model, result.Format, input.VoiceID, result.DurationMs); err != nil {
			s.logger.Warn("failed to publish TTS usage event", zap.Error(err))
		}
	}

	return ttsReq, nil
}

func (s *ttsService) SynthesizeForJob(ctx context.Context, jobID, tenantID, text, voiceID, language, format, providerName string) (*domain.SynthesisResult, error) {
	if providerName == "" || providerName == "auto" {
		providerName = providerForLanguage(language)
	}
	provider, err := s.resolveProviderForTenant(ctx, tenantID, providerName)
	if err != nil {
		fallback := fallbackProvider(providerName)
		if fallback != "" {
			provider, err = s.resolveProviderForTenant(ctx, tenantID, fallback)
		}
		if err != nil {
			return nil, err
		}
	}

	s.logger.Info("starting TTS synthesis for job",
		zap.String("job_id", jobID),
		zap.String("provider", provider.Name()),
		zap.Int("characters", len(text)),
	)

	result, err := provider.Synthesize(ctx, text, voiceID, format)
	if err != nil {
		return nil, fmt.Errorf("synthesis failed: %w", err)
	}

	filePath := fmt.Sprintf("%s/tts/%s/audio.%s", tenantID, jobID, result.Format)
	contentType := formatToContentType(result.Format)

	if _, err := s.storage.Upload(ctx, audioBucket, filePath, result.AudioData, contentType); err != nil {
		return nil, fmt.Errorf("uploading audio: %w", err)
	}

	audioURL, _ := s.storage.GeneratePresignedURL(ctx, audioBucket, filePath)

	s.logger.Info("TTS synthesis complete",
		zap.String("job_id", jobID),
		zap.Int64("duration_ms", result.DurationMs),
		zap.Int("audio_bytes", len(result.AudioData)),
		zap.String("audio_url", audioURL),
	)

	return &domain.SynthesisResult{
		Format:     result.Format,
		DurationMs: result.DurationMs,
		Provider:   result.Provider,
		Model:      result.Model,
	}, nil
}

func (s *ttsService) GetRequest(ctx context.Context, tenantID, requestID string) (*domain.TTSRequest, error) {
	return s.ttsRepo.GetByID(ctx, tenantID, requestID)
}

func (s *ttsService) GetAudio(ctx context.Context, tenantID, requestID string) ([]byte, string, error) {
	req, err := s.ttsRepo.GetByID(ctx, tenantID, requestID)
	if err != nil {
		return nil, "", fmt.Errorf("looking up request: %w", err)
	}
	if req == nil {
		return nil, "", fmt.Errorf("request not found")
	}
	if req.Status != domain.StatusCompleted || req.FilePath == nil || *req.FilePath == "" {
		return nil, "", fmt.Errorf("audio not available")
	}

	data, contentType, err := s.storage.Download(ctx, audioBucket, *req.FilePath)
	if err != nil {
		return nil, "", fmt.Errorf("downloading audio: %w", err)
	}
	return data, contentType, nil
}

func (s *ttsService) ListRequests(ctx context.Context, tenantID, userID string, limit, offset int) ([]domain.TTSRequest, int, error) {
	return s.ttsRepo.List(ctx, tenantID, userID, limit, offset)
}

func (s *ttsService) ListVoices(ctx context.Context, provider, language, gender string) ([]domain.Voice, error) {
	return s.voiceRepo.List(ctx, provider, language, gender)
}

func (s *ttsService) resolveProvider(name string) (TTSProvider, error) {
	if name == "" {
		for _, p := range s.providers {
			return p, nil
		}
		return nil, fmt.Errorf("no TTS providers configured")
	}

	p, ok := s.providers[name]
	if ok {
		return p, nil
	}

	return nil, fmt.Errorf("unknown TTS provider: %s", name)
}

func (s *ttsService) resolveProviderForTenant(ctx context.Context, tenantID, name string) (TTSProvider, error) {
	if name != "" && name != "auto" {
		p, ok := s.providers[name]
		if ok {
			return p, nil
		}
	}

	if s.credResolver != nil && s.providerFactory != nil {
		cred, err := s.credResolver.Resolve(ctx, tenantID, "tts")
		if err == nil {
			p, err := s.providerFactory(cred.Provider, cred.APIKey, cred.BaseURL, cred.Model)
			if err == nil {
				return p, nil
			}
			s.logger.Warn("failed to create provider from credential", zap.String("provider", cred.Provider), zap.Error(err))
		}
	}

	return s.resolveProvider(name)
}

var indicLanguages = map[string]bool{
	"hi": true, "bn": true, "ta": true, "te": true, "kn": true,
	"ml": true, "mr": true, "gu": true, "pa": true, "as": true,
	"or": true, "ur": true, "ne": true, "si": true, "sa": true,
	"sd": true, "ks": true, "doi": true, "mni": true, "kok": true,
	"mai": true, "bo": true,
}

func providerForLanguage(lang string) string {
	if indicLanguages[lang] {
		return "indic-tts"
	}
	return "piper"
}

func fallbackProvider(primary string) string {
	switch primary {
	case "piper":
		return "indic-tts"
	case "indic-tts":
		return "piper"
	default:
		return ""
	}
}

func formatToContentType(format string) string {
	switch format {
	case "mp3":
		return "audio/mpeg"
	case "wav":
		return "audio/wav"
	case "opus":
		return "audio/opus"
	case "aac":
		return "audio/aac"
	case "flac":
		return "audio/flac"
	default:
		return "audio/mpeg"
	}
}
