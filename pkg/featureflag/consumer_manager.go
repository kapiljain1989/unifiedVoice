package featureflag

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

type ManagedConsumer interface {
	Run(ctx context.Context) error
	Close()
}

type ConsumerFactory func() ManagedConsumer

type ConsumerManager struct {
	client  *Client
	factory ConsumerFactory
	logger  *zap.Logger

	mu       sync.Mutex
	cancel   context.CancelFunc
	running  bool
	consumer ManagedConsumer
}

func NewConsumerManager(client *Client, factory ConsumerFactory, logger *zap.Logger) *ConsumerManager {
	return &ConsumerManager{
		client:  client,
		factory: factory,
		logger:  logger.Named("consumer-manager"),
	}
}

func (m *ConsumerManager) Start(ctx context.Context) error {
	enabled := m.client.IsEnabled(ctx)
	if enabled {
		m.startConsumer(ctx)
	} else {
		m.logger.Info("batch consumer disabled by feature flag")
	}

	ticker := time.NewTicker(m.client.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			m.stopConsumer()
			return nil
		case <-ticker.C:
			newState := m.client.IsEnabled(ctx)
			m.mu.Lock()
			wasRunning := m.running
			m.mu.Unlock()

			if newState && !wasRunning {
				m.logger.Info("feature flag enabled, starting consumer")
				m.startConsumer(ctx)
			} else if !newState && wasRunning {
				m.logger.Info("feature flag disabled, stopping consumer")
				m.stopConsumer()
			} else if newState && wasRunning {
				// Check if consumer exited unexpectedly — restart if needed
				m.mu.Lock()
				if m.consumer == nil && m.running {
					m.running = false
				}
				needsRestart := newState && !m.running
				m.mu.Unlock()
				if needsRestart {
					m.logger.Warn("consumer exited unexpectedly, restarting")
					m.startConsumer(ctx)
				}
			}
		}
	}
}

func (m *ConsumerManager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

func (m *ConsumerManager) startConsumer(parentCtx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return
	}

	childCtx, cancel := context.WithCancel(parentCtx)
	consumer := m.factory()

	m.consumer = consumer
	m.cancel = cancel
	m.running = true

	go func() {
		if err := consumer.Run(childCtx); err != nil {
			m.logger.Error("consumer exited with error", zap.Error(err))
		}
		m.mu.Lock()
		m.running = false
		m.consumer = nil
		m.mu.Unlock()
	}()
}

func (m *ConsumerManager) stopConsumer() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return
	}

	if m.cancel != nil {
		m.cancel()
	}
	if m.consumer != nil {
		m.consumer.Close()
	}

	m.running = false
	m.consumer = nil
	m.cancel = nil
}
