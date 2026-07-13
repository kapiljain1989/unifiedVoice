package featureflag

import (
	"context"
	"time"

	"github.com/unifiedvoice/pkg/health"
)

type consumerManagerChecker struct {
	manager *ConsumerManager
	client  *Client
}

func ConsumerManagerChecker(manager *ConsumerManager, client *Client) health.Checker {
	return &consumerManagerChecker{manager: manager, client: client}
}

func (c *consumerManagerChecker) Check(ctx context.Context) health.Check {
	start := time.Now()
	enabled := c.client.IsEnabled(ctx)
	running := c.manager.IsRunning()
	latency := time.Since(start)

	status := health.StatusUp
	if enabled && !running {
		status = health.StatusDown
	}

	return health.Check{
		Name:    "batch_consumer",
		Status:  status,
		Latency: latency.String(),
	}
}
