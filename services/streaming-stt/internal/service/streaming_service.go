package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
	"github.com/unifiedvoice/services/streaming-stt/internal/repository"
)

type sessionState struct {
	session      *domain.StreamSession
	provider     StreamingSTTProvider
	wordCount    int
	segmentCount int
	startedTime  time.Time
}

type ProviderConfig struct {
	Type    string
	BaseURL string
	Model   string
}

type StreamingService struct {
	repo           repository.SessionRepository
	providerConfig ProviderConfig
	agentEngineURL string
	diarizationURL string
	credResolver   *CredentialResolver
	sessions       map[string]*sessionState
	mu             sync.RWMutex
}

func NewStreamingService(repo repository.SessionRepository, cfg ProviderConfig, agentEngineURL, diarizationURL string, credResolver *CredentialResolver) *StreamingService {
	return &StreamingService{
		repo:           repo,
		providerConfig: cfg,
		agentEngineURL: agentEngineURL,
		diarizationURL: diarizationURL,
		credResolver:   credResolver,
		sessions:       make(map[string]*sessionState),
	}
}

func (s *StreamingService) StartSession(ctx context.Context, tenantID, userID, language string) (*domain.StreamSession, error) {
	sessionID := fmt.Sprintf("sess_%d", time.Now().UnixNano())

	var provider StreamingSTTProvider
	var providerName string

	if s.credResolver != nil {
		cred, err := s.credResolver.Resolve(ctx, tenantID, "stt")
		if err == nil {
			p, factoryErr := CreateStreamingProvider(cred.Provider, cred.APIKey, cred.BaseURL, cred.Model, language, sessionID, s.diarizationURL)
			if factoryErr == nil {
				provider = p
				providerName = cred.Provider
			}
		}
	}

	if provider == nil {
		providerName = s.providerConfig.Type
		switch s.providerConfig.Type {
		case "whisper":
			provider = NewWhisperProvider(s.providerConfig.BaseURL, s.providerConfig.Model)
		case "agent-engine":
			url := s.agentEngineURL
			if url == "" {
				url = s.providerConfig.BaseURL
			}
			provider = NewAgentEngineSTTProvider(url)
		case "whispercpp":
			url := s.providerConfig.BaseURL
			provider = NewWhisperCppProvider(url, language, "", s.diarizationURL, sessionID)
		case "indic-conformer":
			url := s.providerConfig.BaseURL
			if url == "" {
				url = "http://indic-stt:8200"
			}
			provider = NewIndicConformerProvider(url, language, s.diarizationURL, sessionID)
		default:
			provider = NewStubProvider()
		}
	}

	session := &domain.StreamSession{
		SessionID:    sessionID,
		TenantID:     tenantID,
		UserID:       userID,
		Language:     language,
		Provider:     providerName,
		Model:        "",
		Status:       domain.SessionActive,
		DurationMs:   0,
		WordCount:    0,
		SegmentCount: 0,
		StartedAt:    time.Now(),
		EndedAt:      nil,
	}

	// Save to database
	if err := s.repo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session in database: %w", err)
	}

	// Store in memory
	s.mu.Lock()
	s.sessions[sessionID] = &sessionState{
		session:      session,
		provider:     provider,
		wordCount:    0,
		segmentCount: 0,
		startedTime:  time.Now(),
	}
	s.mu.Unlock()

	return session, nil
}

func (s *StreamingService) ProcessAudioChunk(ctx context.Context, sessionID string, audioData []byte) (*domain.PartialResult, *domain.FinalResult, error) {
	s.mu.RLock()
	state, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if !ok {
		return nil, nil, fmt.Errorf("session not found: %s", sessionID)
	}

	// Call provider to process chunk
	partial, final, err := state.provider.ProcessChunk(ctx, audioData, state.session.Language)
	if err != nil {
		return nil, nil, fmt.Errorf("provider error: %w", err)
	}

	// Update counters if final result exists
	if final != nil {
		state.segmentCount++
		// Estimate word count (simplified: assume ~5 words per segment on average)
		state.wordCount += 5
	}

	return partial, final, nil
}

func (s *StreamingService) EndSession(ctx context.Context, sessionID string) (*domain.SessionEnd, error) {
	s.mu.Lock()
	state, ok := s.sessions[sessionID]
	s.mu.Unlock()

	if !ok {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	// Compute duration
	duration := time.Since(state.startedTime)
	durationMs := duration.Milliseconds()

	// Update session
	now := time.Now()
	state.session.Status = domain.SessionEnded
	state.session.DurationMs = durationMs
	state.session.WordCount = state.wordCount
	state.session.SegmentCount = state.segmentCount
	state.session.EndedAt = &now

	// Save to database
	if err := s.repo.Update(ctx, state.session); err != nil {
		return nil, fmt.Errorf("failed to update session in database: %w", err)
	}

	// Remove from memory
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()

	// Reset provider
	state.provider.Reset()

	return &domain.SessionEnd{
		Type:         "session_end",
		DurationMs:   durationMs,
		WordCount:    state.wordCount,
		SegmentCount: state.segmentCount,
	}, nil
}
