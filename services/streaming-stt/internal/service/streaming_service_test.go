package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

// Mock repository implementation
type mockSessionRepo struct {
	sessions  []*domain.StreamSession
	createErr error
	updateErr error
}

func (m *mockSessionRepo) Create(ctx context.Context, s *domain.StreamSession) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.sessions = append(m.sessions, s)
	return nil
}

func (m *mockSessionRepo) Update(ctx context.Context, s *domain.StreamSession) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	for i, existing := range m.sessions {
		if existing.SessionID == s.SessionID {
			m.sessions[i] = s
			break
		}
	}
	return nil
}

// TestStartSession_Success tests starting a session with valid parameters
func TestStartSession_Success(t *testing.T) {
	repo := &mockSessionRepo{}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	session, err := service.StartSession(ctx, "tenant_123", "user_456", "en")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if session == nil {
		t.Fatal("expected non-nil session")
	}

	// Verify session properties
	if !strings.HasPrefix(session.SessionID, "sess_") {
		t.Errorf("expected session ID to start with 'sess_', got %s", session.SessionID)
	}

	if session.Status != domain.SessionActive {
		t.Errorf("expected status %q, got %q", domain.SessionActive, session.Status)
	}

	if session.TenantID != "tenant_123" {
		t.Errorf("expected tenant_id 'tenant_123', got %q", session.TenantID)
	}

	if session.UserID != "user_456" {
		t.Errorf("expected user_id 'user_456', got %q", session.UserID)
	}

	if session.Language != "en" {
		t.Errorf("expected language 'en', got %q", session.Language)
	}

	if session.Provider != "stub" {
		t.Errorf("expected provider 'stub', got %q", session.Provider)
	}

	// Verify session was stored in repository
	if len(repo.sessions) != 1 {
		t.Errorf("expected 1 session in repo, got %d", len(repo.sessions))
	}

	if repo.sessions[0].SessionID != session.SessionID {
		t.Errorf("session in repo does not match returned session")
	}
}

// TestStartSession_RepoError tests error propagation from repository
func TestStartSession_RepoError(t *testing.T) {
	repo := &mockSessionRepo{
		createErr: errors.New("database connection failed"),
	}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	session, err := service.StartSession(ctx, "tenant_123", "user_456", "en")

	if err == nil {
		t.Fatal("expected error from repository, got nil")
	}

	if session != nil {
		t.Errorf("expected nil session on error, got %v", session)
	}

	if !strings.Contains(err.Error(), "database connection failed") {
		t.Errorf("expected error message to contain 'database connection failed', got %q", err.Error())
	}
}

// TestProcessAudioChunk_PartialResult tests processing a single audio chunk
func TestProcessAudioChunk_PartialResult(t *testing.T) {
	repo := &mockSessionRepo{}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	// Start session
	session, err := service.StartSession(ctx, "tenant_123", "user_456", "en")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}

	// Process one audio chunk
	audioData := []byte("audio_chunk_1")
	partial, final, err := service.ProcessAudioChunk(ctx, session.SessionID, audioData)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if partial == nil {
		t.Fatal("expected non-nil partial result")
	}

	if final != nil {
		t.Errorf("expected nil final result for first chunk, got %v", final)
	}

	if partial.Text != "Processing audio..." {
		t.Errorf("expected partial text 'Processing audio...', got %q", partial.Text)
	}

	if partial.Confidence != 0.85 {
		t.Errorf("expected partial confidence 0.85, got %f", partial.Confidence)
	}
}

// TestProcessAudioChunk_FinalResult tests processing 5 audio chunks to trigger final result
func TestProcessAudioChunk_FinalResult(t *testing.T) {
	repo := &mockSessionRepo{}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	// Start session
	session, err := service.StartSession(ctx, "tenant_123", "user_456", "en")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}

	// Process 4 chunks (should not trigger final result)
	for i := 1; i <= 4; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_%d", i))
		partial, final, err := service.ProcessAudioChunk(ctx, session.SessionID, audioData)

		if err != nil {
			t.Fatalf("chunk %d: expected no error, got %v", i, err)
		}

		if partial == nil {
			t.Fatalf("chunk %d: expected non-nil partial result", i)
		}

		if final != nil {
			t.Fatalf("chunk %d: expected nil final result, got %v", i, final)
		}
	}

	// Process 5th chunk (should trigger final result)
	audioData := []byte("audio_chunk_5")
	partial, final, err := service.ProcessAudioChunk(ctx, session.SessionID, audioData)

	if err != nil {
		t.Fatalf("chunk 5: expected no error, got %v", err)
	}

	if partial == nil {
		t.Fatal("chunk 5: expected non-nil partial result")
	}

	if final == nil {
		t.Fatal("chunk 5: expected non-nil final result")
	}

	if !strings.Contains(final.Text, "segment") {
		t.Errorf("chunk 5: expected final text to contain 'segment', got %q", final.Text)
	}

	if final.Confidence != 0.90 {
		t.Errorf("chunk 5: expected final confidence 0.90, got %f", final.Confidence)
	}
}

// TestProcessAudioChunk_InvalidSession tests error handling for non-existent session
func TestProcessAudioChunk_InvalidSession(t *testing.T) {
	repo := &mockSessionRepo{}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	audioData := []byte("audio_chunk")
	partial, final, err := service.ProcessAudioChunk(ctx, "invalid_session_id", audioData)

	if err == nil {
		t.Fatal("expected error for invalid session, got nil")
	}

	if partial != nil {
		t.Errorf("expected nil partial result on error, got %v", partial)
	}

	if final != nil {
		t.Errorf("expected nil final result on error, got %v", final)
	}

	if !strings.Contains(err.Error(), "session not found") {
		t.Errorf("expected error message to contain 'session not found', got %q", err.Error())
	}
}

// TestEndSession_Success tests ending a session successfully
func TestEndSession_Success(t *testing.T) {
	repo := &mockSessionRepo{}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	// Start session
	session, err := service.StartSession(ctx, "tenant_123", "user_456", "en")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}

	// Process a chunk to trigger final result
	for i := 0; i < 5; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_%d", i+1))
		_, _, _ = service.ProcessAudioChunk(ctx, session.SessionID, audioData)
	}

	// End session
	sessionEnd, err := service.EndSession(ctx, session.SessionID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if sessionEnd == nil {
		t.Fatal("expected non-nil SessionEnd")
	}

	if sessionEnd.Type != "session_end" {
		t.Errorf("expected type 'session_end', got %q", sessionEnd.Type)
	}

	if sessionEnd.SegmentCount != 1 {
		t.Errorf("expected 1 segment, got %d", sessionEnd.SegmentCount)
	}

	if sessionEnd.WordCount != 5 {
		t.Errorf("expected word count 5, got %d", sessionEnd.WordCount)
	}

	// Verify session was removed from memory
	_, final, err := service.ProcessAudioChunk(ctx, session.SessionID, []byte("data"))
	if err == nil || final != nil {
		t.Error("expected error when processing chunk after session end")
	}

	// Verify session status in repository
	if len(repo.sessions) != 1 {
		t.Errorf("expected 1 session in repo, got %d", len(repo.sessions))
	}

	if repo.sessions[0].Status != domain.SessionEnded {
		t.Errorf("expected status %q, got %q", domain.SessionEnded, repo.sessions[0].Status)
	}
}

// TestEndSession_InvalidSession tests error handling for non-existent session
func TestEndSession_InvalidSession(t *testing.T) {
	repo := &mockSessionRepo{}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	sessionEnd, err := service.EndSession(ctx, "invalid_session_id")

	if err == nil {
		t.Fatal("expected error for invalid session, got nil")
	}

	if sessionEnd != nil {
		t.Errorf("expected nil SessionEnd on error, got %v", sessionEnd)
	}

	if !strings.Contains(err.Error(), "session not found") {
		t.Errorf("expected error message to contain 'session not found', got %q", err.Error())
	}
}

// TestEndSession_RepoError tests error propagation from repository during EndSession
func TestEndSession_RepoError(t *testing.T) {
	repo := &mockSessionRepo{
		updateErr: errors.New("database update failed"),
	}
	service := NewStreamingService(repo, ProviderConfig{Type: "stub"})
	ctx := context.Background()

	// Start session
	session, err := service.StartSession(ctx, "tenant_123", "user_456", "en")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}

	// End session with repo error
	sessionEnd, err := service.EndSession(ctx, session.SessionID)

	if err == nil {
		t.Fatal("expected error from repository, got nil")
	}

	if sessionEnd != nil {
		t.Errorf("expected nil SessionEnd on error, got %v", sessionEnd)
	}

	if !strings.Contains(err.Error(), "database update failed") {
		t.Errorf("expected error message to contain 'database update failed', got %q", err.Error())
	}
}

// TestStubProvider_PartialEveryChunk tests that stub provider returns partial result on every chunk
func TestStubProvider_PartialEveryChunk(t *testing.T) {
	provider := NewStubProvider()
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_%d", i))
		partial, _, err := provider.ProcessChunk(ctx, audioData, "en")

		if err != nil {
			t.Fatalf("chunk %d: expected no error, got %v", i, err)
		}

		if partial == nil {
			t.Fatalf("chunk %d: expected non-nil partial result", i)
		}

		if partial.Type != "partial" {
			t.Errorf("chunk %d: expected type 'partial', got %q", i, partial.Type)
		}
	}
}

// TestStubProvider_FinalEvery5thChunk tests that stub provider returns final result every 5 chunks
func TestStubProvider_FinalEvery5thChunk(t *testing.T) {
	provider := NewStubProvider()
	ctx := context.Background()

	finalCount := 0
	expectedSegments := []int{1, 2}

	for i := 1; i <= 10; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_%d", i))
		partial, final, err := provider.ProcessChunk(ctx, audioData, "en")

		if err != nil {
			t.Fatalf("chunk %d: expected no error, got %v", i, err)
		}

		if partial == nil {
			t.Fatalf("chunk %d: expected non-nil partial result", i)
		}

		if i%5 == 0 {
			if final == nil {
				t.Fatalf("chunk %d: expected non-nil final result", i)
			}

			if final.Type != "final" {
				t.Errorf("chunk %d: expected type 'final', got %q", i, final.Type)
			}

			expectedSegmentNum := expectedSegments[finalCount]
			if final.SegmentIndex != expectedSegmentNum-1 {
				t.Errorf("chunk %d: expected segment index %d, got %d", i, expectedSegmentNum-1, final.SegmentIndex)
			}

			// Check timing
			expectedStartMs := int64((expectedSegmentNum - 1) * 5000)
			expectedEndMs := int64(expectedSegmentNum * 5000)

			if final.StartMs != expectedStartMs {
				t.Errorf("chunk %d: expected StartMs %d, got %d", i, expectedStartMs, final.StartMs)
			}

			if final.EndMs != expectedEndMs {
				t.Errorf("chunk %d: expected EndMs %d, got %d", i, expectedEndMs, final.EndMs)
			}

			finalCount++
		} else {
			if final != nil {
				t.Errorf("chunk %d: expected nil final result, got %v", i, final)
			}
		}
	}

	if finalCount != 2 {
		t.Errorf("expected 2 final results, got %d", finalCount)
	}
}

// TestStubProvider_Reset tests that stub provider resets state correctly
func TestStubProvider_Reset(t *testing.T) {
	provider := NewStubProvider()
	ctx := context.Background()

	// Process 7 chunks
	for i := 1; i <= 7; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_%d", i))
		_, _, _ = provider.ProcessChunk(ctx, audioData, "en")
	}

	// Reset
	provider.Reset()

	// Process 5 more chunks
	for i := 1; i <= 5; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_after_reset_%d", i))
		partial, final, err := provider.ProcessChunk(ctx, audioData, "en")

		if err != nil {
			t.Fatalf("chunk %d after reset: expected no error, got %v", i, err)
		}

		if i == 5 {
			if final == nil {
				t.Fatal("chunk 5 after reset: expected non-nil final result")
			}

			// After reset, the 5th chunk should be segment 1 (index 0), not segment 3 (index 2)
			if final.SegmentIndex != 0 {
				t.Errorf("chunk 5 after reset: expected segment index 0, got %d", final.SegmentIndex)
			}

			if final.StartMs != 0 {
				t.Errorf("chunk 5 after reset: expected StartMs 0, got %d", final.StartMs)
			}

			if final.EndMs != 5000 {
				t.Errorf("chunk 5 after reset: expected EndMs 5000, got %d", final.EndMs)
			}

			if !strings.Contains(final.Text, "segment 1") {
				t.Errorf("chunk 5 after reset: expected text to contain 'segment 1', got %q", final.Text)
			}
		}

		if partial == nil {
			t.Fatalf("chunk %d after reset: expected non-nil partial result", i)
		}
	}
}

// TestStubProvider_PartialText verifies partial result properties
func TestStubProvider_PartialText(t *testing.T) {
	provider := NewStubProvider()
	ctx := context.Background()

	audioData := []byte("test_audio")
	partial, _, err := provider.ProcessChunk(ctx, audioData, "en")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if partial == nil {
		t.Fatal("expected non-nil partial result")
	}

	if partial.Type != "partial" {
		t.Errorf("expected type 'partial', got %q", partial.Type)
	}

	if partial.Text != "Processing audio..." {
		t.Errorf("expected text 'Processing audio...', got %q", partial.Text)
	}

	if partial.Confidence != 0.85 {
		t.Errorf("expected confidence 0.85, got %f", partial.Confidence)
	}
}

// TestStubProvider_FinalText verifies final result properties match expected pattern
func TestStubProvider_FinalText(t *testing.T) {
	provider := NewStubProvider()
	ctx := context.Background()

	var final *domain.FinalResult
	var err error

	// Process 5 chunks to trigger final result
	for i := 1; i <= 5; i++ {
		audioData := []byte(fmt.Sprintf("audio_chunk_%d", i))
		_, final, err = provider.ProcessChunk(ctx, audioData, "en")

		if err != nil {
			t.Fatalf("chunk %d: expected no error, got %v", i, err)
		}

		// The 5th chunk should return final result
		if i == 5 {
			break
		}
	}

	if final == nil {
		t.Fatal("expected non-nil final result")
	}

	if final.Type != "final" {
		t.Errorf("expected type 'final', got %q", final.Type)
	}

	// Verify text matches pattern "Streaming transcription segment N."
	expectedPattern := "Streaming transcription segment"
	if !strings.Contains(final.Text, expectedPattern) {
		t.Errorf("expected text to match pattern with '%s', got %q", expectedPattern, final.Text)
	}

	if !strings.HasSuffix(final.Text, ".") {
		t.Errorf("expected text to end with period, got %q", final.Text)
	}

	if final.Confidence != 0.90 {
		t.Errorf("expected confidence 0.90, got %f", final.Confidence)
	}
}
