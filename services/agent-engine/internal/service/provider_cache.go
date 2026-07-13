package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/cache"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

const (
	memoryCacheTTL      = 10 * time.Minute
	redisInvalidateChan = "llm:invalidate"
)

type cachedProvider struct {
	provider  provider.LLMStreamingProvider
	model     string
	scope     string
	credID    string
	expiresAt time.Time
}

// ProviderCache resolves and caches LLM providers by tenant + purpose.
// Hot path is in-memory, cold path hits Postgres via settings + credential repos.
// Redis pubsub invalidates in-memory caches across pods when credentials change.
type ProviderCache struct {
	mu              sync.RWMutex
	memory          map[string]*cachedProvider
	redis           *cache.Cache
	settingsRepo    repository.SettingsRepo
	credSvc         CredentialService
	providerFactory provider.ProviderFactory
	logger          *zap.Logger
	stopSub         context.CancelFunc
}

func NewProviderCache(
	redis *cache.Cache,
	settingsRepo repository.SettingsRepo,
	credSvc CredentialService,
	factory provider.ProviderFactory,
	logger *zap.Logger,
) *ProviderCache {
	pc := &ProviderCache{
		memory:          make(map[string]*cachedProvider),
		redis:           redis,
		settingsRepo:    settingsRepo,
		credSvc:         credSvc,
		providerFactory: factory,
		logger:          logger,
	}
	if redis != nil {
		ctx, cancel := context.WithCancel(context.Background())
		pc.stopSub = cancel
		go pc.subscribeInvalidations(ctx)
	}
	return pc
}

func (pc *ProviderCache) Close() {
	if pc.stopSub != nil {
		pc.stopSub()
	}
}

func cacheKey(tenantID, purpose string) string {
	return tenantID + ":" + purpose
}

// Resolve returns an LLM provider for a tenant+purpose using the fallback chain:
// 1. Tenant setting for purpose
// 2. Tenant "default" setting
// 3. Platform setting for purpose (tenant_id = "_platform")
// 4. Platform "default" setting
func (pc *ProviderCache) Resolve(ctx context.Context, tenantID, purpose string) (provider.LLMStreamingProvider, string, string, error) {
	key := cacheKey(tenantID, purpose)

	pc.mu.RLock()
	if cached, ok := pc.memory[key]; ok && time.Now().Before(cached.expiresAt) {
		pc.mu.RUnlock()
		return cached.provider, cached.model, cached.credID, nil
	}
	pc.mu.RUnlock()

	chain := []struct{ tenant, purpose string }{
		{tenantID, purpose},
		{tenantID, "default"},
		{"_platform", purpose},
		{"_platform", "default"},
	}

	for _, lookup := range chain {
		setting, err := pc.settingsRepo.GetByPurpose(ctx, lookup.tenant, lookup.purpose)
		if err != nil {
			return nil, "", "", fmt.Errorf("looking up setting %s/%s: %w", lookup.tenant, lookup.purpose, err)
		}
		if setting == nil {
			continue
		}

		prov, err := pc.buildProvider(ctx, lookup.tenant, setting)
		if err != nil {
			pc.logger.Warn("failed to build provider, trying next in chain",
				zap.String("tenant", lookup.tenant),
				zap.String("purpose", lookup.purpose),
				zap.Error(err))
			continue
		}

		cred, _, _ := pc.credSvc.GetDecrypted(ctx, lookup.tenant, setting.CredentialID)
		scope := "tenant"
		if cred != nil {
			scope = string(cred.Scope)
		}

		pc.mu.Lock()
		pc.memory[key] = &cachedProvider{
			provider:  prov,
			model:     setting.Model,
			scope:     scope,
			credID:    setting.CredentialID,
			expiresAt: time.Now().Add(memoryCacheTTL),
		}
		pc.mu.Unlock()

		return prov, setting.Model, setting.CredentialID, nil
	}

	return nil, "", "", fmt.Errorf("no LLM provider configured for tenant %s purpose %s", tenantID, purpose)
}

func (pc *ProviderCache) buildProvider(ctx context.Context, tenantID string, setting *domain.TenantSetting) (provider.LLMStreamingProvider, error) {
	cred, decrypted, err := pc.credSvc.GetDecrypted(ctx, tenantID, setting.CredentialID)
	if err != nil {
		return nil, fmt.Errorf("decrypting credential %s: %w", setting.CredentialID, err)
	}
	if cred == nil {
		return nil, fmt.Errorf("credential %s not found", setting.CredentialID)
	}

	return pc.providerFactory.CreateLLMProvider(cred.Provider, decrypted)
}

// Invalidate clears all cached providers for a tenant.
// Publishes to Redis so other pods also clear their caches.
func (pc *ProviderCache) Invalidate(tenantID string) {
	pc.invalidateLocal(tenantID)

	if pc.redis != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		pc.redis.Client().Publish(ctx, redisInvalidateChan, tenantID)
	}
}

func (pc *ProviderCache) invalidateLocal(tenantID string) {
	pc.mu.Lock()
	defer pc.mu.Unlock()

	prefix := tenantID + ":"
	for key := range pc.memory {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(pc.memory, key)
		}
	}
}

func (pc *ProviderCache) subscribeInvalidations(ctx context.Context) {
	sub := pc.redis.Client().Subscribe(ctx, redisInvalidateChan)
	defer sub.Close()

	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var tenantID string
			if err := json.Unmarshal([]byte(msg.Payload), &tenantID); err != nil {
				tenantID = msg.Payload
			}
			pc.invalidateLocal(tenantID)
		}
	}
}
