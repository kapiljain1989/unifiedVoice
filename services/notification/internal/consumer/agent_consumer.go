package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/notification/internal/service"
)

type AgentConsumerConfig struct {
	Brokers              []string `mapstructure:"brokers"`
	AgentLifecycleTopic  string   `mapstructure:"agent_lifecycle_topic"`
	GroupID              string   `mapstructure:"group_id"`
}

type AgentConsumer struct {
	reader *kafka.Consumer
	svc    service.NotificationService
	logger *zap.Logger
}

func NewAgentConsumer(cfg AgentConsumerConfig, svc service.NotificationService) *AgentConsumer {
	logger := observability.Logger().Named("agent-consumer")

	c := &AgentConsumer{
		svc:    svc,
		logger: logger,
	}

	c.reader = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.AgentLifecycleTopic,
		GroupID: cfg.GroupID,
	}, c.handle)

	return c
}

func (c *AgentConsumer) Run(ctx context.Context) error {
	return c.reader.Run(ctx)
}

func (c *AgentConsumer) Close() {
	c.reader.Close()
}

type agentLifecycleEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"session_id"`
	AgentID   string `json:"agent_id"`
	TenantID  string `json:"tenant_id"`
	Reason    string `json:"reason,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

func (c *AgentConsumer) handle(ctx context.Context, msg kafka.Message) error {
	var event agentLifecycleEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling agent lifecycle event: %w", err)
	}

	c.logger.Info("processing agent lifecycle event",
		zap.String("session_id", event.SessionID),
		zap.String("event_type", event.Type),
		zap.String("tenant_id", event.TenantID),
	)

	payload := map[string]string{
		"session_id": event.SessionID,
		"agent_id":   event.AgentID,
	}
	if event.Reason != "" {
		payload["reason"] = event.Reason
	}

	if err := c.svc.HandleAgentSessionEvent(ctx, event.TenantID, event.Type, payload); err != nil {
		c.logger.Error("failed to handle agent session event",
			zap.String("session_id", event.SessionID),
			zap.Error(err),
		)
	}

	return nil
}
