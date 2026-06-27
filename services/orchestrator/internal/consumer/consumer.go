package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	"github.com/unifiedvoice/services/orchestrator/internal/service"
	eventsv1 "github.com/unifiedvoice/proto/gen/events/v1"
	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
	sttv1 "github.com/unifiedvoice/proto/gen/stt/v1"
)

type Consumers struct {
	jobCreated     *kafka.Consumer
	stepDone       *kafka.Consumer
	stepFailed     *kafka.Consumer
	sttCompleted   *kafka.Consumer
	sttFailed      *kafka.Consumer
	svc            service.OrchestratorService
	logger         *zap.Logger
}

type Config struct {
	Brokers               []string `mapstructure:"brokers"`
	JobCreatedTopic       string   `mapstructure:"job_created_topic"`
	PreprocessDoneTopic   string   `mapstructure:"preprocess_done_topic"`
	PreprocessFailedTopic string   `mapstructure:"preprocess_failed_topic"`
	STTCompletedTopic     string   `mapstructure:"stt_completed_topic"`
	STTFailedTopic        string   `mapstructure:"stt_failed_topic"`
	GroupID               string   `mapstructure:"group_id"`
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

	return c
}

func (c *Consumers) Run(ctx context.Context) error {
	errc := make(chan error, 5)

	go func() { errc <- c.jobCreated.Run(ctx) }()
	go func() { errc <- c.stepDone.Run(ctx) }()
	go func() { errc <- c.stepFailed.Run(ctx) }()
	go func() { errc <- c.sttCompleted.Run(ctx) }()
	go func() { errc <- c.sttFailed.Run(ctx) }()

	return <-errc
}

func (c *Consumers) Close() {
	c.jobCreated.Close()
	c.stepDone.Close()
	c.stepFailed.Close()
	c.sttCompleted.Close()
	c.sttFailed.Close()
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

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepPreprocessing)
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

	return c.svc.HandleStepCompleted(ctx, event.JobId, event.TenantId, domain.StepSTT)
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
