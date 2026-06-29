package consumer

import (
	"context"
	"fmt"
	"strconv"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	"github.com/unifiedvoice/services/orchestrator/internal/service"
	diarizationv1 "github.com/unifiedvoice/proto/gen/diarization/v1"
	enrichmentv1 "github.com/unifiedvoice/proto/gen/enrichment/v1"
	eventsv1 "github.com/unifiedvoice/proto/gen/events/v1"
	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
	langdetectv1 "github.com/unifiedvoice/proto/gen/langdetect/v1"
	sttv1 "github.com/unifiedvoice/proto/gen/stt/v1"
	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
	translationv1 "github.com/unifiedvoice/proto/gen/translation/v1"
)

type Consumers struct {
	jobCreated              *kafka.Consumer
	stepDone                *kafka.Consumer
	stepFailed              *kafka.Consumer
	sttCompleted            *kafka.Consumer
	sttFailed               *kafka.Consumer
	langdetectCompleted     *kafka.Consumer
	langdetectFailed        *kafka.Consumer
	diarizationCompleted    *kafka.Consumer
	diarizationFailed       *kafka.Consumer
	translationCompleted    *kafka.Consumer
	translationFailed       *kafka.Consumer
	ttsCompleted            *kafka.Consumer
	ttsFailed               *kafka.Consumer
	llmCompleted            *kafka.Consumer
	llmFailed               *kafka.Consumer
	svc                     service.OrchestratorService
	logger                  *zap.Logger
}

type Config struct {
	Brokers                      []string `mapstructure:"brokers"`
	JobCreatedTopic              string   `mapstructure:"job_created_topic"`
	PreprocessDoneTopic          string   `mapstructure:"preprocess_done_topic"`
	PreprocessFailedTopic        string   `mapstructure:"preprocess_failed_topic"`
	STTCompletedTopic            string   `mapstructure:"stt_completed_topic"`
	STTFailedTopic               string   `mapstructure:"stt_failed_topic"`
	LangdetectCompletedTopic     string   `mapstructure:"langdetect_completed_topic"`
	LangdetectFailedTopic        string   `mapstructure:"langdetect_failed_topic"`
	DiarizationCompletedTopic    string   `mapstructure:"diarization_completed_topic"`
	DiarizationFailedTopic       string   `mapstructure:"diarization_failed_topic"`
	TranslationCompletedTopic    string   `mapstructure:"translation_completed_topic"`
	TranslationFailedTopic       string   `mapstructure:"translation_failed_topic"`
	TTSCompletedTopic            string   `mapstructure:"tts_completed_topic"`
	TTSFailedTopic               string   `mapstructure:"tts_failed_topic"`
	LLMCompletedTopic            string   `mapstructure:"llm_completed_topic"`
	LLMFailedTopic               string   `mapstructure:"llm_failed_topic"`
	GroupID                      string   `mapstructure:"group_id"`
}

func New(cfg Config, svc service.OrchestratorService) *Consumers {
	logger := observability.Logger().Named("consumers")

	c := &Consumers{
		svc:    svc,
		logger: logger,
	}

	c.jobCreated = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.JobCreatedTopic,
		GroupID: cfg.GroupID + "-job-created",
	}, c.handleJobCreated)

	c.stepDone = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.PreprocessDoneTopic,
		GroupID: cfg.GroupID + "-step-done",
	}, c.handleStepCompleted)

	c.stepFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.PreprocessFailedTopic,
		GroupID: cfg.GroupID + "-step-failed",
	}, c.handleStepFailed)

	c.sttCompleted = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.STTCompletedTopic,
		GroupID: cfg.GroupID + "-stt-completed",
	}, c.handleSTTCompleted)

	c.sttFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.STTFailedTopic,
		GroupID: cfg.GroupID + "-stt-failed",
	}, c.handleSTTFailed)

	c.langdetectCompleted = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LangdetectCompletedTopic,
		GroupID: cfg.GroupID + "-langdetect-completed",
	}, c.handleLangDetectCompleted)

	c.langdetectFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LangdetectFailedTopic,
		GroupID: cfg.GroupID + "-langdetect-failed",
	}, c.handleLangDetectFailed)

	c.diarizationCompleted = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.DiarizationCompletedTopic,
		GroupID: cfg.GroupID + "-diarization-completed",
	}, c.handleDiarizationCompleted)

	c.diarizationFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.DiarizationFailedTopic,
		GroupID: cfg.GroupID + "-diarization-failed",
	}, c.handleDiarizationFailed)

	c.translationCompleted = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.TranslationCompletedTopic,
		GroupID: cfg.GroupID + "-translation-completed",
	}, c.handleTranslationCompleted)

	c.translationFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.TranslationFailedTopic,
		GroupID: cfg.GroupID + "-translation-failed",
	}, c.handleTranslationFailed)

	c.ttsCompleted = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.TTSCompletedTopic,
		GroupID: cfg.GroupID + "-tts-completed",
	}, c.handleTTSCompleted)

	c.ttsFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.TTSFailedTopic,
		GroupID: cfg.GroupID + "-tts-failed",
	}, c.handleTTSFailed)

	c.llmCompleted = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LLMCompletedTopic,
		GroupID: cfg.GroupID + "-llm-completed",
	}, c.handleLLMCompleted)

	c.llmFailed = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LLMFailedTopic,
		GroupID: cfg.GroupID + "-llm-failed",
	}, c.handleLLMFailed)

	return c
}

func (c *Consumers) Run(ctx context.Context) error {
	errc := make(chan error, 15)

	go func() { errc <- c.jobCreated.Run(ctx) }()
	go func() { errc <- c.stepDone.Run(ctx) }()
	go func() { errc <- c.stepFailed.Run(ctx) }()
	go func() { errc <- c.sttCompleted.Run(ctx) }()
	go func() { errc <- c.sttFailed.Run(ctx) }()
	go func() { errc <- c.langdetectCompleted.Run(ctx) }()
	go func() { errc <- c.langdetectFailed.Run(ctx) }()
	go func() { errc <- c.diarizationCompleted.Run(ctx) }()
	go func() { errc <- c.diarizationFailed.Run(ctx) }()
	go func() { errc <- c.translationCompleted.Run(ctx) }()
	go func() { errc <- c.translationFailed.Run(ctx) }()
	go func() { errc <- c.ttsCompleted.Run(ctx) }()
	go func() { errc <- c.ttsFailed.Run(ctx) }()
	go func() { errc <- c.llmCompleted.Run(ctx) }()
	go func() { errc <- c.llmFailed.Run(ctx) }()

	return <-errc
}

func (c *Consumers) Close() {
	c.jobCreated.Close()
	c.stepDone.Close()
	c.stepFailed.Close()
	c.sttCompleted.Close()
	c.sttFailed.Close()
	c.langdetectCompleted.Close()
	c.langdetectFailed.Close()
	c.diarizationCompleted.Close()
	c.diarizationFailed.Close()
	c.translationCompleted.Close()
	c.translationFailed.Close()
	c.ttsCompleted.Close()
	c.ttsFailed.Close()
	c.llmCompleted.Close()
	c.llmFailed.Close()
}

func (c *Consumers) handleJobCreated(ctx context.Context, msg kafka.Message) error {
	var event ingestionv1.JobCreatedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling JobCreatedEvent: %w", err)
	}

	c.logger.Info("received job.created",
		zap.String("job_id", event.JobId),
		zap.String("tenant_id", event.TenantId),
	)

	return c.svc.HandleJobCreated(ctx, &event)
}

func (c *Consumers) handleStepCompleted(ctx context.Context, msg kafka.Message) error {
	var event eventsv1.PreprocessingCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling PreprocessingCompletedEvent: %w", err)
	}

	c.logger.Info("received step.completed",
		zap.String("job_id", event.JobId),
		zap.String("step", string(domain.StepPreprocessing)),
	)

	extra := map[string]string{}
	if event.ProcessedPath != "" {
		extra["processed_path"] = event.ProcessedPath
	}

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepPreprocessing, extra)
}

func (c *Consumers) handleStepFailed(ctx context.Context, msg kafka.Message) error {
	var event eventsv1.PreprocessingFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling PreprocessingFailedEvent: %w", err)
	}

	c.logger.Info("received step.failed",
		zap.String("job_id", event.JobId),
		zap.String("step", event.Step),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepName(event.Step), event.ErrorMessage)
}

func (c *Consumers) handleSTTCompleted(ctx context.Context, msg kafka.Message) error {
	var event sttv1.STTCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling STTCompletedEvent: %w", err)
	}

	c.logger.Info("received stt.completed",
		zap.String("job_id", event.JobId),
		zap.String("step", string(domain.StepSTT)),
	)

	extra := map[string]string{}
	if event.AudioDurationMs > 0 {
		extra["audio_duration_ms"] = strconv.FormatInt(event.AudioDurationMs, 10)
	}

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepSTT, extra)
}

func (c *Consumers) handleSTTFailed(ctx context.Context, msg kafka.Message) error {
	var event sttv1.STTFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling STTFailedEvent: %w", err)
	}

	c.logger.Info("received stt.failed",
		zap.String("job_id", event.JobId),
		zap.String("error", event.ErrorMessage),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepSTT, event.ErrorMessage)
}

func (c *Consumers) handleLangDetectCompleted(ctx context.Context, msg kafka.Message) error {
	var event langdetectv1.LangDetectCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling LangDetectCompletedEvent: %w", err)
	}

	c.logger.Info("received langdetect.completed",
		zap.String("job_id", event.JobId),
		zap.String("language", event.PrimaryLanguage),
	)

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepLangDetect)
}

func (c *Consumers) handleLangDetectFailed(ctx context.Context, msg kafka.Message) error {
	var event langdetectv1.LangDetectFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling LangDetectFailedEvent: %w", err)
	}

	c.logger.Info("received langdetect.failed",
		zap.String("job_id", event.JobId),
		zap.String("error", event.ErrorMessage),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepLangDetect, event.ErrorMessage)
}

func (c *Consumers) handleDiarizationCompleted(ctx context.Context, msg kafka.Message) error {
	var event diarizationv1.DiarizationCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling DiarizationCompletedEvent: %w", err)
	}

	c.logger.Info("received diarization.completed",
		zap.String("job_id", event.JobId),
		zap.Int32("speakers", event.SpeakerCount),
	)

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepDiarization)
}

func (c *Consumers) handleDiarizationFailed(ctx context.Context, msg kafka.Message) error {
	var event diarizationv1.DiarizationFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling DiarizationFailedEvent: %w", err)
	}

	c.logger.Info("received diarization.failed",
		zap.String("job_id", event.JobId),
		zap.String("error", event.ErrorMessage),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepDiarization, event.ErrorMessage)
}

func (c *Consumers) handleTranslationCompleted(ctx context.Context, msg kafka.Message) error {
	var event translationv1.TranslationCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling TranslationCompletedEvent: %w", err)
	}

	c.logger.Info("received translation.completed",
		zap.String("job_id", event.JobId),
		zap.String("source_lang", event.SourceLanguage),
	)

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepTranslation)
}

func (c *Consumers) handleTranslationFailed(ctx context.Context, msg kafka.Message) error {
	var event translationv1.TranslationFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling TranslationFailedEvent: %w", err)
	}

	c.logger.Info("received translation.failed",
		zap.String("job_id", event.JobId),
		zap.String("error", event.ErrorMessage),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepTranslation, event.ErrorMessage)
}

func (c *Consumers) handleTTSCompleted(ctx context.Context, msg kafka.Message) error {
	var event ttsv1.TTSCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling TTSCompletedEvent: %w", err)
	}

	if event.JobId == "" {
		return nil
	}

	c.logger.Info("received tts.completed",
		zap.String("job_id", event.JobId),
		zap.Int64("duration_ms", event.DurationMs),
	)

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepTTS)
}

func (c *Consumers) handleTTSFailed(ctx context.Context, msg kafka.Message) error {
	var event ttsv1.TTSFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling TTSFailedEvent: %w", err)
	}

	c.logger.Info("received tts.failed",
		zap.String("job_id", event.JobId),
		zap.String("error", event.ErrorMessage),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepTTS, event.ErrorMessage)
}

func (c *Consumers) handleLLMCompleted(ctx context.Context, msg kafka.Message) error {
	var event enrichmentv1.EnrichmentCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling EnrichmentCompletedEvent: %w", err)
	}

	c.logger.Info("received llm.completed",
		zap.String("job_id", event.JobId),
		zap.String("provider", event.Provider),
	)

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepLLMEnrichment)
}

func (c *Consumers) handleLLMFailed(ctx context.Context, msg kafka.Message) error {
	var event enrichmentv1.EnrichmentFailedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling EnrichmentFailedEvent: %w", err)
	}

	c.logger.Info("received llm.failed",
		zap.String("job_id", event.JobId),
		zap.String("error", event.ErrorMessage),
	)

	return c.svc.HandleStepFailed(ctx, event.JobId, event.TenantId, domain.StepLLMEnrichment, event.ErrorMessage)
}
