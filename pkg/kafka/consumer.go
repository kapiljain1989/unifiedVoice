package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

type ConsumerConfig struct {
	Disabled    bool          `mapstructure:"disabled"`
	Brokers     []string      `mapstructure:"brokers"`
	Topic       string        `mapstructure:"topic"`
	GroupID     string        `mapstructure:"group_id"`
	MinBytes    int           `mapstructure:"min_bytes"`
	MaxBytes    int           `mapstructure:"max_bytes"`
	MaxWait     time.Duration `mapstructure:"max_wait"`
	StartOffset int64         `mapstructure:"start_offset"`
	Concurrency int           `mapstructure:"concurrency"`
}

func (c ConsumerConfig) withDefaults() ConsumerConfig {
	if c.MinBytes == 0 {
		c.MinBytes = 1024
	}
	if c.MaxBytes == 0 {
		c.MaxBytes = 10 * 1024 * 1024
	}
	if c.MaxWait == 0 {
		c.MaxWait = 500 * time.Millisecond
	}
	if c.StartOffset == 0 {
		c.StartOffset = kafka.FirstOffset
	}
	if c.Concurrency == 0 {
		c.Concurrency = 1
	}
	return c
}

type Message struct {
	Key       string
	Value     []byte
	Topic     string
	Partition int
	Offset    int64
	Headers   map[string]string
	Timestamp time.Time
}

// MessageHandler processes a single Kafka message.
type MessageHandler func(ctx context.Context, msg Message) error

type Consumer struct {
	reader  *kafka.Reader
	handler MessageHandler
	cfg     ConsumerConfig
}

func NewConsumer(cfg ConsumerConfig, handler MessageHandler) *Consumer {
	if cfg.Disabled {
		return &Consumer{handler: handler, cfg: cfg}
	}

	cfg = cfg.withDefaults()

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     cfg.Brokers,
		Topic:       cfg.Topic,
		GroupID:     cfg.GroupID,
		MinBytes:    cfg.MinBytes,
		MaxBytes:    cfg.MaxBytes,
		MaxWait:     cfg.MaxWait,
		StartOffset: cfg.StartOffset,
	})

	return &Consumer{reader: r, handler: handler, cfg: cfg}
}

// Run starts the consumer loop. Blocks until ctx is canceled.
func (c *Consumer) Run(ctx context.Context) error {
	logger := observability.Logger().With(
		zap.String("topic", c.cfg.Topic),
		zap.String("group", c.cfg.GroupID),
	)

	if c.reader == nil {
		logger.Info("kafka consumer disabled, idling")
		<-ctx.Done()
		return nil
	}

	logger.Info("starting kafka consumer")

	for {
		raw, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				logger.Info("consumer stopped")
				return nil
			}
			logger.Error("fetching message", zap.Error(err))
			continue
		}

		msg := toMessage(raw)
		msgCtx := extractTraceContext(ctx, msg.Headers)

		if err := c.handler(msgCtx, msg); err != nil {
			logger.Error("handling message",
				zap.Error(err),
				zap.Int64("offset", msg.Offset),
				zap.Int("partition", msg.Partition),
			)
		}

		if err := c.reader.CommitMessages(ctx, raw); err != nil {
			logger.Error("committing offset", zap.Error(err))
		}
	}
}

// RunWithRetry wraps the handler with retry logic and DLQ publishing.
func (c *Consumer) RunWithRetry(ctx context.Context, maxRetries int, dlqProducer *Producer) error {
	logger := observability.Logger().With(
		zap.String("topic", c.cfg.Topic),
		zap.String("group", c.cfg.GroupID),
	)

	originalHandler := c.handler
	c.handler = func(ctx context.Context, msg Message) error {
		var lastErr error
		for attempt := 0; attempt <= maxRetries; attempt++ {
			if err := originalHandler(ctx, msg); err != nil {
				lastErr = err
				logger.Warn("handler failed, retrying",
					zap.Int("attempt", attempt+1),
					zap.Int("max_retries", maxRetries),
					zap.Error(err),
				)
				time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
				continue
			}
			return nil
		}

		if dlqProducer != nil {
			if pubErr := dlqProducer.Publish(ctx, msg.Key, msg.Value); pubErr != nil {
				logger.Error("publishing to DLQ", zap.Error(pubErr))
			}
		}
		return fmt.Errorf("max retries exceeded: %w", lastErr)
	}

	return c.Run(ctx)
}

func (c *Consumer) Close() error {
	if c.reader == nil {
		return nil
	}
	return c.reader.Close()
}

func toMessage(raw kafka.Message) Message {
	headers := make(map[string]string, len(raw.Headers))
	for _, h := range raw.Headers {
		headers[h.Key] = string(h.Value)
	}
	return Message{
		Key:       string(raw.Key),
		Value:     raw.Value,
		Topic:     raw.Topic,
		Partition: raw.Partition,
		Offset:    raw.Offset,
		Headers:   headers,
		Timestamp: raw.Time,
	}
}

func extractTraceContext(ctx context.Context, headers map[string]string) context.Context {
	carrier := propagation.MapCarrier(headers)
	return otel.GetTextMapPropagator().Extract(ctx, carrier)
}
