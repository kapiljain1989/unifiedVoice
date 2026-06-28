package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
	"github.com/unifiedvoice/services/tts/internal/service"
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
	svc             service.TTSService
	logger          *zap.Logger
}

func New(cfg Config, svc service.TTSService) *Consumer {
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

	c.logger.Info("received TTS dispatch",
		zap.String("job_id", dispatch.JobId),
		zap.String("step", dispatch.Step),
	)

	text := dispatch.Params["text"]
	voiceID := dispatch.Params["voice_id"]
	language := dispatch.Params["language"]
	format := dispatch.Params["format"]
	provider := dispatch.Params["provider"]

	if format == "" {
		format = "mp3"
	}

	result, err := c.svc.SynthesizeForJob(ctx, dispatch.JobId, dispatch.TenantId, text, voiceID, language, format, provider)
	if err != nil {
		c.logger.Error("TTS synthesis failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &ttsv1.TTSFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "tts_synthesis",
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	completedEvent := &ttsv1.TTSCompletedEvent{
		JobId:       dispatch.JobId,
		TenantId:    dispatch.TenantId,
		DurationMs:  result.DurationMs,
		Characters:  int32(len(text)),
		Provider:    result.Provider,
		Model:       result.Model,
		Format:      result.Format,
		VoiceId:     voiceID,
		CompletedAt: timestamppb.Now(),
	}

	c.logger.Info("TTS synthesis complete, publishing event",
		zap.String("job_id", dispatch.JobId),
		zap.Int64("duration_ms", result.DurationMs),
	)

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
