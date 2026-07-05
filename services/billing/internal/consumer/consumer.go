package consumer

import (
	"context"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
	"github.com/unifiedvoice/services/billing/internal/service"
)

type Config struct {
	Brokers              []string `mapstructure:"brokers"`
	LifecycleTopic       string   `mapstructure:"lifecycle_topic"`
	TTSCompletedTopic    string   `mapstructure:"tts_completed_topic"`
	AgentLifecycleTopic  string   `mapstructure:"agent_lifecycle_topic"`
	GatewayUsageTopic    string   `mapstructure:"gateway_usage_topic"`
	GroupID              string   `mapstructure:"group_id"`
}

type Consumer struct {
	lifecycleReader      *kafka.Consumer
	ttsReader            *kafka.Consumer
	agentLifecycleReader *kafka.Consumer
	gatewayUsageReader   *kafka.Consumer
	svc                  service.BillingService
	logger               *zap.Logger
}

func New(cfg Config, svc service.BillingService) *Consumer {
	logger := observability.Logger().Named("billing-consumer")

	c := &Consumer{
		svc:    svc,
		logger: logger,
	}

	c.lifecycleReader = kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.LifecycleTopic,
		GroupID: cfg.GroupID,
	}, c.handleLifecycle)

	if cfg.TTSCompletedTopic != "" {
		c.ttsReader = kafka.NewConsumer(kafka.ConsumerConfig{
			Brokers: cfg.Brokers,
			Topic:   cfg.TTSCompletedTopic,
			GroupID: cfg.GroupID + "-tts",
		}, c.handleTTSCompleted)
	}

	if cfg.AgentLifecycleTopic != "" {
		c.agentLifecycleReader = kafka.NewConsumer(kafka.ConsumerConfig{
			Brokers: cfg.Brokers,
			Topic:   cfg.AgentLifecycleTopic,
			GroupID: cfg.GroupID + "-agent",
		}, c.handleAgentLifecycle)
	}

	if cfg.GatewayUsageTopic != "" {
		c.gatewayUsageReader = kafka.NewConsumer(kafka.ConsumerConfig{
			Brokers: cfg.Brokers,
			Topic:   cfg.GatewayUsageTopic,
			GroupID: cfg.GroupID + "-gateway",
		}, c.handleGatewayUsage)
	}

	return c
}

func (c *Consumer) Run(ctx context.Context) error {
	if c.ttsReader != nil {
		go func() {
			if err := c.ttsReader.Run(ctx); err != nil {
				c.logger.Error("TTS consumer error", zap.Error(err))
			}
		}()
	}
	if c.agentLifecycleReader != nil {
		go func() {
			if err := c.agentLifecycleReader.Run(ctx); err != nil {
				c.logger.Error("agent lifecycle consumer error", zap.Error(err))
			}
		}()
	}
	if c.gatewayUsageReader != nil {
		go func() {
			if err := c.gatewayUsageReader.Run(ctx); err != nil {
				c.logger.Error("gateway usage consumer error", zap.Error(err))
			}
		}()
	}
	return c.lifecycleReader.Run(ctx)
}

func (c *Consumer) Close() {
	c.lifecycleReader.Close()
	if c.ttsReader != nil {
		c.ttsReader.Close()
	}
	if c.agentLifecycleReader != nil {
		c.agentLifecycleReader.Close()
	}
	if c.gatewayUsageReader != nil {
		c.gatewayUsageReader.Close()
	}
}

func (c *Consumer) handleLifecycle(ctx context.Context, msg kafka.Message) error {
	var event orchestratorv1.JobLifecycleEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling lifecycle event: %w", err)
	}

	if event.Status != "completed" {
		return nil
	}

	durationMs := event.TotalDurationMs
	if event.AudioDurationMs > 0 {
		durationMs = event.AudioDurationMs
	}

	c.logger.Info("recording job usage",
		zap.String("job_id", event.JobId),
		zap.String("tenant_id", event.TenantId),
		zap.Int64("duration_ms", durationMs),
		zap.Int64("audio_duration_ms", event.AudioDurationMs),
	)

	if err := c.svc.RecordJobUsage(ctx, event.JobId, event.TenantId, event.Status, durationMs); err != nil {
		c.logger.Error("failed to record job usage",
			zap.String("job_id", event.JobId),
			zap.Error(err),
		)
	}

	return nil
}

type agentLifecycleEvent struct {
	Type           string `json:"type"`
	SessionID      string `json:"session_id"`
	AgentID        string `json:"agent_id"`
	TenantID       string `json:"tenant_id"`
	Reason         string `json:"reason"`
	DurationMs     int64  `json:"duration_ms"`
	TurnCount      int    `json:"turn_count"`
	TTSCharacters  int    `json:"tts_characters"`
	TotalTasks     int    `json:"total_tasks"`
	CompletedTasks int    `json:"completed_tasks"`
	FailedTasks    int    `json:"failed_tasks"`
}

func (c *Consumer) handleAgentLifecycle(ctx context.Context, msg kafka.Message) error {
	var event agentLifecycleEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling agent lifecycle event: %w", err)
	}

	switch event.Type {
	case "session_ended":
		if event.DurationMs <= 0 {
			return nil
		}

		c.logger.Info("recording agent session usage",
			zap.String("session_id", event.SessionID),
			zap.String("tenant_id", event.TenantID),
			zap.Int64("duration_ms", event.DurationMs),
			zap.Int("tts_characters", event.TTSCharacters),
		)

		if err := c.svc.RecordAgentUsage(ctx, event.SessionID, event.TenantID, event.DurationMs, event.TTSCharacters); err != nil {
			c.logger.Error("failed to record agent usage",
				zap.String("session_id", event.SessionID),
				zap.Error(err),
			)
		}

	case "campaign_completed":
		if event.DurationMs <= 0 {
			return nil
		}

		c.logger.Info("recording campaign usage",
			zap.String("agent_id", event.AgentID),
			zap.String("tenant_id", event.TenantID),
			zap.Int("total_tasks", event.TotalTasks),
			zap.Int64("duration_ms", event.DurationMs),
		)

		if err := c.svc.RecordCampaignUsage(ctx, event.AgentID, event.TenantID, event.TotalTasks, event.DurationMs); err != nil {
			c.logger.Error("failed to record campaign usage",
				zap.String("agent_id", event.AgentID),
				zap.Error(err),
			)
		}
	}

	return nil
}

type gatewayUsageEvent struct {
	Type         string  `json:"type"`
	CallID       string  `json:"call_id"`
	TenantID     string  `json:"tenant_id"`
	DurationSec  int     `json:"duration_sec"`
	Mode         string  `json:"mode"`
	STTMinutes   float64 `json:"stt_minutes"`
	CallerNumber string  `json:"caller_number"`
}

func (c *Consumer) handleGatewayUsage(ctx context.Context, msg kafka.Message) error {
	var event gatewayUsageEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling gateway usage event: %w", err)
	}

	if event.Type != "call_completed" || event.DurationSec <= 0 {
		return nil
	}

	c.logger.Info("recording call usage",
		zap.String("call_id", event.CallID),
		zap.String("tenant_id", event.TenantID),
		zap.Int("duration_sec", event.DurationSec),
		zap.String("mode", event.Mode),
		zap.Float64("stt_minutes", event.STTMinutes),
	)

	if err := c.svc.RecordCallUsage(ctx, event.CallID, event.TenantID, event.DurationSec, event.STTMinutes); err != nil {
		c.logger.Error("failed to record call usage",
			zap.String("call_id", event.CallID),
			zap.Error(err),
		)
	}

	return nil
}

func (c *Consumer) handleTTSCompleted(ctx context.Context, msg kafka.Message) error {
	var event ttsv1.TTSCompletedEvent
	if err := proto.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("unmarshaling TTS completed event: %w", err)
	}

	characters := int(event.Characters)
	if characters <= 0 {
		return nil
	}

	id := event.RequestId
	if id == "" {
		id = event.JobId
	}

	c.logger.Info("recording TTS usage",
		zap.String("tenant_id", event.TenantId),
		zap.Int("characters", characters),
		zap.String("provider", event.Provider),
	)

	if err := c.svc.RecordTTSUsage(ctx, id, event.TenantId, characters); err != nil {
		c.logger.Error("failed to record TTS usage",
			zap.String("tenant_id", event.TenantId),
			zap.Error(err),
		)
	}

	return nil
}
