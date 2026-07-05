package service

import (
	"context"
)

// LifecycleProducer publishes session lifecycle events (start/end) to a message broker.
// Implementations should handle tenant-aware event publishing for billing, analytics, and notifications.
type LifecycleProducer interface {
	// PublishSessionStarted publishes a session start event with the given session, agent, and tenant IDs.
	PublishSessionStarted(ctx context.Context, sessionID, agentID, tenantID string) error
	// PublishSessionEnded publishes a session end event with the given session, agent, tenant IDs, end reason, and usage metrics.
	PublishSessionEnded(ctx context.Context, sessionID, agentID, tenantID string, reason string, durationMs int64, turnCount int, ttsCharacters int) error
	// PublishCampaignCompleted publishes a campaign completion event for billing.
	PublishCampaignCompleted(ctx context.Context, agentID, tenantID string, totalTasks, completedTasks, failedTasks int, totalDurationMs int64) error
}

// RedisCache is a wrapper around a Redis client for session and conversation caching.
// It provides key-value storage, list operations, and hash operations with TTL support.
type RedisCache interface {
	// Get retrieves a string value by key, returning empty string if not found.
	Get(ctx context.Context, key string) (string, error)
	// Set stores a value with a TTL in seconds.
	Set(ctx context.Context, key string, value interface{}, ttl int) error
	// Del removes one or more keys.
	Del(ctx context.Context, keys ...string) error
	// HSet stores a hash with key-value pairs.
	HSet(ctx context.Context, key string, values map[string]interface{}) error
	// HGetAll retrieves all key-value pairs from a hash.
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	// RPush appends values to a list.
	RPush(ctx context.Context, key string, values ...interface{}) error
	// LRange retrieves a range of list elements.
	LRange(ctx context.Context, key string, start, stop int64) ([]string, error)
	// Expire sets a TTL on a key.
	Expire(ctx context.Context, key string, seconds int) error
}
