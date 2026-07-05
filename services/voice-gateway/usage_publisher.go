package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

type usagePublisher struct {
	writer *kafka.Writer
	logger *slog.Logger
}

type gatewayUsageEvent struct {
	Type         string  `json:"type"`
	CallID       string  `json:"call_id"`
	TenantID     string  `json:"tenant_id"`
	DurationSec  int     `json:"duration_sec"`
	Mode         string  `json:"mode"`
	STTMinutes   float64 `json:"stt_minutes"`
	CallerNumber string  `json:"caller_number"`
	Timestamp    int64   `json:"timestamp"`
}

func newUsagePublisher() *usagePublisher {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		slog.Info("KAFKA_BROKERS not set, usage publishing disabled")
		return nil
	}

	topic := envOr("KAFKA_USAGE_TOPIC", "gateway.usage")
	brokerList := strings.Split(brokers, ",")

	w := &kafka.Writer{
		Addr:         kafka.TCP(brokerList...),
		Topic:        topic,
		BatchSize:    50,
		BatchTimeout: 100 * time.Millisecond,
		Async:        true,
		RequiredAcks: kafka.RequireOne,
	}

	slog.Info("usage publisher initialized", "brokers", brokers, "topic", topic)
	return &usagePublisher{
		writer: w,
		logger: slog.With("component", "usage_publisher"),
	}
}

func (p *usagePublisher) PublishCallUsage(callID, tenantID string, durationSec int, mode string, sttMinutes float64, callerNumber string) {
	if p == nil {
		return
	}

	event := gatewayUsageEvent{
		Type:         "call_completed",
		CallID:       callID,
		TenantID:     tenantID,
		DurationSec:  durationSec,
		Mode:         mode,
		STTMinutes:   sttMinutes,
		CallerNumber: callerNumber,
		Timestamp:    time.Now().UnixMilli(),
	}

	data, err := json.Marshal(event)
	if err != nil {
		p.logger.Error("marshal usage event", "err", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	msg := kafka.Message{
		Key:   []byte(callID),
		Value: data,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Error("publish usage event", "err", err, "call_id", callID)
	} else {
		p.logger.Info("usage event published", "call_id", callID, "mode", mode, "duration_sec", durationSec)
	}
}

func (p *usagePublisher) Close() {
	if p == nil {
		return
	}
	p.writer.Close()
}
