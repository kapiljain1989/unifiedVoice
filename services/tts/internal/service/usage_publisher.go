package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
)

type kafkaUsagePublisher struct {
	producer *kafka.Producer
}

func NewKafkaUsagePublisher(brokers []string, topic string) UsagePublisher {
	return &kafkaUsagePublisher{
		producer: kafka.NewProducer(kafka.ProducerConfig{
			Brokers: brokers,
			Topic:   topic,
		}),
	}
}

func (p *kafkaUsagePublisher) PublishTTSCompleted(ctx context.Context, tenantID, requestID string, characters int, provider, model, format, voiceID string, durationMs int64) error {
	event := &ttsv1.TTSCompletedEvent{
		TenantId:    tenantID,
		RequestId:   requestID,
		Characters:  int32(characters),
		Provider:    provider,
		Model:       model,
		Format:      format,
		VoiceId:     voiceID,
		DurationMs:  durationMs,
		CompletedAt: timestamppb.Now(),
	}
	return p.producer.PublishProto(ctx, requestID, event)
}

func (p *kafkaUsagePublisher) Close() {
	p.producer.Close()
}
