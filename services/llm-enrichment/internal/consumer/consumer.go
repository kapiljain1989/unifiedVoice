package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	enrichmentv1 "github.com/unifiedvoice/proto/gen/enrichment/v1"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	"github.com/unifiedvoice/services/llm-enrichment/internal/service"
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
	svc             service.EnrichmentService
	logger          *zap.Logger
}

func New(cfg Config, svc service.EnrichmentService) *Consumer {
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

	c.logger.Info("processing llm enrichment dispatch",
		zap.String("job_id", dispatch.JobId),
		zap.String("step", dispatch.Step),
	)

	result, err := c.svc.Enrich(ctx, dispatch.JobId, dispatch.TenantId, service.EnrichOptions{
		MaxSummaryWords:  150,
		ExtractEntities:  true,
		ExtractActions:   true,
		AnalyzeSentiment: true,
	})
	if err != nil {
		c.logger.Error("enrichment failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &enrichmentv1.EnrichmentFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	protoEntities := make([]*enrichmentv1.Entity, 0, len(result.Entities))
	for _, e := range result.Entities {
		protoEntities = append(protoEntities, &enrichmentv1.Entity{
			Text:  e.Text,
			Type:  e.Type,
			Count: int32(e.Count),
		})
	}

	completedEvent := &enrichmentv1.EnrichmentCompletedEvent{
		JobId:        dispatch.JobId,
		TenantId:     dispatch.TenantId,
		Summary:      result.Summary,
		Entities:     protoEntities,
		ActionItems:  result.ActionItems,
		Sentiment:    result.Sentiment,
		Provider:     result.Provider,
		Model:        result.Model,
		ProcessingMs: result.ProcessingMs,
		CompletedAt:  timestamppb.Now(),
	}

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
