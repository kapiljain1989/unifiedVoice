package service

import (
	"context"

	"github.com/unifiedvoice/pkg/kafka"
	ingestionv1 "github.com/unifiedvoice/proto/gen/ingestion/v1"
)

type kafkaEventPublisher struct {
	producer *kafka.Producer
}

func NewKafkaEventPublisher(producer *kafka.Producer) EventPublisher {
	return &kafkaEventPublisher{producer: producer}
}

func (p *kafkaEventPublisher) PublishJobCreated(ctx context.Context, event *ingestionv1.JobCreatedEvent) error {
	return p.producer.PublishProto(ctx, event.JobId, event)
}
