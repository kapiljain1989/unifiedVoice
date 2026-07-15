package service

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// runTTSPipeline processes sentences from the LLM into audio via TTS.
// For each sentence, creates a cancellable context (for barge-in support) and synthesizes audio.
// Supports interruption: if the user speaks while TTS is playing, the context is cancelled mid-sentence.
//
// Pipeline:
//   LLM tokens -> sentence splitter -> TTS synthesis -> audio chunks -> WebSocket/speaker
func (e *graphExecutionEngine) runTTSPipeline(
	ctx context.Context,
	session *ExecutionSession,
	sentenceIn <-chan string,
	audioOut chan<- []byte,
	traceOut chan<- domain.OutTraceEvent,
) {
	var carryover string
	for sentence := range sentenceIn {
		select {
		case <-ctx.Done():
			return
		default:
		}

		sentence = strings.TrimSpace(sentence)
		if len(sentence) < 3 {
			carryover += sentence + " "
			continue
		}
		if carryover != "" {
			sentence = carryover + sentence
			carryover = ""
		}

		ttsCtx, ttsCancel := context.WithCancel(ctx)
		session.BargeInCancel = ttsCancel

		e.streamTTSToClient(ttsCtx, session, sentence, audioOut, traceOut)

		ttsCancel()
	}
	if carryover = strings.TrimSpace(carryover); carryover != "" {
		e.streamTTSToClient(ctx, session, carryover, audioOut, traceOut)
	}
}

// streamTTSToClient synthesizes text to speech and streams audio chunks to the client.
// Handles TTS provider initialization, captures first-byte latency, and supports WAV accumulation for campaign mode.
// Emits trace events for monitoring TTS performance.
func (e *graphExecutionEngine) streamTTSToClient(ctx context.Context, session *ExecutionSession, text string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) {
	if session.TTSProvider == nil {
		e.logger.Warn("streamTTSToClient: no TTS provider")
		return
	}
	e.logger.Info("streamTTSToClient starting", zap.Int("text_len", len(text)))

	select {
	case traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    session.Graph.TTSNode.ID,
		NodeType:  string(domain.NodeTTS),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}:
	default:
	}

	start := time.Now()
	ttsConfig := provider.TTSConfig{
		Voice:      session.Graph.TTSConfig.Voice,
		Speed:      session.Graph.TTSConfig.Speed,
		Format:     session.Graph.TTSConfig.Format,
		SampleRate: 16000,
		Language:   session.Graph.TTSConfig.Language,
	}

	audioCh, err := session.TTSProvider.Synthesize(ctx, text, ttsConfig)
	if err != nil {
		e.logger.Error("TTS synthesis failed", zap.Error(err))
		return
	}

	firstByte := true
	for chunk := range audioCh {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if firstByte {
			session.CurrentTurn.TTSFirstByte = time.Now()
			firstByte = false
		}

		if session.Graph.TTSConfig.OutputMode == "wav" {
			session.ttsAudioMu.Lock()
			session.TTSAudio = append(session.TTSAudio, chunk...)
			session.ttsAudioMu.Unlock()
		}

		select {
		case audioOut <- chunk:
		case <-ctx.Done():
			return
		}
	}

	elapsed := int(time.Since(start).Milliseconds())
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     session.Graph.TTSNode.ID,
		NodeType:   string(domain.NodeTTS),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}:
	default:
	}
}
