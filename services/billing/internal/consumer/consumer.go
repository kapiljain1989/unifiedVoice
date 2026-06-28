package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/billing/internal/service"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type Config struct {
	Brokers        []string `mapstructure:"brokers"`
	LifecycleTopic string   `mapstructure:"lifecycle_topic"`
	GroupID        string   `mapstructure:"group_id"`
}

type Consumer struct {
	reader *kafka.Consumer
	svc    service.BillingService
	logger *zap.Logger
}

func New(cfg Config, svc service.BillingService) *Consumer {
	logger := observability.Logger().Named("billing-consumer")

	c := &Consumer{
		svc:    svc,
		logger: logger,
	}

	c.reader = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LifecycleTopic,
		GroupID: cfg.GroupID,
	}, c.handle)

	return c
}

func (c *Consumer) Run(ctx context.Context) error {
	return c.reader.Run(ctx)
}

func (c *Consumer) Close() {
	c.reader.Close()
}

func (c *Consumer) handle(ctx context.Context, msg kafka.Message) error {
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
