package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/langdetect/internal/service"
	langdetectv1 "github.com/unifiedvoice/proto/gen/langdetect/v1"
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
	svc             service.LangDetectService
	logger          *zap.Logger
}

func New(cfg Config, svc service.LangDetectService) *Consumer {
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

	var audioPath, bucket string
	if p := dispatch.Params["processed_path"]; p != "" {
		audioPath = p
		bucket = "audio-processed"
	} else {
		audioPath = dispatch.Params["file_path"]
		bucket = "audio-raw"
	}

	if audioPath == "" {
		c.logger.Error("no audio path found in dispatch params",
			zap.String("job_id", dispatch.JobId),
			zap.Any("params", dispatch.Params),
		)

		failedEvent := &langdetectv1.LangDetectFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "language_detection",
			ErrorMessage: "no audio path found in dispatch params",
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	result, err := c.svc.DetectLanguage(ctx, dispatch.JobId, dispatch.TenantId, bucket, audioPath)
	if err != nil {
		c.logger.Error("language detection failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &langdetectv1.LangDetectFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "language_detection",
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	// Convert detected languages to proto format
	detectedLangs := make([]*langdetectv1.DetectedLanguage, 0, len(result.DetectedLangs))
	for _, lang := range result.DetectedLangs {
		detectedLangs = append(detectedLangs, &langdetectv1.DetectedLanguage{
			Code:       lang.Code,
			Name:       lang.Name,
			Confidence: float32(lang.Confidence),
		})
	}

	completedEvent := &langdetectv1.LangDetectCompletedEvent{
		JobId:             dispatch.JobId,
		TenantId:          dispatch.TenantId,
		DetectedLanguages: detectedLangs,
		PrimaryLanguage:   result.PrimaryLanguage,
		Confidence:        float32(result.Confidence),
		Source:            "audio",
		CompletedAt:       timestamppb.Now(),
	}

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
