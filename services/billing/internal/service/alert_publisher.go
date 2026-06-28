package service

import (
	"context"
	"encoding/json"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/services/billing/internal/domain"
)

type AlertPublisher interface {
	PublishQuotaAlert(ctx context.Context, alert *domain.QuotaAlert) error
}

type kafkaAlertPublisher struct {
	producer *kafka.Producer
}

func NewKafkaAlertPublisher(producer *kafka.Producer) AlertPublisher {
	return &kafkaAlertPublisher{producer: producer}
}

func (p *kafkaAlertPublisher) PublishQuotaAlert(ctx context.Context, alert *domain.QuotaAlert) error {
	data, err := json.Marshal(alert)
	if err != nil {
		return err
	}
	return p.producer.Publish(ctx, alert.TenantID, data)
}

type noopAlertPublisher struct{}

func NewNoopAlertPublisher() AlertPublisher {
	return &noopAlertPublisher{}
}

func (p *noopAlertPublisher) PublishQuotaAlert(_ context.Context, _ *domain.QuotaAlert) error {
	return nil
}
