package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	"github.com/unifiedvoice/services/analytics/internal/service"
)

type Config struct {
	Brokers        []string `mapstructure:"brokers"`
	LifecycleTopic string   `mapstructure:"lifecycle_topic"`
	GroupID        string   `mapstructure:"group_id"`
}

type Consumer struct {
	reader *kafka.Consumer
	svc    service.AnalyticsService
	logger *zap.Logger
}

func New(cfg Config, svc service.AnalyticsService) *Consumer {
	logger := observability.Logger().Named("analytics-consumer")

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

	switch event.Status {
	case "completed", "failed", "cancelled":
	default:
		return nil
	}

	c.logger.Info("recording pipeline event",
		zap.String("job_id", event.JobId),
		zap.String("tenant_id", event.TenantId),
		zap.String("status", event.Status),
	)

	if err := c.svc.RecordPipelineEvent(ctx, &event); err != nil {
		c.logger.Error("failed to record pipeline event",
			zap.String("job_id", event.JobId),
			zap.Error(err),
		)
	}

	return nil
}
