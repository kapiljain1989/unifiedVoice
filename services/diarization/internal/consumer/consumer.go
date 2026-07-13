package consumer

import (
	"context"
	"fmt"
	"strconv"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/diarization/internal/service"
	diarizationv1 "github.com/unifiedvoice/proto/gen/diarization/v1"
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
	svc             service.DiarizationService
	logger          *zap.Logger
}

func New(cfg Config, svc service.DiarizationService) *Consumer {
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

	audioPath := dispatch.Params["processed_path"]
	if audioPath == "" {
		audioPath = fmt.Sprintf("%s/%s/processed.wav", dispatch.TenantId, dispatch.JobId)
	}

	audioDurationMs := int64(0)
	if val, ok := dispatch.Params["audio_duration_ms"]; ok {
		if parsed, err := strconv.ParseInt(val, 10, 64); err == nil {
			audioDurationMs = parsed
		}
	}

	expectedSpeakers := 2
	if val, ok := dispatch.Params["expected_speakers"]; ok {
		if parsed, err := strconv.Atoi(val); err == nil {
			expectedSpeakers = parsed
		}
	}

	result, err := c.svc.Diarize(ctx, dispatch.JobId, dispatch.TenantId, audioPath, audioDurationMs, expectedSpeakers)
	if err != nil {
		c.logger.Error("diarization failed",
			zap.String("job_id", dispatch.JobId),
			zap.Error(err),
		)

		failedEvent := &diarizationv1.DiarizationFailedEvent{
			JobId:        dispatch.JobId,
			TenantId:     dispatch.TenantId,
			Step:         "diarization",
			ErrorMessage: err.Error(),
			FailedAt:     timestamppb.Now(),
		}

		return c.failedWriter.PublishProto(ctx, dispatch.JobId, failedEvent)
	}

	protoSegments := make([]*diarizationv1.SpeakerSegment, 0, len(result.Segments))
	for _, seg := range result.Segments {
		protoSegments = append(protoSegments, &diarizationv1.SpeakerSegment{
			SpeakerId:  seg.SpeakerID,
			StartMs:    seg.StartMs,
			EndMs:      seg.EndMs,
			Confidence: float32(seg.Confidence),
		})
	}

	completedEvent := &diarizationv1.DiarizationCompletedEvent{
		JobId:        dispatch.JobId,
		TenantId:     dispatch.TenantId,
		SpeakerCount: int32(result.SpeakerCount),
		Segments:     protoSegments,
		ProcessingMs: result.ProcessingMs,
		CompletedAt:  timestamppb.Now(),
	}

	return c.completedWriter.PublishProto(ctx, dispatch.JobId, completedEvent)
}
