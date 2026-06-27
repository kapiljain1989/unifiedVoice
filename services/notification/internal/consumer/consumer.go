package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/notification/internal/service"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type Config struct {
	Brokers        []string `mapstructure:"brokers"`
	LifecycleTopic string   `mapstructure:"lifecycle_topic"`
	GroupID        string   `mapstructure:"group_id"`
}

type Consumer struct {
	reader *kafka.Consumer
	svc    service.NotificationService
	logger *zap.Logger
}

func New(cfg Config, svc service.NotificationService) *Consumer {
	logger := observability.Logger().Named("consumer")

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

	// Only process terminal statuses
	switch event.Status {
	case "completed", "failed", "cancelled":
		// Process
	default:
		// Ignore non-terminal statuses
		c.logger.Debug("ignoring non-terminal status",
			zap.String("job_id", event.JobId),
			zap.String("status", event.Status),
		)
		return nil
	}

	c.logger.Info("processing lifecycle event",
		zap.String("job_id", event.JobId),
		zap.String("status", event.Status),
		zap.String("tenant_id", event.TenantId),
	)

	if err := c.svc.HandleLifecycleEvent(ctx, event.JobId, event.TenantId, event.Status, event.ErrorMessage, event.TranscriptId); err != nil {
		c.logger.Error("failed to handle lifecycle event",
			zap.String("job_id", event.JobId),
			zap.Error(err),
		)
		// Don't return error - allow consumer to continue
	}

	return nil
}
