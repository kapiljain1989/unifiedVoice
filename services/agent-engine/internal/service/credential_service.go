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

type CredentialResolver interface {
	Resolve(ctx context.Context, tenantID, credentialID string) (*domain.DecryptedCredential, *domain.ConnectionConfig, error)
}

type CreateCredentialRequest struct {
	Name             string                     `json:"name" binding:"required,min=1,max=200"`
	CredentialType   domain.CredentialType      `json:"credential_type" binding:"required"`
	Provider         string                     `json:"provider" binding:"required"`
	SecretData       domain.DecryptedCredential `json:"secret_data" binding:"required"`
	ConnectionConfig domain.ConnectionConfig    `json:"connection_config"`
}

type UpdateCredentialRequest struct {
	Name             *string                     `json:"name,omitempty"`
	SecretData       *domain.DecryptedCredential `json:"secret_data,omitempty"`
	ConnectionConfig *domain.ConnectionConfig    `json:"connection_config,omitempty"`
	Status           *domain.CredentialStatus    `json:"status,omitempty"`
}

type ConnectionTestResult struct {
	Success   bool   `json:"success"`
	LatencyMs int    `json:"latency_ms"`
	Message   string `json:"message"`
	ToolCount *int   `json:"tool_count,omitempty"`
}

type credentialService struct {
	credRepo      repository.CredentialRepo
	encryptionKey []byte
	logger        *zap.Logger
}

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

func (s *credentialService) Delete(ctx context.Context, tenantID, credentialID string) error {
	if err := s.credRepo.Delete(ctx, tenantID, credentialID); err != nil {
		return fmt.Errorf("deleting credential: %w", err)
	}
	return nil
}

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
