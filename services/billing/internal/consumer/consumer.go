package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
	"github.com/unifiedvoice/services/billing/internal/service"
)

type Config struct {
	Brokers           []string `mapstructure:"brokers"`
	LifecycleTopic    string   `mapstructure:"lifecycle_topic"`
	TTSCompletedTopic string   `mapstructure:"tts_completed_topic"`
	GroupID           string   `mapstructure:"group_id"`
}

type Consumer struct {
	lifecycleReader *kafka.Consumer
	ttsReader       *kafka.Consumer
	svc             service.BillingService
	logger          *zap.Logger
}

func New(cfg Config, svc service.BillingService) *Consumer {
	logger := observability.Logger().Named("billing-consumer")

	c := &Consumer{
		svc:    svc,
		logger: logger,
	}

	c.lifecycleReader = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LifecycleTopic,
		GroupID: cfg.GroupID,
	}, c.handleLifecycle)

	if cfg.TTSCompletedTopic != "" {
		c.ttsReader = kafka.NewConsumer(kafka.ConsumerConfig{
			Brokers: cfg.Brokers,
			Topic:   cfg.TTSCompletedTopic,
			GroupID: cfg.GroupID + "-tts",
		}, c.handleTTSCompleted)
	}

	return c
}

func (c *Consumer) Run(ctx context.Context) error {
	if c.ttsReader != nil {
		go func() {
			if err := c.ttsReader.Run(ctx); err != nil {
				c.logger.Error("TTS consumer error", zap.Error(err))
			}
		}()
	}
	return c.lifecycleReader.Run(ctx)
}

func (c *Consumer) Close() {
	c.lifecycleReader.Close()
	if c.ttsReader != nil {
		c.ttsReader.Close()
	}
}

func (c *Consumer) handleLifecycle(ctx context.Context, msg kafka.Message) error {
	var event orchestratorv1.JobLifecycleEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling lifecycle event: %w", err)
	}

	if event.Status != "completed" {
		return nil
	}

	durationMs := event.TotalDurationMs
	if event.AudioDurationMs > 0 {
		durationMs = event.AudioDurationMs
	}

	c.logger.Info("recording job usage",
		zap.String("job_id", event.JobId),
		zap.String("tenant_id", event.TenantId),
		zap.Int64("duration_ms", durationMs),
		zap.Int64("audio_duration_ms", event.AudioDurationMs),
	)

	if err := c.svc.RecordJobUsage(ctx, event.JobId, event.TenantId, event.Status, durationMs); err != nil {
		c.logger.Error("failed to record job usage",
			zap.String("job_id", event.JobId),
			zap.Error(err),
		)
	}

	return nil
}

func (c *Consumer) handleTTSCompleted(ctx context.Context, msg kafka.Message) error {
	var event ttsv1.TTSCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling TTS completed event: %w", err)
	}

	characters := int(event.Characters)
	if characters <= 0 {
		return nil
	}

	id := event.RequestId
	if id == "" {
		id = event.JobId
	}

	c.logger.Info("recording TTS usage",
		zap.String("tenant_id", event.TenantId),
		zap.Int("characters", characters),
		zap.String("provider", event.Provider),
	)

	if err := c.svc.RecordTTSUsage(ctx, id, event.TenantId, characters); err != nil {
		c.logger.Error("failed to record TTS usage",
			zap.String("tenant_id", event.TenantId),
			zap.Error(err),
		)
	}

	return nil
}
