package service

import (
	"context"

	"github.com/unifiedvoice/services/tts/internal/domain"
)

type TTSService interface {
	Synthesize(ctx context.Context, req SynthesizeInput) (*domain.TTSRequest, error)
	GetRequest(ctx context.Context, tenantID, requestID string) (*domain.TTSRequest, error)
	GetAudio(ctx context.Context, tenantID, requestID string) ([]byte, string, error)
	ListRequests(ctx context.Context, tenantID, userID string, limit, offset int) ([]domain.TTSRequest, int, error)
	ListVoices(ctx context.Context, provider, language, gender string) ([]domain.Voice, error)
	SynthesizeForJob(ctx context.Context, jobID, tenantID, text, voiceID, language, format, provider string) (*domain.SynthesisResult, error)
}

type SynthesizeInput struct {
	TenantID string
	UserID   string
	Text     string
	VoiceID  string
	Language string
	Format   string
	Provider string
}

type TTSProvider interface {
	Name() string
	Synthesize(ctx context.Context, text, voice, format string) (*domain.SynthesisResult, error)
	ListVoices(ctx context.Context) ([]domain.Voice, error)
}

type StorageClient interface {
	Upload(ctx context.Context, bucket, objectPath string, data []byte, contentType string) (string, error)
	GeneratePresignedURL(ctx context.Context, bucket, objectPath string) (string, error)
	Download(ctx context.Context, bucket, objectPath string) ([]byte, string, error)
}

type UsagePublisher interface {
	PublishTTSCompleted(ctx context.Context, tenantID, requestID string, characters int, provider, model, format, voiceID string, durationMs int64) error
}
