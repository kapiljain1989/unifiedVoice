package service

import (
	"context"
)

type LifecycleProducer interface {
	PublishSessionStarted(ctx context.Context, sessionID, agentID, tenantID string) error
	PublishSessionEnded(ctx context.Context, sessionID, agentID, tenantID string, reason string) error
}

type RedisCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, ttl int) error
	Del(ctx context.Context, keys ...string) error
	HSet(ctx context.Context, key string, values map[string]interface{}) error
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	RPush(ctx context.Context, key string, values ...interface{}) error
	LRange(ctx context.Context, key string, start, stop int64) ([]string, error)
	Expire(ctx context.Context, key string, seconds int) error
}
