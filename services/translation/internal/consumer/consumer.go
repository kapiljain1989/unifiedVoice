package consumer

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/translation/internal/domain"
	"github.com/unifiedvoice/services/translation/internal/service"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	translationv1 "github.com/unifiedvoice/proto/gen/translation/v1"
)

type Config struct {
	Brokers        []string `mapstructure:"brokers"`
	DispatchTopic  string   `mapstructure:"dispatch_topic"`
	CompletedTopic string   `mapstructure:"completed_topic"`
	FailedTopic    string   `mapstructure:"failed_topic"`
	GroupID        string   `mapstructure:"group_id"`
}

type Consumer struct {
	reader          *kafka.Consumer
	completedWriter *kafka.Producer
	failedWriter    *kafka.Producer
	svc             service.TranslationService
	logger          *zap.Logger
}

func New(cfg Config, svc service.TranslationService) *Consumer {
	logger := observability.Logger().Named("consumer")

	c := &Consumer{
		svc:    svc,
		logger: logger,
		completedWriter: kafka.NewProducer(kafka.ProducerConfig{
			Brokers: cfg.Brokers,
			Topic:   cfg.CompletedTopic,
		}),
		failedWriter: kafka.NewProducer(kafka.ProducerConfig{
			Brokers: cfg.Brokers,
			Topic:   cfg.FailedTopic,
		}),
	}

	c.reader = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.DispatchTopic,
		GroupID: cfg.GroupID,
	}, c.handle)

	return c
}

func (c *Consumer) Run(ctx context.Context) error {
	return c.reader.Run(ctx)
}

func (c *Consumer) Close() {
	c.reader.Close()
	c.completedWriter.Close()
	c.failedWriter.Close()
}

func (c *Consumer) handle(ctx context.Context, msg kafka.Message) error {
	var dispatch orchestratorv1.DispatchEvent
	if err := proto.Unmarshal(msg.Value, &dispatch); err != nil {
		return fmt.Errorf("unmarshaling dispatch event: %w", err)
	}

	c.logger.Info("processing dispatch",
		zap.String("job_id", dispatch.JobId),
		zap.String("step", dispatch.Step),
	)

	// Extract translation parameters from dispatch
	sourceLanguage := dispatch.Params["language"]
	if sourceLanguage == "" {
		sourceLanguage = "auto"
	}

	targetLanguagesStr := dispatch.Params["translation_targets"]
	if targetLanguagesStr == "" {
		c.logger.Info("no translation targets specified, skipping",
			zap.String("job_id", dispatch.JobId),
		)
		completedEvent := &translationv1.TranslationCompletedEvent{
			JobId:          dispatch.JobId,
			TenantId:       dispatch.TenantId,
			SourceLanguage: sourceLanguage,
			Translations:   nil,
			Provider:       "stub",
			CompletedAt:    timestamppb.Now(),
		}
		return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
	}

	targetLanguages := strings.Split(targetLanguagesStr, ",")
	for i := range targetLanguages {
		targetLanguages[i] = strings.TrimSpace(targetLanguages[i])
	}

	// Get transcript text for translation
	transcriptText := dispatch.Params["transcript_text"]
	if transcriptText == "" {
		c.logger.Warn("no transcript text provided", zap.String("job_id", dispatch.JobId))
		return nil
	}

	// Create segments from transcript (simple approach: single segment)
	segments := []domain.SourceSegment{
		{
			Text:    transcriptText,
			StartMs: 0,
			EndMs:   0,
		},
	}

	// Build translate request
	req := &domain.TranslateRequest{
		JobID:           dispatch.JobId,
		TenantID:        dispatch.TenantId,
		SourceLanguage:  sourceLanguage,
		TargetLanguages: targetLanguages,
		Segments:        segments,
	}

	// Perform translation
	outputs, err := c.svc.Translate(ctx, req)
	if err != nil {
		c.logger.Error("translation failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &translationv1.TranslationFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "translation",
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	// Convert outputs to proto format
	translations := make([]*translationv1.TranslatedOutput, 0, len(outputs))
	for _, output := range outputs {
		segments := make([]*translationv1.TranslatedSegment, 0, len(output.Segments))
		for _, seg := range output.Segments {
			segments = append(segments, &translationv1.TranslatedSegment{
				Text:    seg.Text,
				StartMs: seg.StartMs,
				EndMs:   seg.EndMs,
			})
		}

		translations = append(translations, &translationv1.TranslatedOutput{
			Language: output.Language,
			Segments: segments,
		})
	}

	completedEvent := &translationv1.TranslationCompletedEvent{
		JobId:        dispatch.JobId,
		TenantId:     dispatch.TenantId,
		SourceLanguage: sourceLanguage,
		Translations: translations,
		Provider:     "stub",
		CompletedAt:  timestamppb.Now(),
	}

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
