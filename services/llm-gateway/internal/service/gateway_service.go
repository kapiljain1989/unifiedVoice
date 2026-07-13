package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type decryptedCred struct {
	APIKey  string            `json:"api_key"`
	BaseURL string            `json:"base_url"`
	Extra   map[string]string `json:"extra,omitempty"`
}

type cachedEndpoint struct {
	baseURL   string
	apiKey    string
	model     string
	expiresAt time.Time
}

// WellKnownBaseURLs maps provider names to their default API base URLs.
var WellKnownBaseURLs = map[string]string{
	"openai":      "https://api.openai.com",
	"anthropic":   "https://api.anthropic.com",
	"groq":        "https://api.groq.com/openai",
	"mistral":     "https://api.mistral.ai",
	"deepseek":    "https://api.deepseek.com",
	"together-ai": "https://api.together.xyz",
	"fireworks":   "https://api.fireworks.ai/inference",
	"openrouter":  "https://openrouter.ai/api",
	"perplexity":  "https://api.perplexity.ai",
	"cohere":      "https://api.cohere.com/compatibility",
	"ollama":      "http://localhost:11434",
	"vllm":        "http://localhost:8000",
	"lmstudio":    "http://localhost:1234",
}

type GatewayService struct {
	pool          *pgxpool.Pool
	encryptionKey []byte
	logger        *zap.Logger
	mu            sync.RWMutex
	cache         map[string]*cachedEndpoint
}

func NewGatewayService(pool *pgxpool.Pool, encryptionKey []byte, logger *zap.Logger) *GatewayService {
	return &GatewayService{
		pool:          pool,
		encryptionKey: encryptionKey,
		logger:        logger,
		cache:         make(map[string]*cachedEndpoint),
	}
}

// ResolveProvider returns (baseURL, apiKey, model) for a tenant+purpose.
func (s *GatewayService) ResolveProvider(ctx context.Context, tenantID, purpose string) (string, string, string, error) {
	key := tenantID + ":" + purpose

	s.mu.RLock()
	if cached, ok := s.cache[key]; ok && time.Now().Before(cached.expiresAt) {
		s.mu.RUnlock()
		return cached.baseURL, cached.apiKey, cached.model, nil
	}
	s.mu.RUnlock()

	chain := []struct{ tenant, purpose string }{
		{tenantID, purpose},
		{tenantID, "default"},
		{"_platform", purpose},
		{"_platform", "default"},
	}

	for _, lookup := range chain {
		var credID, model, provider string
		var encryptedData []byte
		err := s.pool.QueryRow(ctx,
			`SELECT ts.credential_id, ts.model, ac.provider, ac.encrypted_data
			 FROM tenant_settings ts
			 JOIN agent_credentials ac ON ac.credential_id = ts.credential_id
			 WHERE ts.tenant_id = $1 AND ts.purpose = $2 AND ac.status = 'active'`,
			lookup.tenant, lookup.purpose,
		).Scan(&credID, &model, &provider, &encryptedData)
		if err != nil {
			if err == pgx.ErrNoRows {
				continue
			}
			return "", "", "", fmt.Errorf("querying settings: %w", err)
		}

		cred, err := s.decrypt(encryptedData)
		if err != nil {
			s.logger.Warn("failed to decrypt credential", zap.String("credential_id", credID), zap.Error(err))
			continue
		}

		baseURL := cred.BaseURL
		if baseURL == "" {
			if url, ok := WellKnownBaseURLs[provider]; ok {
				baseURL = url
			}
		}
		if baseURL == "" {
			continue
		}

		s.mu.Lock()
		s.cache[key] = &cachedEndpoint{
			baseURL:   baseURL,
			apiKey:    cred.APIKey,
			model:     model,
			expiresAt: time.Now().Add(10 * time.Minute),
		}
		s.mu.Unlock()

		return baseURL, cred.APIKey, model, nil
	}

	return "", "", "", fmt.Errorf("no LLM provider configured for tenant %s purpose %s", tenantID, purpose)
}

func (s *GatewayService) decrypt(data []byte) (*decryptedCred, error) {
	if len(data) == 0 {
		return &decryptedCred{}, nil
	}

	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypting: %w", err)
	}

	var cred decryptedCred
	if err := json.Unmarshal(plaintext, &cred); err != nil {
		return nil, fmt.Errorf("unmarshaling: %w", err)
	}
	return &cred, nil
}

type ModelInfo struct {
	ID       string `json:"id"`
	Object   string `json:"object"`
	OwnedBy string `json:"owned_by"`
}

// ListModels returns available models for a tenant from their configured credentials.
func (s *GatewayService) ListModels(ctx context.Context, tenantID string) ([]ModelInfo, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT ts.model, ac.provider
		 FROM tenant_settings ts
		 JOIN agent_credentials ac ON ac.credential_id = ts.credential_id
		 WHERE (ts.tenant_id = $1 OR ts.tenant_id = '_platform') AND ac.status = 'active' AND ts.model != ''`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying models: %w", err)
	}
	defer rows.Close()

	var models []ModelInfo
	for rows.Next() {
		var model, prov string
		if err := rows.Scan(&model, &prov); err != nil {
			return nil, fmt.Errorf("scanning model: %w", err)
		}
		models = append(models, ModelInfo{
			ID:       model,
			Object:   "model",
			OwnedBy: prov,
		})
	}
	return models, nil
}
