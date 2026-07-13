package service

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// STTCorrector uses a fast LLM to fix transcription errors before the text
// is passed to the main LLM brain. It resolves a provider via ProviderCache
// with purpose "stt-correction", so tenants can assign a cheap/fast model.
type STTCorrector struct {
	providerCache *ProviderCache
	logger        *zap.Logger
}

func NewSTTCorrector(providerCache *ProviderCache, logger *zap.Logger) *STTCorrector {
	return &STTCorrector{
		providerCache: providerCache,
		logger:        logger.Named("stt-correction"),
	}
}

// Correct sends the raw STT text through a fast LLM to fix transcription
// errors. Context from the last 2 conversation turns is included so the
// model can use conversational context to disambiguate homophones.
// Returns the original text on timeout or error.
func (c *STTCorrector) Correct(ctx context.Context, session *ExecutionSession, text string) string {
	correctionCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	llm, model, _, err := c.providerCache.Resolve(correctionCtx, session.TenantID, "stt-correction")
	if err != nil {
		c.logger.Debug("no stt-correction provider configured, skipping", zap.Error(err))
		return text
	}

	var contextLines []string
	history := session.ConvHistory
	start := len(history) - 4
	if start < 0 {
		start = 0
	}
	for _, msg := range history[start:] {
		contextLines = append(contextLines, msg.Role+": "+msg.Content)
	}
	conversationContext := strings.Join(contextLines, "\n")

	messages := []provider.LLMMessage{
		{
			Role:    "system",
			Content: "Fix transcription errors in the user's speech. Output only the corrected text, nothing else. Preserve the user's intent and language. If the text looks correct, output it unchanged.",
		},
	}
	if conversationContext != "" {
		messages = append(messages, provider.LLMMessage{
			Role:    "user",
			Content: "Recent conversation context:\n" + conversationContext,
		})
		messages = append(messages, provider.LLMMessage{
			Role:    "assistant",
			Content: "I'll use this context to fix the next transcription.",
		})
	}
	messages = append(messages, provider.LLMMessage{
		Role:    "user",
		Content: "Fix this transcription: " + text,
	})

	chunks, err := llm.StreamCompletion(correctionCtx, messages, nil, provider.LLMConfig{
		Model:       model,
		Temperature: 0.0,
		MaxTokens:   256,
	})
	if err != nil {
		c.logger.Warn("correction LLM call failed", zap.Error(err))
		return text
	}

	var result strings.Builder
	for chunk := range chunks {
		if correctionCtx.Err() != nil {
			c.logger.Debug("correction timed out, using original")
			return text
		}
		switch chunk.Type {
		case provider.LLMChunkTextDelta:
			result.WriteString(chunk.Text)
		case provider.LLMChunkError:
			c.logger.Warn("correction chunk error", zap.Error(chunk.Error))
			return text
		}
	}

	corrected := strings.TrimSpace(result.String())
	if corrected == "" {
		return text
	}

	if corrected != text {
		c.logger.Info("STT corrected",
			zap.String("original", text),
			zap.String("corrected", corrected),
		)
	}

	return corrected
}
