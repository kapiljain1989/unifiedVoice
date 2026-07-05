package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

// executeOutputNodes processes output nodes to send results to the client.
// Output types: "text" (to TextOut channel), "voice" (TTS synthesis to audio), "end" (flow completion marker).
// Resolves source variables from session.Variables or falls back to static messages.
// This is called when output nodes exist in the graph and are not downstream of the LLM.
func (e *graphExecutionEngine) executeOutputNodes(ctx context.Context, session *ExecutionSession, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error {
	e.logger.Info("executeOutputNodes starting",
		zap.Int("output_count", len(session.Graph.OutputNodes)),
		zap.Bool("has_tts", session.TTSProvider != nil),
	)

	var lastTemplateVar string
	for _, pt := range session.Graph.PreTemplateNodes {
		if pt.OutputVariable != "" {
			lastTemplateVar = pt.OutputVariable
		}
	}

	for _, out := range session.Graph.OutputNodes {
		traceOut <- domain.OutTraceEvent{
			Type:      "trace",
			NodeID:    out.NodeID,
			NodeType:  "output_" + out.OutputType,
			Event:     "enter",
			Timestamp: time.Now().UnixMilli(),
		}
		start := time.Now()

		var text string
		srcVar := out.SourceVariable
		srcVar = strings.TrimPrefix(srcVar, "{{")
		srcVar = strings.TrimSuffix(srcVar, "}}")
		srcVar = strings.TrimSpace(srcVar)
		if srcVar != "" {
			if v, ok := session.Variables[srcVar]; ok {
				text, _ = v.(string)
			}
		}
		if text == "" && out.Message != "" {
			text = out.Message
		}
		if text == "" && lastTemplateVar != "" && out.OutputType == "voice" {
			if v, ok := session.Variables[lastTemplateVar]; ok {
				text, _ = v.(string)
			}
		}

		e.logger.Info("executing output node",
			zap.String("node_id", out.NodeID),
			zap.String("type", out.OutputType),
			zap.String("src_var", srcVar),
			zap.Int("text_len", len(text)),
		)

		switch out.OutputType {
		case "text":
			if session.TextOut != nil && text != "" {
				session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: text}
			}
		case "voice":
			if text != "" {
				e.streamTTSToClient(ctx, session, text, audioOut, traceOut)
			} else {
				e.logger.Warn("voice output skipped: no text", zap.String("node_id", out.NodeID), zap.String("src_var", srcVar))
			}
		case "end":
			if session.TextOut != nil && text != "" {
				session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: text}
			}
			session.FlowComplete = true
		}

		elapsed := int(time.Since(start).Milliseconds())
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     out.NodeID,
			NodeType:   "output_" + out.OutputType,
			Event:      "exit",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
	}

	return nil
}

// executeOutboundDial originates an outbound SIP call to a phone number with optional voice playback.
// Resolves phone number and voice content from session variables or outputs, synthesizes TTS if needed,
// and sends a call request to the voice gateway.
// Used in campaign mode to call lists of numbers with agent responses.
//
// Voice source resolution order:
//   1. dialCfg.VoiceSource variable (if specified)
//   2. cached tts_audio (from LLM -> TTS pipeline)
//   3. llm_response (LLM output, synthesized on demand)
//   4. Voice output node message
//   5. Template output variable
func (e *graphExecutionEngine) executeOutboundDial(ctx context.Context, session *ExecutionSession, traceOut chan<- domain.OutTraceEvent) error {
	dialCfg := session.Graph.OutboundDialConfig
	node := session.Graph.OutboundDialNode

	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    node.ID,
		NodeType:  "outboundDial",
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()

	phoneNumber := dialCfg.PhoneNumber
	if dialCfg.PhoneNumberVariable != "" {
		if v, ok := session.Variables[dialCfg.PhoneNumberVariable]; ok {
			if s, ok := v.(string); ok && s != "" {
				phoneNumber = s
			}
		}
	}
	if strings.Contains(phoneNumber, "{{") {
		for k, v := range session.Variables {
			if s, ok := v.(string); ok {
				phoneNumber = strings.ReplaceAll(phoneNumber, "{{"+k+"}}", s)
			}
		}
		phoneNumber = strings.TrimSpace(phoneNumber)
	}
	if phoneNumber == "" {
		elapsed := int(time.Since(start).Milliseconds())
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     node.ID,
			NodeType:   "outboundDial",
			Event:      "exit",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return fmt.Errorf("no phone number for outbound dial")
	}

	var wavData []byte
	var voiceText string

	if dialCfg.VoiceSource != "" {
		if raw, ok := session.Variables[dialCfg.VoiceSource]; ok {
			switch v := raw.(type) {
			case []byte:
				wavData = v
				e.logger.Info("executeOutboundDial: using WAV from voice_source", zap.String("var", dialCfg.VoiceSource), zap.Int("wav_bytes", len(wavData)))
			case string:
				voiceText = v
			}
		}
	}

	if wavData == nil && voiceText == "" {
		if cached, ok := session.Variables["tts_audio"].([]byte); ok && len(cached) > 0 {
			wavData = cached
			e.logger.Info("executeOutboundDial: using cached tts_audio WAV", zap.Int("wav_bytes", len(wavData)))
		}
	}

	if wavData == nil && voiceText == "" {
		if v, ok := session.Variables["llm_response"].(string); ok && v != "" {
			voiceText = v
		}
	}
	if wavData == nil && voiceText == "" {
		for _, out := range session.Graph.OutputNodes {
			if out.OutputType != "voice" {
				continue
			}
			srcVar := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(out.SourceVariable, "{{"), "}}"))
			if srcVar != "" {
				if v, ok := session.Variables[srcVar]; ok {
					if s, _ := v.(string); s != "" {
						voiceText = s
						break
					}
				}
			}
			if out.Message != "" {
				voiceText = out.Message
				break
			}
		}
	}
	if wavData == nil && voiceText == "" {
		var lastTemplateVar string
		for _, pt := range session.Graph.PreTemplateNodes {
			if pt.OutputVariable != "" {
				lastTemplateVar = pt.OutputVariable
			}
		}
		if lastTemplateVar != "" {
			if v, ok := session.Variables[lastTemplateVar]; ok {
				voiceText, _ = v.(string)
			}
		}
	}
	if wavData == nil && voiceText == "" {
		return fmt.Errorf("no voice text for outbound dial")
	}
	if voiceText != "" {
		e.logger.Info("executeOutboundDial: voice text resolved", zap.Int("text_len", len(voiceText)), zap.String("text_preview", truncate(voiceText, 100)))
	}

	if wavData == nil {
		ttsProv := session.TTSProvider
		if ttsProv == nil {
			ttsProv = e.defaultTTSProvider
		}
		if ttsProv == nil {
			return fmt.Errorf("no TTS provider for outbound dial")
		}

		ttsConfig := provider.TTSConfig{
			Voice:      session.Graph.TTSConfig.Voice,
			Speed:      session.Graph.TTSConfig.Speed,
			Format:     session.Graph.TTSConfig.Format,
			SampleRate: 16000,
		}
		audioCh, err := ttsProv.Synthesize(ctx, voiceText, ttsConfig)
		if err != nil {
			return fmt.Errorf("TTS synthesis for dial: %w", err)
		}
		var pcm []byte
		for chunk := range audioCh {
			pcm = append(pcm, chunk...)
		}
		if len(pcm) == 0 {
			return fmt.Errorf("no audio generated for outbound dial")
		}
		wavData = BuildWAV(pcm, 16000, 1, 16)
	}

	callerID := dialCfg.CallerID
	if callerID == "" {
		callerID = "0000000000"
	}

	reqBody := map[string]string{
		"to":         phoneNumber,
		"from":       callerID,
		"mode":       "playback",
		"trunk_id":   dialCfg.TrunkID,
		"audio_data": base64.StdEncoding.EncodeToString(wavData),
	}

	body, _ := json.Marshal(reqBody)

	e.logger.Info("originating outbound call",
		zap.String("to", phoneNumber),
		zap.String("trunk_id", dialCfg.TrunkID),
		zap.Int("audio_bytes", len(wavData)),
	)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.gatewayURL+"/call", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("building gateway request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("gateway call: %w", err)
	}
	defer resp.Body.Close()

	var gwResp struct {
		Status     string `json:"status"`
		CallID     string `json:"call_id"`
		CallStatus string `json:"call_status"`
		Error      string `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&gwResp)

	elapsed := int(time.Since(start).Milliseconds())
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     node.ID,
		NodeType:   "outboundDial",
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}

	if session.TextOut != nil {
		statusMsg := fmt.Sprintf("Call to %s: %s", phoneNumber, gwResp.CallStatus)
		if gwResp.Error != "" {
			statusMsg += " (" + gwResp.Error + ")"
		}
		session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: statusMsg}
	}

	if gwResp.Status == "error" {
		return fmt.Errorf("call failed: %s", gwResp.Error)
	}
	return nil
}
