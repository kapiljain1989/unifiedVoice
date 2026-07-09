package service

import (
	"context"
	"errors"
	"testing"

	"github.com/unifiedvoice/services/diarization/internal/domain"
)

// Mock implementations of DiarizationProvider and DiarizationRepository
type mockDiarizationProvider struct {
	segments []domain.SpeakerSegment
	err      error
}

func (m *mockDiarizationProvider) Diarize(ctx context.Context, audioData []byte, expectedSpeakers int, audioDurationMs int64) ([]domain.SpeakerSegment, error) {
	return m.segments, m.err
}

type mockDiarizationRepo struct {
	created *domain.DiarizationResult
	err     error
}

func (m *mockDiarizationRepo) Create(ctx context.Context, result *domain.DiarizationResult) error {
	m.created = result
	return m.err
}

func (m *mockDiarizationRepo) GetByJobID(ctx context.Context, tenantID, jobID string) (*domain.DiarizationResult, error) {
	return nil, nil
}

func TestDiarize_Success(t *testing.T) {
	// Arrange
	segments := []domain.SpeakerSegment{
		{
			SpeakerID:  "Speaker_1",
			StartMs:    0,
			EndMs:      10000,
			Confidence: 0.85,
		},
		{
			SpeakerID:  "Speaker_2",
			StartMs:    10500,
			EndMs:      20500,
			Confidence: 0.85,
		},
	}

	provider := &mockDiarizationProvider{
		segments: segments,
		err:      nil,
	}
	repo := &mockDiarizationRepo{
		created: nil,
		err:     nil,
	}

	service := NewDiarizationService(provider, repo, nil)

	// Act
	result, err := service.Diarize(context.Background(), "job123", "tenant123", "", 30000, 2)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if result.JobID != "job123" {
		t.Errorf("expected JobID 'job123', got '%s'", result.JobID)
	}

	if result.TenantID != "tenant123" {
		t.Errorf("expected TenantID 'tenant123', got '%s'", result.TenantID)
	}

	if result.SpeakerCount != 2 {
		t.Errorf("expected SpeakerCount 2, got %d", result.SpeakerCount)
	}

	if len(result.Segments) != 2 {
		t.Errorf("expected 2 segments, got %d", len(result.Segments))
	}

	if result.Segments[0].SpeakerID != "Speaker_1" {
		t.Errorf("expected first segment SpeakerID 'Speaker_1', got '%s'", result.Segments[0].SpeakerID)
	}

	if result.Segments[1].SpeakerID != "Speaker_2" {
		t.Errorf("expected second segment SpeakerID 'Speaker_2', got '%s'", result.Segments[1].SpeakerID)
	}

	// Verify repo.Create was called with the result
	if repo.created == nil {
		t.Fatal("expected repo.Create to be called with the result")
	}

	if repo.created.JobID != "job123" {
		t.Errorf("expected repo.Create called with JobID 'job123', got '%s'", repo.created.JobID)
	}
}

func TestDiarize_ProviderError(t *testing.T) {
	// Arrange
	providerErr := errors.New("provider diarization failed")
	provider := &mockDiarizationProvider{
		segments: nil,
		err:      providerErr,
	}
	repo := &mockDiarizationRepo{
		created: nil,
		err:     nil,
	}

	service := NewDiarizationService(provider, repo, nil)

	// Act
	result, err := service.Diarize(context.Background(), "job123", "tenant123", "", 30000, 2)

	// Assert
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if !errors.Is(err, providerErr) {
		t.Errorf("expected error to contain providerErr, got %v", err)
	}

	// Verify repo.Create was NOT called
	if repo.created != nil {
		t.Errorf("expected repo.Create to NOT be called when provider fails")
	}
}

func TestDiarize_RepoError(t *testing.T) {
	// Arrange
	segments := []domain.SpeakerSegment{
		{
			SpeakerID:  "Speaker_1",
			StartMs:    0,
			EndMs:      10000,
			Confidence: 0.85,
		},
	}

	repoErr := errors.New("database connection failed")
	provider := &mockDiarizationProvider{
		segments: segments,
		err:      nil,
	}
	repo := &mockDiarizationRepo{
		created: nil,
		err:     repoErr,
	}

	service := NewDiarizationService(provider, repo, nil)

	// Act
	result, err := service.Diarize(context.Background(), "job123", "tenant123", "", 30000, 2)

	// Assert
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if !errors.Is(err, repoErr) {
		t.Errorf("expected error to contain repoErr, got %v", err)
	}

	// Verify repo.Create was called (but returned error)
	if repo.created == nil {
		t.Fatal("expected repo.Create to be called even though it returns error")
	}
}

func TestStubProvider_TwoSpeakers(t *testing.T) {
	// Arrange
	provider := NewStubProvider()

	// Act
	segments, err := provider.Diarize(context.Background(), nil, 2, 30000)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(segments) < 1 {
		t.Fatalf("expected segments, got %d", len(segments))
	}

	// Verify alternating Speaker_1 and Speaker_2
	expectedSpeakers := []string{"Speaker_1", "Speaker_2", "Speaker_1", "Speaker_2"}
	for i, segment := range segments {
		if i >= len(expectedSpeakers) {
			break
		}
		if segment.SpeakerID != expectedSpeakers[i] {
			t.Errorf("segment %d: expected SpeakerID '%s', got '%s'", i, expectedSpeakers[i], segment.SpeakerID)
		}

		// Verify timing: each segment should be ~10s with 500ms gaps
		if segment.Confidence != 0.85 {
			t.Errorf("segment %d: expected Confidence 0.85, got %f", i, segment.Confidence)
		}
	}

	// Verify first segment starts at 0
	if segments[0].StartMs != 0 {
		t.Errorf("expected first segment StartMs 0, got %d", segments[0].StartMs)
	}

	// Verify last segment ends at or before duration
	lastSegment := segments[len(segments)-1]
	if lastSegment.EndMs > 30000 {
		t.Errorf("expected last segment EndMs <= 30000, got %d", lastSegment.EndMs)
	}
}

func TestStubProvider_DefaultSpeakers(t *testing.T) {
	// Arrange
	provider := NewStubProvider()

	// Act - use expectedSpeakers=0 to trigger default to 2
	segments, err := provider.Diarize(context.Background(), nil, 0, 20000)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(segments) < 1 {
		t.Fatalf("expected segments, got %d", len(segments))
	}

	// Verify it defaults to 2 speakers (alternating Speaker_1 and Speaker_2)
	hasSpeak1 := false
	hasSpeak2 := false
	for _, segment := range segments {
		if segment.SpeakerID == "Speaker_1" {
			hasSpeak1 = true
		}
		if segment.SpeakerID == "Speaker_2" {
			hasSpeak2 = true
		}
	}

	if !hasSpeak1 || !hasSpeak2 {
		t.Errorf("expected both Speaker_1 and Speaker_2, got Speaker_1=%v, Speaker_2=%v", hasSpeak1, hasSpeak2)
	}
}

func TestStubProvider_ThreeSpeakers(t *testing.T) {
	// Arrange
	provider := NewStubProvider()

	// Act
	segments, err := provider.Diarize(context.Background(), nil, 3, 35000)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(segments) < 1 {
		t.Fatalf("expected segments, got %d", len(segments))
	}

	// Verify rotating Speaker_1, Speaker_2, Speaker_3, Speaker_1, ...
	expectedSpeakers := []string{"Speaker_1", "Speaker_2", "Speaker_3", "Speaker_1", "Speaker_2"}
	for i, segment := range segments {
		if i >= len(expectedSpeakers) {
			break
		}
		if segment.SpeakerID != expectedSpeakers[i] {
			t.Errorf("segment %d: expected SpeakerID '%s', got '%s'", i, expectedSpeakers[i], segment.SpeakerID)
		}
	}

	// Verify confidence
	for i, segment := range segments {
		if segment.Confidence != 0.85 {
			t.Errorf("segment %d: expected Confidence 0.85, got %f", i, segment.Confidence)
		}
	}
}

func TestStubProvider_ZeroDuration(t *testing.T) {
	// Arrange
	provider := NewStubProvider()

	// Act
	segments, err := provider.Diarize(context.Background(), nil, 2, 0)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(segments) != 0 {
		t.Errorf("expected 0 segments for zero duration, got %d", len(segments))
	}
}

func TestStubProvider_ShortAudio(t *testing.T) {
	// Arrange
	provider := NewStubProvider()

	// Act - 5000ms is shorter than the 10s segment duration
	segments, err := provider.Diarize(context.Background(), nil, 2, 5000)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should have exactly 1 segment (5000ms < 10000ms)
	if len(segments) != 1 {
		t.Errorf("expected 1 segment for 5000ms audio, got %d", len(segments))
	}

	if segments[0].SpeakerID != "Speaker_1" {
		t.Errorf("expected Speaker_1, got '%s'", segments[0].SpeakerID)
	}

	if segments[0].StartMs != 0 {
		t.Errorf("expected StartMs 0, got %d", segments[0].StartMs)
	}

	if segments[0].EndMs != 5000 {
		t.Errorf("expected EndMs 5000, got %d", segments[0].EndMs)
	}

	if segments[0].Confidence != 0.85 {
		t.Errorf("expected Confidence 0.85, got %f", segments[0].Confidence)
	}
}
