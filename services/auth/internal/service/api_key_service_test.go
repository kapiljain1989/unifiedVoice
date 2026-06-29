package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/unifiedvoice/services/auth/internal/domain"
	"github.com/unifiedvoice/services/auth/internal/repository"
)

type mockAPIKeyRepo struct {
	created    *domain.APIKey
	keys       []domain.APIKey
	byHash     *domain.APIKey
	revokedID  string
	usedID     string
	createErr  error
	getErr     error
	listErr    error
	revokeErr  error
}

func (m *mockAPIKeyRepo) Create(ctx context.Context, key *domain.APIKey) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.created = key
	return nil
}

func (m *mockAPIKeyRepo) GetByHash(ctx context.Context, hash string) (*domain.APIKey, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.byHash, nil
}

func (m *mockAPIKeyRepo) ListByUser(ctx context.Context, userID string) ([]domain.APIKey, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.keys, nil
}

func (m *mockAPIKeyRepo) Revoke(ctx context.Context, keyID string) error {
	if m.revokeErr != nil {
		return m.revokeErr
	}
	m.revokedID = keyID
	return nil
}

func (m *mockAPIKeyRepo) UpdateLastUsed(ctx context.Context, keyID string) error {
	m.usedID = keyID
	return nil
}

type mockOrgMemberRepo struct {
	members []domain.OrgMember
	listErr error
}

func (m *mockOrgMemberRepo) Add(ctx context.Context, member *domain.OrgMember) error { return nil }
func (m *mockOrgMemberRepo) GetByUserAndOrg(ctx context.Context, userID, orgID string) (*domain.OrgMember, error) {
	return nil, nil
}
func (m *mockOrgMemberRepo) ListByOrg(ctx context.Context, orgID string) ([]domain.OrgMember, error) {
	return nil, nil
}
func (m *mockOrgMemberRepo) ListByUser(ctx context.Context, userID string) ([]domain.OrgMember, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.members, nil
}
func (m *mockOrgMemberRepo) UpdateRole(ctx context.Context, userID, orgID, role string) error {
	return nil
}
func (m *mockOrgMemberRepo) Remove(ctx context.Context, userID, orgID string) error { return nil }
func (m *mockOrgMemberRepo) CountByOrgAndRole(ctx context.Context, orgID, role string) (int, error) {
	return 0, nil
}

type mockUserRepo struct {
	user    *domain.User
	getErr  error
}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error { return nil }
func (m *mockUserRepo) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.user, nil
}
func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, nil
}
func (m *mockUserRepo) Update(ctx context.Context, user *domain.User) error { return nil }

type mockOrgRepo struct {
	org    *domain.Organization
	getErr error
}

func (m *mockOrgRepo) Create(ctx context.Context, org *domain.Organization) error { return nil }
func (m *mockOrgRepo) GetByID(ctx context.Context, orgID string) (*domain.Organization, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.org, nil
}
func (m *mockOrgRepo) ListAllWithMemberCounts(ctx context.Context) ([]repository.TenantInfo, error) {
	return nil, nil
}

func TestCreateAPIKey_Success(t *testing.T) {
	apiKeyRepo := &mockAPIKeyRepo{}
	memberRepo := &mockOrgMemberRepo{}
	userRepo := &mockUserRepo{}
	orgRepo := &mockOrgRepo{}

	svc := NewAPIKeyService(apiKeyRepo, memberRepo, userRepo, orgRepo)

	key, rawKey, err := svc.CreateAPIKey(context.Background(), "user-1", "org-1", "tenant-1", "My Key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if key == nil {
		t.Fatal("expected key to be returned")
	}
	if !strings.HasPrefix(rawKey, "uv_k_") {
		t.Fatalf("expected raw key to start with uv_k_, got %s", rawKey[:10])
	}
	if key.Name != "My Key" {
		t.Fatalf("expected name 'My Key', got %s", key.Name)
	}
	if key.UserID != "user-1" {
		t.Fatalf("expected user_id user-1, got %s", key.UserID)
	}
	if key.OrgID != "org-1" {
		t.Fatalf("expected org_id org-1, got %s", key.OrgID)
	}
	if key.TenantID != "tenant-1" {
		t.Fatalf("expected tenant_id tenant-1, got %s", key.TenantID)
	}
	if len(key.KeyPrefix) != 8 {
		t.Fatalf("expected 8-char prefix, got %d chars: %s", len(key.KeyPrefix), key.KeyPrefix)
	}
	if key.KeyHash == "" {
		t.Fatal("expected key_hash to be set")
	}
	if !strings.HasPrefix(key.KeyID, "key_") {
		t.Fatalf("expected key_id to start with key_, got %s", key.KeyID)
	}

	if apiKeyRepo.created == nil {
		t.Fatal("expected key to be persisted in repo")
	}
}

func TestCreateAPIKey_EmptyName(t *testing.T) {
	svc := NewAPIKeyService(&mockAPIKeyRepo{}, &mockOrgMemberRepo{}, &mockUserRepo{}, &mockOrgRepo{})

	_, _, err := svc.CreateAPIKey(context.Background(), "user-1", "org-1", "tenant-1", "")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestListAPIKeys(t *testing.T) {
	apiKeyRepo := &mockAPIKeyRepo{
		keys: []domain.APIKey{
			{KeyID: "key-1", Name: "First"},
			{KeyID: "key-2", Name: "Second"},
		},
	}
	svc := NewAPIKeyService(apiKeyRepo, &mockOrgMemberRepo{}, &mockUserRepo{}, &mockOrgRepo{})

	keys, err := svc.ListAPIKeys(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
}

func TestRevokeAPIKey(t *testing.T) {
	apiKeyRepo := &mockAPIKeyRepo{}
	svc := NewAPIKeyService(apiKeyRepo, &mockOrgMemberRepo{}, &mockUserRepo{}, &mockOrgRepo{})

	err := svc.RevokeAPIKey(context.Background(), "key-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if apiKeyRepo.revokedID != "key-1" {
		t.Fatalf("expected key-1 to be revoked, got %s", apiKeyRepo.revokedID)
	}
}

func TestValidateAPIKey_Success(t *testing.T) {
	rawKey := "uv_k_testapikey1234567890abcdef1234567890abcdef12345678"
	keyHash := hashAPIKey(rawKey)

	apiKeyRepo := &mockAPIKeyRepo{
		byHash: &domain.APIKey{
			KeyID:    "key-1",
			UserID:   "user-1",
			OrgID:    "org-1",
			TenantID: "tenant-1",
			KeyHash:  keyHash,
		},
	}
	memberRepo := &mockOrgMemberRepo{
		members: []domain.OrgMember{
			{UserID: "user-1", OrgID: "org-1", Role: "admin"},
		},
	}
	userRepo := &mockUserRepo{
		user: &domain.User{UserID: "user-1", Email: "test@example.com"},
	}
	orgRepo := &mockOrgRepo{
		org: &domain.Organization{OrgID: "org-1", TenantID: "tenant-1"},
	}

	validator := NewAPIKeyValidator(apiKeyRepo, memberRepo, userRepo, orgRepo)
	uc, err := validator.ValidateAPIKey(rawKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if uc.UserID != "user-1" {
		t.Fatalf("expected user_id user-1, got %s", uc.UserID)
	}
	if uc.TenantID != "tenant-1" {
		t.Fatalf("expected tenant_id tenant-1, got %s", uc.TenantID)
	}
	if uc.OrgID != "org-1" {
		t.Fatalf("expected org_id org-1, got %s", uc.OrgID)
	}
	if len(uc.Roles) != 1 || uc.Roles[0] != "admin" {
		t.Fatalf("expected roles [admin], got %v", uc.Roles)
	}
	if len(uc.Permissions) == 0 {
		t.Fatal("expected permissions to be populated from admin role")
	}
}

func TestValidateAPIKey_InvalidKey(t *testing.T) {
	apiKeyRepo := &mockAPIKeyRepo{
		getErr: fmt.Errorf("not found"),
	}
	validator := NewAPIKeyValidator(apiKeyRepo, &mockOrgMemberRepo{}, &mockUserRepo{}, &mockOrgRepo{})

	_, err := validator.ValidateAPIKey("uv_k_invalidkey")
	if err == nil {
		t.Fatal("expected error for invalid key")
	}
}

func TestValidateAPIKey_NoMembership(t *testing.T) {
	apiKeyRepo := &mockAPIKeyRepo{
		byHash: &domain.APIKey{KeyID: "key-1", UserID: "user-1"},
	}
	memberRepo := &mockOrgMemberRepo{
		members: []domain.OrgMember{},
	}
	userRepo := &mockUserRepo{
		user: &domain.User{UserID: "user-1"},
	}

	validator := NewAPIKeyValidator(apiKeyRepo, memberRepo, userRepo, &mockOrgRepo{})
	_, err := validator.ValidateAPIKey("uv_k_somekey")
	if err == nil {
		t.Fatal("expected error when user has no org membership")
	}
}

func TestHashAPIKey_Deterministic(t *testing.T) {
	key := "uv_k_test1234567890"
	h1 := hashAPIKey(key)
	h2 := hashAPIKey(key)
	if h1 != h2 {
		t.Fatal("expected same hash for same key")
	}
	if len(h1) != 64 {
		t.Fatalf("expected 64-char SHA-256 hex, got %d chars", len(h1))
	}
}

func TestHashAPIKey_DifferentKeys(t *testing.T) {
	h1 := hashAPIKey("uv_k_key1")
	h2 := hashAPIKey("uv_k_key2")
	if h1 == h2 {
		t.Fatal("expected different hashes for different keys")
	}
}

func TestGenerateAPIKey_Format(t *testing.T) {
	key, err := generateAPIKey()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(key, "uv_k_") {
		t.Fatalf("expected uv_k_ prefix, got %s", key[:10])
	}
	if len(key) != 5+64 {
		t.Fatalf("expected length %d (5 prefix + 64 hex), got %d", 5+64, len(key))
	}
}

func TestGenerateAPIKey_Unique(t *testing.T) {
	k1, _ := generateAPIKey()
	k2, _ := generateAPIKey()
	if k1 == k2 {
		t.Fatal("expected unique keys")
	}
}
