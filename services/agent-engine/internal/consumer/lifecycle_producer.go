package consumer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

type kafkaLifecycleProducer struct {
	producer *kafka.Producer
}

func NewKafkaLifecycleProducer(producer *kafka.Producer) service.LifecycleProducer {
	return &kafkaLifecycleProducer{producer: producer}
}

type lifecycleEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"`
	TenantID  string `json:"tenant_id"`
	Reason    string `json:"reason,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

func (p *kafkaLifecycleProducer) PublishSessionStarted(ctx context.Context, sessionID, agentID, tenantID string) error {
	event := lifecycleEvent{
		Type:      "session_started",
		SessionID: sessionID,
		AgentID:   agentID,
		TenantID:  tenantID,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)
	return p.producer.Publish(ctx, sessionID, data)
}

func (p *kafkaLifecycleProducer) PublishSessionEnded(ctx context.Context, sessionID, agentID, tenantID string, reason string) error {
	event := lifecycleEvent{
		Type:      "session_ended",
		SessionID: sessionID,
		AgentID:   agentID,
		TenantID:  tenantID,
		Reason:    reason,
		Timestamp: time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)
	return p.producer.Publish(ctx, sessionID, data)
}
