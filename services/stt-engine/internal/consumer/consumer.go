package consumer

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/stt-engine/internal/service"
	sttv1 "github.com/unifiedvoice/proto/gen/stt/v1"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

type Config struct {
	Disabled       bool     `mapstructure:"disabled"`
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
	svc             service.STTService
	logger          *zap.Logger
}

func New(cfg Config, svc service.STTService) *Consumer {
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

	c.logger.Info("received STT dispatch",
		zap.String("job_id", dispatch.JobId),
		zap.String("step", dispatch.Step),
	)

	audioPath := dispatch.Params["processed_path"]
	if audioPath == "" {
		audioPath = fmt.Sprintf("%s/%s/processed.wav", dispatch.TenantId, dispatch.JobId)
	}
	language := dispatch.Params["language"]
	provider := dispatch.Params["provider"]

	result, err := c.svc.Transcribe(ctx, dispatch.JobId, dispatch.TenantId, audioPath, language, provider)
	if err != nil {
		c.logger.Error("transcription failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &sttv1.STTFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "stt_inference",
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	segments := make([]*sttv1.TranscriptSegment, 0, len(result.Segments))
	for _, seg := range result.Segments {
		words := make([]*sttv1.WordTimestamp, 0, len(seg.Words))
		for _, w := range seg.Words {
			words = append(words, &sttv1.WordTimestamp{
				Word:       w.Word,
				StartMs:    w.StartMs,
				EndMs:      w.EndMs,
				Confidence: w.Confidence,
			})
		}
		segments = append(segments, &sttv1.TranscriptSegment{
			Index:      int32(seg.Index),
			Text:       seg.Text,
			StartMs:    seg.StartMs,
			EndMs:      seg.EndMs,
			Confidence: seg.Confidence,
			Speaker:    seg.Speaker,
			Language:   seg.Language,
			Words:      words,
		})
	}

	completedEvent := &sttv1.STTCompletedEvent{
		JobId:                dispatch.JobId,
		TenantId:             dispatch.TenantId,
		Segments:             segments,
		Language:             result.Language,
		Provider:             result.Provider,
		Model:                result.Model,
		AudioDurationMs:      result.AudioDurationMs,
		ProcessingDurationMs: result.ProcessingDurationMs,
		CompletedAt:          timestamppb.Now(),
	}

	c.logger.Info("transcription complete, publishing event",
		zap.String("job_id", dispatch.JobId),
		zap.Int("segments", len(segments)),
	)

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
