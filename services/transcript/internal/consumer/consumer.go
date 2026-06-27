package consumer

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/transcript/internal/domain"
	"github.com/unifiedvoice/services/transcript/internal/service"
	sttv1 "github.com/unifiedvoice/proto/gen/stt/v1"
)

type Config struct {
	Brokers        []string `mapstructure:"brokers"`
	CompletedTopic string   `mapstructure:"completed_topic"`
	GroupID        string   `mapstructure:"group_id"`
}

type Consumer struct {
	reader *kafka.Consumer
	svc    service.TranscriptService
	logger *zap.Logger
}

func New(cfg Config, svc service.TranscriptService) *Consumer {
	logger := observability.Logger().Named("consumer")

	c := &Consumer{
		svc:    svc,
		logger: logger,
	}

	c.reader = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.CompletedTopic,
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
	var event sttv1.STTCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling STTCompletedEvent: %w", err)
	}

	c.logger.Info("received stt.completed",
		zap.String("job_id", event.JobId),
		zap.Int("segments", len(event.Segments)),
	)

	segments := make([]domain.Segment, 0, len(event.Segments))
	var fullText strings.Builder
	totalConfidence := 0.0

	for _, seg := range event.Segments {
		words := make([]domain.WordTimestamp, 0, len(seg.Words))
		for _, w := range seg.Words {
			words = append(words, domain.WordTimestamp{
				Word:       w.Word,
				StartMs:    w.StartMs,
				EndMs:      w.EndMs,
				Confidence: w.Confidence,
			})
		}

		segments = append(segments, domain.Segment{
			Index:      int(seg.Index),
			Text:       seg.Text,
			StartMs:    seg.StartMs,
			EndMs:      seg.EndMs,
			Confidence: seg.Confidence,
			Speaker:    seg.Speaker,
			Language:   seg.Language,
			Words:      words,
		})

		if fullText.Len() > 0 {
			fullText.WriteString(" ")
		}
		fullText.WriteString(strings.TrimSpace(seg.Text))
		totalConfidence += seg.Confidence
	}

	avgConfidence := 0.0
	if len(segments) > 0 {
		avgConfidence = totalConfidence / float64(len(segments))
	}

	text := fullText.String()
	t := &domain.Transcript{
		ID:              uuid.New().String(),
		JobID:           event.JobId,
		TenantID:        event.TenantId,
		Language:        event.Language,
		FullText:        text,
		Segments:        segments,
		Provider:        event.Provider,
		Model:           event.Model,
		AudioDurationMs: event.AudioDurationMs,
		WordCount:       len(strings.Fields(text)),
		Confidence:      avgConfidence,
		Status:          domain.StatusDraft,
	}

	if err := c.svc.Create(ctx, t); err != nil {
		return fmt.Errorf("creating transcript: %w", err)
	}

	c.logger.Info("transcript created",
		zap.String("id", t.ID),
		zap.String("job_id", event.JobId),
		zap.Int("word_count", t.WordCount),
	)

	return nil
}
