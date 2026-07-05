// Package consumer provides Kafka producers for agent-engine lifecycle events.
// These events are published to the agent.sessions.lifecycle topic and consumed
// by downstream services (billing, analytics, notification) to track session activity.
package consumer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/services/agent-engine/internal/service"
)

// kafkaLifecycleProducer publishes agent session lifecycle events to Kafka.
// It implements service.LifecycleProducer and is used by SessionManager to
// notify downstream services when sessions start or end.
//
// Usage:
//
//	producer := kafka.NewProducer(brokers, "agent.sessions.lifecycle")
//	lifecycle := consumer.NewKafkaLifecycleProducer(producer)
//	sessionManager := service.NewSessionManager(..., lifecycle)
type kafkaLifecycleProducer struct {
	producer *kafka.Producer
}

// NewKafkaLifecycleProducer creates a lifecycle producer backed by the given Kafka producer.
// The Kafka producer must be configured with the lifecycle topic (agent.sessions.lifecycle).
//
// Example:
//
//	producer := kafka.NewProducer([]string{"localhost:9094"}, "agent.sessions.lifecycle")
//	lp := consumer.NewKafkaLifecycleProducer(producer)
func NewKafkaLifecycleProducer(producer *kafka.Producer) service.LifecycleProducer {
	return &kafkaLifecycleProducer{producer: producer}
}

// lifecycleEvent is the JSON payload published to the Kafka lifecycle topic.
// The sessionID is used as the Kafka message key to ensure all events for a
// session land on the same partition (preserving ordering).
//
// Example session_started event:
//
//	{
//	  "type": "session_started",
//	  "session_id": "01J5A3B2C4D5E6F7G8H9J0K1L2",
//	  "agent_id": "01J4X9Y8Z7W6V5U4T3S2R1Q0P9",
//	  "tenant_id": "tenant_acme",
//	  "timestamp": 1720108800000
//	}
//
// Example session_ended event:
//
//	{
//	  "type": "session_ended",
//	  "session_id": "01J5A3B2C4D5E6F7G8H9J0K1L2",
//	  "agent_id": "01J4X9Y8Z7W6V5U4T3S2R1Q0P9",
//	  "tenant_id": "tenant_acme",
//	  "reason": "user_disconnect",
//	  "timestamp": 1720109100000
//	}
type lifecycleEvent struct {
	Type           string `json:"type"`
	SessionID      string `json:"session_id,omitempty"`
	AgentID        string `json:"agent_id"`
	TenantID       string `json:"tenant_id"`
	Reason         string `json:"reason,omitempty"`
	DurationMs     int64  `json:"duration_ms,omitempty"`
	TurnCount      int    `json:"turn_count,omitempty"`
	TTSCharacters  int    `json:"tts_characters,omitempty"`
	TotalTasks     int    `json:"total_tasks,omitempty"`
	CompletedTasks int    `json:"completed_tasks,omitempty"`
	FailedTasks    int    `json:"failed_tasks,omitempty"`
	Timestamp      int64  `json:"timestamp"`
}

// PublishSessionStarted emits a "session_started" event when a user connects
// to an agent via WebSocket or SIP. Downstream consumers use this to start
// billing timers and update active session counts.
//
// Example:
//
//	err := lp.PublishSessionStarted(ctx,
//	    "01J5A3B2C4D5E6F7G8H9J0K1L2",  // sessionID
//	    "01J4X9Y8Z7W6V5U4T3S2R1Q0P9",  // agentID
//	    "tenant_acme",                    // tenantID
//	)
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

// PublishSessionEnded emits a "session_ended" event when a session terminates.
// The reason field indicates why the session ended. Downstream consumers use
// this to finalize billing, record analytics, and trigger notifications.
//
// Common reason values:
//   - "user_disconnect"  — client closed the WebSocket
//   - "flow_complete"    — graph reached an outputEnd node
//   - "idle_timeout"     — no activity for session.idle_timeout_s
//   - "max_duration"     — session hit session.max_duration_s limit
//   - "error"            — session ended due to an unrecoverable error
//
// Example:
//
//	err := lp.PublishSessionEnded(ctx,
//	    "01J5A3B2C4D5E6F7G8H9J0K1L2",  // sessionID
//	    "01J4X9Y8Z7W6V5U4T3S2R1Q0P9",  // agentID
//	    "tenant_acme",                    // tenantID
//	    "user_disconnect",                // reason
//	)
func (p *kafkaLifecycleProducer) PublishSessionEnded(ctx context.Context, sessionID, agentID, tenantID string, reason string, durationMs int64, turnCount int, ttsCharacters int) error {
	event := lifecycleEvent{
		Type:          "session_ended",
		SessionID:     sessionID,
		AgentID:       agentID,
		TenantID:      tenantID,
		Reason:        reason,
		DurationMs:    durationMs,
		TurnCount:     turnCount,
		TTSCharacters: ttsCharacters,
		Timestamp:     time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)
	return p.producer.Publish(ctx, sessionID, data)
}

func (p *kafkaLifecycleProducer) PublishCampaignCompleted(ctx context.Context, agentID, tenantID string, totalTasks, completedTasks, failedTasks int, totalDurationMs int64) error {
	event := lifecycleEvent{
		Type:           "campaign_completed",
		AgentID:        agentID,
		TenantID:       tenantID,
		TotalTasks:     totalTasks,
		CompletedTasks: completedTasks,
		FailedTasks:    failedTasks,
		DurationMs:     totalDurationMs,
		Timestamp:      time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(event)
	return p.producer.Publish(ctx, agentID, data)
}
