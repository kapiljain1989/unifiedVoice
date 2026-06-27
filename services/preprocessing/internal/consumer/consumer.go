package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/preprocessing/internal/service"
	eventsv1 "github.com/unifiedvoice/proto/gen/events/v1"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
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
	svc             service.PreprocessingService
	logger          *zap.Logger
}

func New(cfg Config, svc service.PreprocessingService) *Consumer {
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

	filePath := dispatch.Params["file_path"]
	result, err := c.svc.Process(ctx, dispatch.JobId, dispatch.TenantId, filePath)
	if err != nil {
		c.logger.Error("processing failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &eventsv1.PreprocessingFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "preprocessing",
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	chunks := make([]*eventsv1.AudioChunk, 0, len(result.Chunks))
	for _, ch := range result.Chunks {
		chunks = append(chunks, &eventsv1.AudioChunk{
			Index:      int32(ch.Index),
			Path:       ch.Path,
			DurationMs: ch.DurationMs,
			StartMs:    ch.StartMs,
			EndMs:      ch.EndMs,
		})
	}

	completedEvent := &eventsv1.PreprocessingCompletedEvent{
		JobId:           dispatch.JobId,
		TenantId:        dispatch.TenantId,
		ProcessedPath:   result.ProcessedPath,
		Chunks:          chunks,
		TotalDurationMs: result.TotalDuration,
		SampleRate:      result.SampleRate,
		Channels:        result.Channels,
		Codec:           result.Codec,
		CompletedAt:     timestamppb.Now(),
	}

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
