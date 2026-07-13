package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type ResolvedCredential struct {
	Provider string
	APIKey   string
	BaseURL  string
	Extra    map[string]string
	Model    string
}

type CredentialResolver struct {
	pool          *pgxpool.Pool
	encryptionKey []byte
	logger        *zap.Logger
	mu            sync.RWMutex
	cache         map[string]*cachedCred
}

type cachedCred struct {
	cred      *ResolvedCredential
	expiresAt time.Time
}

const credCacheTTL = 10 * time.Minute

func NewCredentialResolver(pool *pgxpool.Pool, encryptionKey []byte, logger *zap.Logger) *CredentialResolver {
	return &CredentialResolver{
		pool:          pool,
		encryptionKey: encryptionKey,
		logger:        logger,
		cache:         make(map[string]*cachedCred),
	}
}

func (r *CredentialResolver) Resolve(ctx context.Context, tenantID, purpose string) (*ResolvedCredential, error) {
	cacheKey := tenantID + ":" + purpose
	r.mu.RLock()
	if cached, ok := r.cache[cacheKey]; ok && time.Now().Before(cached.expiresAt) {
		r.mu.RUnlock()
		return cached.cred, nil
	}
	r.mu.RUnlock()

	lookups := []struct{ tenant, purpose string }{
		{tenantID, purpose},
		{tenantID, "default"},
		{"_platform", purpose},
		{"_platform", "default"},
	}

	for _, l := range lookups {
		cred, err := r.resolveFromDB(ctx, l.tenant, l.purpose)
		if err != nil {
			r.logger.Debug("credential lookup miss", zap.String("tenant", l.tenant), zap.String("purpose", l.purpose))
			continue
		}

		r.mu.Lock()
		r.cache[cacheKey] = &cachedCred{cred: cred, expiresAt: time.Now().Add(credCacheTTL)}
		r.mu.Unlock()

		return cred, nil
	}

	return nil, fmt.Errorf("no credential found for tenant=%s purpose=%s", tenantID, purpose)
}

func (r *CredentialResolver) Invalidate(tenantID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key := range r.cache {
		if len(key) > len(tenantID) && key[:len(tenantID)+1] == tenantID+":" {
			delete(r.cache, key)
		}
	}
}

func (r *CredentialResolver) resolveFromDB(ctx context.Context, tenantID, purpose string) (*ResolvedCredential, error) {
	var credentialID, model string
	err := r.pool.QueryRow(ctx,
		`SELECT credential_id, model FROM tenant_settings WHERE tenant_id = $1 AND purpose = $2`,
		tenantID, purpose,
	).Scan(&credentialID, &model)
	if err != nil {
		return nil, err
	}

	var provider string
	var encryptedData []byte
	lookupTenant := tenantID
	if tenantID == "_platform" {
		err = r.pool.QueryRow(ctx,
			`SELECT provider, encrypted_data FROM agent_credentials WHERE credential_id = $1`,
			credentialID,
		).Scan(&provider, &encryptedData)
	} else {
		err = r.pool.QueryRow(ctx,
			`SELECT provider, encrypted_data FROM agent_credentials WHERE credential_id = $1 AND tenant_id = $2`,
			credentialID, lookupTenant,
		).Scan(&provider, &encryptedData)
	}
	if err != nil {
		return nil, err
	}

	decrypted, err := r.decrypt(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("decrypting credential: %w", err)
	}

	var cred struct {
		APIKey  string            `json:"api_key"`
		BaseURL string            `json:"base_url"`
		Extra   map[string]string `json:"extra"`
	}
	if err := json.Unmarshal(decrypted, &cred); err != nil {
		return nil, fmt.Errorf("unmarshaling credential: %w", err)
	}

	return &ResolvedCredential{
		Provider: provider,
		APIKey:   cred.APIKey,
		BaseURL:  cred.BaseURL,
		Extra:    cred.Extra,
		Model:    model,
	}, nil
}

func (r *CredentialResolver) decrypt(ciphertext []byte) ([]byte, error) {
	if len(r.encryptionKey) == 0 {
		return nil, fmt.Errorf("no encryption key configured")
	}

	block, err := aes.NewCipher(r.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, encrypted := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypting: %w", err)
	}

	return plaintext, nil
}
