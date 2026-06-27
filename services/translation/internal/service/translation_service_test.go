package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/unifiedvoice/services/translation/internal/domain"
)

// mockProvider implements TranslationProvider for testing
type mockProvider struct {
	translateFunc func(ctx context.Context, text, src, tgt string) (string, error)
}

func (m *mockProvider) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	if m.translateFunc != nil {
		return m.translateFunc(ctx, text, sourceLang, targetLang)
	}
	return fmt.Sprintf("[%s] %s", targetLang, text), nil
}

// mockRepo implements TranslationRepository for testing
type mockRepo struct {
	translations []*domain.Translation
	createErr    error
}

func (m *mockRepo) Create(ctx context.Context, t *domain.Translation) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.translations = append(m.translations, t)
	return nil
}

func (m *mockRepo) GetByJobID(ctx context.Context, tenantID, jobID string) ([]domain.Translation, error) {
	return nil, nil
}

// TestTranslate_SingleTarget tests translating segments to a single target language
func TestTranslate_SingleTarget(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-123",
		TenantID:       "tenant-456",
		SourceLanguage: "en",
		TargetLanguages: []string{"es"},
		Segments: []domain.SourceSegment{
			{Text: "Hello", StartMs: 0, EndMs: 1000},
			{Text: "World", StartMs: 1000, EndMs: 2000},
		},
	}

	outputs, err := svc.Translate(context.Background(), req)

	require.NoError(t, err)
	assert.Len(t, outputs, 1)
	assert.Equal(t, "es", outputs[0].Language)
	assert.Len(t, outputs[0].Segments, 2)

	// Verify timestamps are preserved
	assert.Equal(t, int64(0), outputs[0].Segments[0].StartMs)
	assert.Equal(t, int64(1000), outputs[0].Segments[0].EndMs)
	assert.Equal(t, int64(1000), outputs[0].Segments[1].StartMs)
	assert.Equal(t, int64(2000), outputs[0].Segments[1].EndMs)

	// Verify translation content
	assert.Equal(t, "[es] Hello", outputs[0].Segments[0].Text)
	assert.Equal(t, "[es] World", outputs[0].Segments[1].Text)

	// Verify repo.Create was called
	assert.Equal(t, 1, len(mockRep.translations))
	assert.Equal(t, "job-123", mockRep.translations[0].JobID)
	assert.Equal(t, "tenant-456", mockRep.translations[0].TenantID)
	assert.Equal(t, "es", mockRep.translations[0].TargetLang)
	assert.Equal(t, 2, mockRep.translations[0].SegmentCount)
}

// TestTranslate_MultipleTargets tests translating to multiple target languages
func TestTranslate_MultipleTargets(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-789",
		TenantID:       "tenant-001",
		SourceLanguage: "en",
		TargetLanguages: []string{"es", "fr"},
		Segments: []domain.SourceSegment{
			{Text: "Test", StartMs: 0, EndMs: 500},
		},
	}

	outputs, err := svc.Translate(context.Background(), req)

	require.NoError(t, err)
	assert.Len(t, outputs, 2)

	// Verify both languages are present
	languages := []string{outputs[0].Language, outputs[1].Language}
	assert.Contains(t, languages, "es")
	assert.Contains(t, languages, "fr")

	// Verify repo.Create was called twice
	assert.Equal(t, 2, len(mockRep.translations))
	assert.Equal(t, "es", mockRep.translations[0].TargetLang)
	assert.Equal(t, "fr", mockRep.translations[1].TargetLang)
}

// TestTranslate_ProviderError tests error propagation from provider
func TestTranslate_ProviderError(t *testing.T) {
	mockProv := &mockProvider{
		translateFunc: func(ctx context.Context, text, src, tgt string) (string, error) {
			return "", errors.New("translation failed")
		},
	}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-err",
		TenantID:       "tenant-err",
		SourceLanguage: "en",
		TargetLanguages: []string{"es"},
		Segments: []domain.SourceSegment{
			{Text: "Hello", StartMs: 0, EndMs: 1000},
		},
	}

	outputs, err := svc.Translate(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, outputs)
	assert.Contains(t, err.Error(), "translation failed")
}

// TestTranslate_RepoError tests error propagation from repository
func TestTranslate_RepoError(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{
		createErr: errors.New("database error"),
	}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-repo-err",
		TenantID:       "tenant-repo-err",
		SourceLanguage: "en",
		TargetLanguages: []string{"es"},
		Segments: []domain.SourceSegment{
			{Text: "Hello", StartMs: 0, EndMs: 1000},
		},
	}

	outputs, err := svc.Translate(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, outputs)
	assert.Contains(t, err.Error(), "database error")
}

// TestTranslate_EmptySegments tests request with no segments
func TestTranslate_EmptySegments(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-empty",
		TenantID:       "tenant-empty",
		SourceLanguage: "en",
		TargetLanguages: []string{"es"},
		Segments:       []domain.SourceSegment{},
	}

	outputs, err := svc.Translate(context.Background(), req)

	require.NoError(t, err)
	assert.Len(t, outputs, 1)
	assert.Len(t, outputs[0].Segments, 0)

	// Verify repo still called with 0 segments
	assert.Equal(t, 1, len(mockRep.translations))
	assert.Equal(t, 0, mockRep.translations[0].SegmentCount)
}

// TestStubProvider_Translation tests stub provider directly
func TestStubProvider_Translation(t *testing.T) {
	provider := NewStubProvider()

	result, err := provider.Translate(context.Background(), "Hello world", "en", "es")

	require.NoError(t, err)
	assert.Equal(t, "[es] Hello world", result)
}

// TestStubProvider_ContextCancellation tests stub provider with cancelled context
func TestStubProvider_ContextCancellation(t *testing.T) {
	provider := NewStubProvider()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := provider.Translate(ctx, "Hello", "en", "es")

	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.Equal(t, context.Canceled, err)
}

// TestTranslate_PreservesJobAndTenantIDs tests that job and tenant IDs are preserved in saved translations
func TestTranslate_PreservesJobAndTenantIDs(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	jobID := "special-job-id"
	tenantID := "special-tenant-id"

	req := &domain.TranslateRequest{
		JobID:          jobID,
		TenantID:       tenantID,
		SourceLanguage: "en",
		TargetLanguages: []string{"de"},
		Segments: []domain.SourceSegment{
			{Text: "Test", StartMs: 0, EndMs: 1000},
		},
	}

	_, err := svc.Translate(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRep.translations))
	assert.Equal(t, jobID, mockRep.translations[0].JobID)
	assert.Equal(t, tenantID, mockRep.translations[0].TenantID)
}

// TestTranslate_GeneratesUniqueTranslationIDs tests that unique IDs are generated for each translation
func TestTranslate_GeneratesUniqueTranslationIDs(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-123",
		TenantID:       "tenant-456",
		SourceLanguage: "en",
		TargetLanguages: []string{"es", "fr"},
		Segments: []domain.SourceSegment{
			{Text: "Hello", StartMs: 0, EndMs: 1000},
		},
	}

	_, err := svc.Translate(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, 2, len(mockRep.translations))

	// IDs should be different
	assert.NotEqual(t, mockRep.translations[0].TranslationID, mockRep.translations[1].TranslationID)
	// Both should be non-empty
	assert.NotEmpty(t, mockRep.translations[0].TranslationID)
	assert.NotEmpty(t, mockRep.translations[1].TranslationID)
}

// TestTranslate_CreatedAtIsSet tests that CreatedAt timestamp is set
func TestTranslate_CreatedAtIsSet(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	beforeTime := time.Now()

	req := &domain.TranslateRequest{
		JobID:          "job-123",
		TenantID:       "tenant-456",
		SourceLanguage: "en",
		TargetLanguages: []string{"es"},
		Segments: []domain.SourceSegment{
			{Text: "Hello", StartMs: 0, EndMs: 1000},
		},
	}

	_, err := svc.Translate(context.Background(), req)

	afterTime := time.Now()

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRep.translations))

	createdAt := mockRep.translations[0].CreatedAt
	assert.True(t, createdAt.After(beforeTime) || createdAt.Equal(beforeTime))
	assert.True(t, createdAt.Before(afterTime) || createdAt.Equal(afterTime))
}

// TestTranslate_ProviderAttribute tests that provider is set correctly in saved translation
func TestTranslate_ProviderAttribute(t *testing.T) {
	mockProv := &mockProvider{}
	mockRep := &mockRepo{}
	svc := NewTranslationService(mockProv, mockRep)

	req := &domain.TranslateRequest{
		JobID:          "job-123",
		TenantID:       "tenant-456",
		SourceLanguage: "en",
		TargetLanguages: []string{"es"},
		Segments: []domain.SourceSegment{
			{Text: "Hello", StartMs: 0, EndMs: 1000},
		},
	}

	_, err := svc.Translate(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, 1, len(mockRep.translations))
	assert.Equal(t, "stub", mockRep.translations[0].Provider)
}
