package service

import (
	"context"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// SpeculativePrefetch starts LLM inference on strong partial STT results
// and reuses the response if the final text closely matches. This reduces
// perceived latency by overlapping STT finalization with LLM processing.
//
// Only recommended for high-accuracy STT providers where partial→final
// accuracy is >90%. Doubles LLM cost on miss.
type SpeculativePrefetch struct {
	mu            sync.Mutex
	activePartial string
	activeCancel  context.CancelFunc
	activeResult  chan prefetchResult
	logger        *zap.Logger
}

type prefetchResult struct {
	text     string
	chunks   []provider.LLMChunk
	complete bool
}

func NewSpeculativePrefetch(logger *zap.Logger) *SpeculativePrefetch {
	return &SpeculativePrefetch{
		logger: logger.Named("prefetch"),
	}
}

// MaybePrefetch evaluates a partial STT result and starts speculative LLM
// inference if the partial is strong enough (>3 words, high confidence).
// Cancels any previous speculative call.
func (s *SpeculativePrefetch) MaybePrefetch(
	ctx context.Context,
	session *ExecutionSession,
	partialText string,
	confidence float64,
) {
	words := strings.Fields(partialText)
	if len(words) < 4 || confidence < 0.8 {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.activeCancel != nil {
		s.activeCancel()
	}

	specCtx, cancel := context.WithCancel(ctx)
	resultCh := make(chan prefetchResult, 1)

	s.activePartial = partialText
	s.activeCancel = cancel
	s.activeResult = resultCh

	go s.runPrefetch(specCtx, session, partialText, resultCh)
}

func (s *SpeculativePrefetch) runPrefetch(
	ctx context.Context,
	session *ExecutionSession,
	text string,
	resultCh chan<- prefetchResult,
) {
	defer close(resultCh)

	if session.LLMProvider == nil {
		return
	}

	messages := buildConversationMessages(session, text)

	chunks, err := session.LLMProvider.StreamCompletion(ctx, messages, nil, provider.LLMConfig{
		Model:       session.Graph.LLMConfig.Model,
		Temperature: session.Graph.LLMConfig.Temperature,
		MaxTokens:   session.Graph.LLMConfig.MaxTokens,
	})
	if err != nil {
		s.logger.Debug("prefetch LLM call failed", zap.Error(err))
		return
	}

	var collected []provider.LLMChunk
	var fullText strings.Builder
	for chunk := range chunks {
		if ctx.Err() != nil {
			return
		}
		collected = append(collected, chunk)
		if chunk.Type == provider.LLMChunkTextDelta {
			fullText.WriteString(chunk.Text)
		}
	}

	resultCh <- prefetchResult{
		text:     fullText.String(),
		chunks:   collected,
		complete: true,
	}
}

// ResolveFinal checks if a completed STT final text is close enough to the
// speculative partial to reuse the prefetched LLM response.
// Returns the prefetched chunks if reusable, nil otherwise.
func (s *SpeculativePrefetch) ResolveFinal(finalText string) []provider.LLMChunk {
	s.mu.Lock()
	partial := s.activePartial
	resultCh := s.activeResult
	cancelFn := s.activeCancel
	s.activePartial = ""
	s.activeCancel = nil
	s.activeResult = nil
	s.mu.Unlock()

	if partial == "" || resultCh == nil {
		return nil
	}

	if wordOverlap(partial, finalText) < 0.9 {
		if cancelFn != nil {
			cancelFn()
		}
		s.logger.Debug("prefetch miss — text diverged",
			zap.String("partial", partial),
			zap.String("final", finalText),
		)
		return nil
	}

	select {
	case result, ok := <-resultCh:
		if ok && result.complete {
			s.logger.Info("prefetch hit — reusing LLM response",
				zap.String("partial", partial),
				zap.String("final", finalText),
			)
			return result.chunks
		}
	default:
	}

	if cancelFn != nil {
		cancelFn()
	}
	return nil
}

// Cancel discards any active prefetch without waiting.
func (s *SpeculativePrefetch) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeCancel != nil {
		s.activeCancel()
		s.activePartial = ""
		s.activeCancel = nil
		s.activeResult = nil
	}
}

func buildConversationMessages(session *ExecutionSession, userText string) []provider.LLMMessage {
	var messages []provider.LLMMessage
	if session.Graph.LLMConfig.SystemPrompt != "" {
		messages = append(messages, provider.LLMMessage{
			Role:    "system",
			Content: session.Graph.LLMConfig.SystemPrompt,
		})
	}
	for _, msg := range session.ConvHistory {
		messages = append(messages, provider.LLMMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	messages = append(messages, provider.LLMMessage{
		Role:    "user",
		Content: userText,
	})
	return messages
}

// wordOverlap computes the fraction of words in a that also appear in b.
func wordOverlap(a, b string) float64 {
	wordsA := strings.Fields(strings.ToLower(a))
	wordsB := strings.Fields(strings.ToLower(b))
	if len(wordsA) == 0 {
		return 0
	}
	bSet := make(map[string]bool, len(wordsB))
	for _, w := range wordsB {
		bSet[w] = true
	}
	matches := 0
	for _, w := range wordsA {
		if bSet[w] {
			matches++
		}
	}
	return float64(matches) / float64(len(wordsA))
}
