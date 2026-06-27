package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/ingestion/internal/domain"
	"github.com/unifiedvoice/services/ingestion/internal/repository"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type Config struct {
	Brokers        []string `mapstructure:"brokers"`
	LifecycleTopic string   `mapstructure:"lifecycle_topic"`
	GroupID        string   `mapstructure:"group_id"`
}

type LifecycleConsumer struct {
	consumer *kafka.Consumer
	jobRepo  repository.JobRepository
	logger   *zap.Logger
}

func New(cfg Config, jobRepo repository.JobRepository) *LifecycleConsumer {
	lc := &LifecycleConsumer{
		jobRepo: jobRepo,
		logger:  observability.Logger().Named("lifecycle-consumer"),
	}

	lc.consumer = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LifecycleTopic,
		GroupID: cfg.GroupID,
	}, lc.handleLifecycleEvent)

	return lc
}

func (lc *LifecycleConsumer) Run(ctx context.Context) error {
	return lc.consumer.Run(ctx)
}

func (lc *LifecycleConsumer) Close() {
	lc.consumer.Close()
}

func (lc *LifecycleConsumer) handleLifecycleEvent(ctx context.Context, msg kafka.Message) error {
	var event orchestratorv1.JobLifecycleEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling JobLifecycleEvent: %w", err)
	}

	lc.logger.Info("received lifecycle event",
		zap.String("job_id", event.JobId),
		zap.String("status", event.Status),
	)

	var status domain.JobStatus
	switch event.Status {
	case "completed":
		status = domain.JobStatusCompleted
	case "failed":
		status = domain.JobStatusFailed
	case "cancelled":
		status = domain.JobStatusCancelled
	default:
		lc.logger.Warn("unknown lifecycle status", zap.String("status", event.Status))
		return nil
	}

	return lc.jobRepo.UpdateJobCompletion(ctx, event.JobId, status, event.ErrorMessage, event.TranscriptId)
}
