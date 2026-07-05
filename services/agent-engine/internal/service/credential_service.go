package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/oklog/ulid/v2"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

// CredentialService manages encrypted credentials used by agent graph nodes to
// connect to external services (LLM providers, TTS engines, RAGFlow, MCP
// servers, databases, SIP trunks). Secrets are encrypted at rest with AES-256-GCM
// and never returned in plaintext through public API responses.
//
// Supported credential types (domain.CredentialType):
//
//	llm         — LLM provider (OpenAI, Anthropic, local Ollama, etc.)
//	tts         — Text-to-speech engine (ElevenLabs, Azure, etc.)
//	stt         — Speech-to-text engine
//	ragflow     — RAGFlow knowledge base server
//	mcp         — Model Context Protocol tool server
//	database    — SQL database for text-to-SQL nodes
//	sip_trunk   — SIP trunk for outbound dialing
//
// Security model:
//   - Create/Update encrypt SecretData before persisting
//   - Get/List/Update responses strip EncryptedData (set to nil)
//   - GetDecrypted is internal-only — returns both the credential metadata
//     and the decrypted secret data for runtime use by graph nodes
//
// Usage (from http_handler.go):
//
//	svc := service.NewCredentialService(credRepo, encryptionKey)
//	cred, err := svc.Create(ctx, tenantID, userID, service.CreateCredentialRequest{
//	    Name:           "OpenAI Production",
//	    CredentialType: domain.CredTypeLLM,
//	    Provider:       "openai",
//	    SecretData:     domain.DecryptedCredential{APIKey: "sk-..."},
//	})
//	result, _ := svc.TestConnection(ctx, tenantID, cred.CredentialID)
type CredentialService interface {
	Create(ctx context.Context, tenantID, userID string, req CreateCredentialRequest) (*domain.AgentCredential, error)
	Get(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error)
	GetDecrypted(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, *domain.DecryptedCredential, error)
	GetByType(ctx context.Context, tenantID string, credType domain.CredentialType) (*domain.AgentCredential, error)
	List(ctx context.Context, tenantID string) ([]domain.AgentCredential, error)
	Update(ctx context.Context, tenantID, credentialID string, req UpdateCredentialRequest) (*domain.AgentCredential, error)
	Delete(ctx context.Context, tenantID, credentialID string) error
	TestConnection(ctx context.Context, tenantID, credentialID string) (*ConnectionTestResult, error)
}

// CredentialResolver is the subset of CredentialService used at graph compile
// time to resolve credential IDs into decrypted secrets and connection config.
// The graph engine uses this interface (rather than CredentialService directly)
// to keep the dependency narrow.
//
// Usage (from graph_engine.go):
//
//	resolver, ok := credSvc.(service.CredentialResolver)
//	decrypted, connCfg, err := resolver.Resolve(ctx, tenantID, node.CredentialID)
type CredentialResolver interface {
	Resolve(ctx context.Context, tenantID, credentialID string) (*domain.DecryptedCredential, *domain.ConnectionConfig, error)
}

// CreateCredentialRequest is the payload for storing a new credential.
// SecretData contains the plaintext secrets (API keys, passwords) that will
// be encrypted before storage.
//
// Example JSON:
//
//	{
//	  "name": "ElevenLabs TTS",
//	  "credential_type": "tts",
//	  "provider": "elevenlabs",
//	  "secret_data": {"api_key": "sk-...","base_url": "https://api.elevenlabs.io"},
//	  "connection_config": {"health_check_url": "https://api.elevenlabs.io/v1/voices"}
//	}
type CreateCredentialRequest struct {
	Name             string                     `json:"name" binding:"required,min=1,max=200"`
	CredentialType   domain.CredentialType      `json:"credential_type" binding:"required"`
	Provider         string                     `json:"provider" binding:"required"`
	SecretData       domain.DecryptedCredential `json:"secret_data" binding:"required"`
	ConnectionConfig domain.ConnectionConfig    `json:"connection_config"`
}

// UpdateCredentialRequest supports partial updates via pointer fields. If
// SecretData is provided, the new secrets are encrypted and replace the
// existing encrypted blob.
//
// Example JSON (rotate API key only):
//
//	{"secret_data": {"api_key": "sk-new-key...", "base_url": "https://api.openai.com"}}
//
// Example JSON (deactivate credential):
//
//	{"status": "inactive"}
type UpdateCredentialRequest struct {
	Name             *string                     `json:"name,omitempty"`
	SecretData       *domain.DecryptedCredential `json:"secret_data,omitempty"`
	ConnectionConfig *domain.ConnectionConfig    `json:"connection_config,omitempty"`
	Status           *domain.CredentialStatus    `json:"status,omitempty"`
}

// ConnectionTestResult is returned by TestConnection with the outcome of a
// health check against the credential's endpoint.
//
// Example JSON response:
//
//	{"success": true, "latency_ms": 42, "message": "connected successfully (HTTP 200)"}
//	{"success": false, "latency_ms": 5012, "message": "connection failed: dial tcp: timeout"}
type ConnectionTestResult struct {
	Success   bool   `json:"success"`
	LatencyMs int    `json:"latency_ms"`
	Message   string `json:"message"`
	ToolCount *int   `json:"tool_count,omitempty"`
}

// credentialService implements both CredentialService and CredentialResolver.
// The encryptionKey must be exactly 32 bytes for AES-256.
type credentialService struct {
	credRepo      repository.CredentialRepo
	encryptionKey []byte // 32-byte AES-256 key
	logger        *zap.Logger
}

// NewCredentialService creates a credential service with AES-256-GCM encryption.
// The encryptionKey must be 32 bytes. It is typically loaded from an environment
// variable or secret manager at startup.
//
// Example (from cmd/server/main.go):
//
//	key, _ := hex.DecodeString(cfg.EncryptionKeyHex) // 64 hex chars → 32 bytes
//	credSvc := service.NewCredentialService(credRepo, key)
func NewCredentialService(
	credRepo repository.CredentialRepo,
	encryptionKey []byte,
) CredentialService {
	return &credentialService{
		credRepo:      credRepo,
		encryptionKey: encryptionKey,
		logger:        observability.Logger().Named("credential-service"),
	}
}

// Create encrypts the secret data and persists a new credential. The returned
// credential has EncryptedData set to nil so secrets are never exposed through
// the API layer.
func (s *credentialService) Create(ctx context.Context, tenantID, userID string, req CreateCredentialRequest) (*domain.AgentCredential, error) {
	plaintext, err := json.Marshal(req.SecretData)
	if err != nil {
		return nil, fmt.Errorf("marshaling secret data: %w", err)
	}

	encrypted, err := s.encrypt(plaintext)
	if err != nil {
		return nil, fmt.Errorf("encrypting credential: %w", err)
	}

	cred := &domain.AgentCredential{
		CredentialID:     ulid.Make().String(),
		TenantID:         tenantID,
		Name:             req.Name,
		CredentialType:   req.CredentialType,
		Provider:         req.Provider,
		EncryptedData:    encrypted,
		ConnectionConfig: req.ConnectionConfig,
		Status:           domain.CredStatusActive,
		CreatedBy:        userID,
	}

	if err := s.credRepo.Create(ctx, cred); err != nil {
		return nil, fmt.Errorf("creating credential: %w", err)
	}

	cred.EncryptedData = nil
	return cred, nil
}

// Get retrieves credential metadata without decrypting secrets. The
// EncryptedData field is stripped from the response. Returns nil if not found.
func (s *credentialService) Get(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, error) {
	cred, err := s.credRepo.GetByID(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("getting credential: %w", err)
	}
	if cred != nil {
		cred.EncryptedData = nil
	}
	return cred, nil
}

// GetDecrypted retrieves a credential and decrypts its secret data. This is
// used internally by graph nodes at runtime to obtain API keys and connection
// strings — it is NOT exposed through the HTTP handler.
//
// Returns (credential_metadata, decrypted_secrets, error). Both return values
// are nil if the credential does not exist.
func (s *credentialService) GetDecrypted(ctx context.Context, tenantID, credentialID string) (*domain.AgentCredential, *domain.DecryptedCredential, error) {
	cred, err := s.credRepo.GetByID(ctx, tenantID, credentialID)
	if err != nil {
		return nil, nil, fmt.Errorf("getting credential: %w", err)
	}
	if cred == nil {
		return nil, nil, nil
	}

	plaintext, err := s.decrypt(cred.EncryptedData)
	if err != nil {
		return nil, nil, fmt.Errorf("decrypting credential: %w", err)
	}

	var decrypted domain.DecryptedCredential
	if err := json.Unmarshal(plaintext, &decrypted); err != nil {
		return nil, nil, fmt.Errorf("unmarshaling decrypted credential: %w", err)
	}

	cred.EncryptedData = nil
	return cred, &decrypted, nil
}

// List returns all credentials for a tenant with encrypted data stripped.
func (s *credentialService) List(ctx context.Context, tenantID string) ([]domain.AgentCredential, error) {
	creds, err := s.credRepo.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing credentials: %w", err)
	}
	for i := range creds {
		creds[i].EncryptedData = nil
	}
	return creds, nil
}

// GetByType finds the first credential matching the given type for a tenant.
// Returns nil if no credential of that type exists. Used when a graph node
// references a credential by type rather than by ID (e.g. "use the tenant's
// RAGFlow credential").
func (s *credentialService) GetByType(ctx context.Context, tenantID string, credType domain.CredentialType) (*domain.AgentCredential, error) {
	creds, err := s.credRepo.ListByTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing credentials: %w", err)
	}
	for i := range creds {
		if creds[i].CredentialType == credType {
			creds[i].EncryptedData = nil
			return &creds[i], nil
		}
	}
	return nil, nil
}

// Update applies a partial update to a credential. If SecretData is provided,
// the new secrets are encrypted and replace the existing encrypted blob. Other
// pointer fields are applied only when non-nil (same partial-update pattern as
// UpdateAgentRequest).
func (s *credentialService) Update(ctx context.Context, tenantID, credentialID string, req UpdateCredentialRequest) (*domain.AgentCredential, error) {
	cred, err := s.credRepo.GetByID(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("getting credential: %w", err)
	}
	if cred == nil {
		return nil, fmt.Errorf("credential not found: %s", credentialID)
	}

	if req.Name != nil {
		cred.Name = *req.Name
	}
	if req.ConnectionConfig != nil {
		cred.ConnectionConfig = *req.ConnectionConfig
	}
	if req.Status != nil {
		cred.Status = *req.Status
	}
	if req.SecretData != nil {
		plaintext, err := json.Marshal(req.SecretData)
		if err != nil {
			return nil, fmt.Errorf("marshaling secret data: %w", err)
		}
		encrypted, err := s.encrypt(plaintext)
		if err != nil {
			return nil, fmt.Errorf("encrypting credential: %w", err)
		}
		cred.EncryptedData = encrypted
	}

	if err := s.credRepo.Update(ctx, cred); err != nil {
		return nil, fmt.Errorf("updating credential: %w", err)
	}

	cred.EncryptedData = nil
	return cred, nil
}

// Delete removes a credential and its encrypted data permanently.
func (s *credentialService) Delete(ctx context.Context, tenantID, credentialID string) error {
	if err := s.credRepo.Delete(ctx, tenantID, credentialID); err != nil {
		return fmt.Errorf("deleting credential: %w", err)
	}
	return nil
}

// TestConnection decrypts the credential's secrets and performs an HTTP health
// check against the configured endpoint. Uses the ConnectionConfig.HealthCheckURL
// if set, otherwise falls back to the SecretData.BaseURL.
//
// The check sends a GET request with the API key as a Bearer token (if present)
// and considers HTTP 2xx responses as successful. Returns latency in milliseconds.
//
// Example:
//
//	result, err := svc.TestConnection(ctx, tenantID, credID)
//	// result.Success == true, result.LatencyMs == 42
func (s *credentialService) TestConnection(ctx context.Context, tenantID, credentialID string) (*ConnectionTestResult, error) {
	cred, decrypted, err := s.GetDecrypted(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("getting credential: %w", err)
	}
	if cred == nil {
		return nil, fmt.Errorf("credential not found: %s", credentialID)
	}

	start := time.Now()

	healthURL := cred.ConnectionConfig.HealthCheckURL
	if healthURL == "" && decrypted.BaseURL != "" {
		healthURL = decrypted.BaseURL
	}

	if healthURL == "" {
		return &ConnectionTestResult{
			Success:   false,
			LatencyMs: 0,
			Message:   "no health check URL configured",
		}, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return &ConnectionTestResult{
			Success:   false,
			LatencyMs: int(time.Since(start).Milliseconds()),
			Message:   fmt.Sprintf("invalid URL: %s", err.Error()),
		}, nil
	}

	if decrypted.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+decrypted.APIKey)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	latencyMs := int(time.Since(start).Milliseconds())

	if err != nil {
		return &ConnectionTestResult{
			Success:   false,
			LatencyMs: latencyMs,
			Message:   fmt.Sprintf("connection failed: %s", err.Error()),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return &ConnectionTestResult{
			Success:   true,
			LatencyMs: latencyMs,
			Message:   fmt.Sprintf("connected successfully (HTTP %d)", resp.StatusCode),
		}, nil
	}

	return &ConnectionTestResult{
		Success:   false,
		LatencyMs: latencyMs,
		Message:   fmt.Sprintf("unhealthy response: HTTP %d", resp.StatusCode),
	}, nil
}

// Resolve implements CredentialResolver. Returns decrypted secrets and connection
// config for a credential ID. Used at graph compile time to wire provider clients
// (LLM, TTS, STT) with their credentials.
func (s *credentialService) Resolve(ctx context.Context, tenantID, credentialID string) (*domain.DecryptedCredential, *domain.ConnectionConfig, error) {
	cred, decrypted, err := s.GetDecrypted(ctx, tenantID, credentialID)
	if err != nil {
		return nil, nil, err
	}
	if cred == nil {
		return nil, nil, fmt.Errorf("credential not found: %s", credentialID)
	}
	return decrypted, &cred.ConnectionConfig, nil
}

// encrypt performs AES-256-GCM encryption with a random nonce. The nonce is
// prepended to the ciphertext so decrypt() can extract it. Output format:
// [nonce (12 bytes)][ciphertext + GCM tag (16 bytes)].
func (s *credentialService) encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generating nonce: %w", err)
	}

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// decrypt extracts the nonce from the first 12 bytes and decrypts the
// remaining ciphertext using AES-256-GCM. Returns an error if the ciphertext
// is too short or authentication fails (tampered data).
func (s *credentialService) decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.encryptionKey)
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

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypting: %w", err)
	}

	return plaintext, nil
}
