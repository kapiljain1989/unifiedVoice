package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

const (
	icSampleRate     = 16000
	icBytesPerSample = 2

	icWindowSec    = 8
	icWindowBytes  = icSampleRate * icBytesPerSample * icWindowSec
	icOverlapSec   = 1
	icOverlapBytes = icSampleRate * icBytesPerSample * icOverlapSec

	icSilenceRMS     = 300
	icEndpointChunks = 8
	icSilenceSkip    = 12
	icInferMs        = 1500
	icMinBufferSec   = 2.5
)

type IndicConformerProvider struct {
	serverURL      string
	diarizationURL string
	sessionID      string
	language       string
	mu             sync.Mutex
	httpClient     *http.Client

	audioBuffer []byte
	hasSpeech   bool
	silChunks   int

	done      chan struct{}
	started   bool
	inferring bool
	bufferGen uint64

	partialText     string
	lastPartialSent string
	lastFinalText   string
	finalQueue      []*domain.FinalResult
	segmentCount    int

	lastCommitAudio []byte
}

func NewIndicConformerProvider(serverURL, language, diarizationURL, sessionID string) *IndicConformerProvider {
	if language == "" || language == "auto" {
		language = "hi"
	}
	return &IndicConformerProvider{
		serverURL:      serverURL,
		diarizationURL: diarizationURL,
		sessionID:      sessionID,
		language:       language,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type indicConformerResponse struct {
	Text           string `json:"text"`
	Language       string `json:"language"`
	AudioDurationMs int   `json:"audio_duration_ms"`
	ProcessingMs   int    `json:"processing_ms"`
	InferenceMs    int    `json:"inference_ms"`
}

func (p *IndicConformerProvider) ProcessChunk(_ context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if language != "" && language != "auto" && p.language != language {
		p.language = language
	}

	rms := pcmInt16RMS(audioData)

	if rms < icSilenceRMS {
		p.silChunks++
		if p.hasSpeech {
			p.audioBuffer = append(p.audioBuffer, audioData...)
		}
		if p.silChunks >= icEndpointChunks && p.partialText != "" {
			p.lastCommitAudio = make([]byte, len(p.audioBuffer))
			copy(p.lastCommitAudio, p.audioBuffer)
			p.commitPartial("endpoint")
			p.audioBuffer = nil
			p.bufferGen++
		}
	} else {
		p.silChunks = 0
		p.hasSpeech = true
		p.audioBuffer = append(p.audioBuffer, audioData...)

		if len(p.audioBuffer) >= icWindowBytes {
			p.lastCommitAudio = make([]byte, len(p.audioBuffer))
			copy(p.lastCommitAudio, p.audioBuffer)
			p.commitPartial("window full")
			if len(p.audioBuffer) > icOverlapBytes {
				overlap := make([]byte, icOverlapBytes)
				copy(overlap, p.audioBuffer[len(p.audioBuffer)-icOverlapBytes:])
				p.audioBuffer = overlap
			} else {
				p.audioBuffer = nil
			}
			p.bufferGen++
		}
	}

	if !p.started && p.hasSpeech {
		p.started = true
		p.done = make(chan struct{})
		go p.inferenceLoop()
	}

	if len(p.finalQueue) > 0 {
		final := p.finalQueue[0]
		p.finalQueue = p.finalQueue[1:]
		return nil, final, nil
	}

	if p.partialText != "" && p.partialText != p.lastPartialSent {
		p.lastPartialSent = p.partialText
		return &domain.PartialResult{
			Type:         "partial",
			Text:         p.partialText,
			Confidence:   0.85,
			SegmentIndex: p.segmentCount,
		}, nil, nil
	}

	return nil, nil, nil
}

func (p *IndicConformerProvider) commitPartial(reason string) {
	if p.partialText == "" {
		return
	}
	text := strings.TrimSpace(p.partialText)
	if text == "" || isSTTHallucination(text) || hasPhraseRepetition(text) {
		log.Printf("[indic] filtered commit (%s): %q", reason, text[:min(len(text), 60)])
		p.partialText = ""
		p.lastPartialSent = ""
		return
	}

	if p.lastFinalText != "" && wordOverlap(p.lastFinalText, text) > 0.5 {
		log.Printf("[indic] duplicate skip (%s): %q", reason, text[:min(len(text), 60)])
		p.partialText = ""
		p.lastPartialSent = ""
		return
	}

	speakerID := ""
	if p.diarizationURL != "" && len(p.lastCommitAudio) > 0 {
		speakerID = p.identifySpeaker(p.lastCommitAudio)
	}

	log.Printf("[indic] final (%s): %q speaker=%s", reason, text, speakerID)
	p.finalQueue = append(p.finalQueue, &domain.FinalResult{
		Type:         "final",
		Text:         text,
		Confidence:   0.90,
		SegmentIndex: p.segmentCount,
		SpeakerID:    speakerID,
	})
	p.segmentCount++
	p.lastFinalText = text
	p.partialText = ""
	p.lastPartialSent = ""
}

func (p *IndicConformerProvider) inferenceLoop() {
	ticker := time.NewTicker(time.Duration(icInferMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-p.done:
			return
		case <-ticker.C:
			p.runInference()
		}
	}
}

func (p *IndicConformerProvider) runInference() {
	p.mu.Lock()
	if p.inferring || p.bufferDuration() < icMinBufferSec || p.silChunks >= icSilenceSkip {
		p.mu.Unlock()
		return
	}
	p.inferring = true
	gen := p.bufferGen
	pcmCopy := make([]byte, len(p.audioBuffer))
	copy(pcmCopy, p.audioBuffer)
	lang := p.language
	p.mu.Unlock()

	text, err := p.transcribe(pcmCopy, lang)

	p.mu.Lock()
	p.inferring = false
	if err != nil {
		log.Printf("[indic] transcribe error: %v", err)
		p.mu.Unlock()
		return
	}
	if gen != p.bufferGen {
		log.Printf("[indic] discarding stale inference (gen %d→%d)", gen, p.bufferGen)
		p.mu.Unlock()
		return
	}

	text = strings.TrimSpace(text)
	if text != "" && !isSTTHallucination(text) && !hasPhraseRepetition(text) {
		p.partialText = text
	}
	p.mu.Unlock()
}

func (p *IndicConformerProvider) transcribe(pcm []byte, language string) (string, error) {
	wav := pcmToWAVBuffer(pcm, icSampleRate, 1, 16)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(wav); err != nil {
		return "", fmt.Errorf("writing wav: %w", err)
	}

	writer.WriteField("language", language)
	writer.Close()

	url := strings.TrimRight(p.serverURL, "/") + "/transcribe"
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, &body)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("server returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result indicConformerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	return result.Text, nil
}

func (p *IndicConformerProvider) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.partialText != "" {
		p.commitPartial("reset")
	}

	if p.done != nil {
		close(p.done)
	}

	if p.diarizationURL != "" && p.sessionID != "" {
		go p.cleanupSession()
	}

	p.audioBuffer = nil
	p.hasSpeech = false
	p.silChunks = 0
	p.started = false
	p.inferring = false
	p.done = nil
	p.partialText = ""
	p.lastPartialSent = ""
	p.lastFinalText = ""
	p.bufferGen = 0
	p.finalQueue = nil
	p.segmentCount = 0
}

func (p *IndicConformerProvider) bufferDuration() float64 {
	return float64(len(p.audioBuffer)) / float64(icSampleRate*icBytesPerSample)
}

func (p *IndicConformerProvider) identifySpeaker(audioData []byte) string {
	if p.diarizationURL == "" || len(audioData) == 0 {
		return ""
	}

	wav := pcmToWAVBuffer(audioData, icSampleRate, 1, 16)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "segment.wav")
	if err != nil {
		return ""
	}
	part.Write(wav)
	writer.WriteField("session_id", p.sessionID)
	writer.Close()

	url := strings.TrimRight(p.diarizationURL, "/") + "/identify"
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, &body)
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	var result struct {
		SpeakerID  string  `json:"speaker_id"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ""
	}

	return result.SpeakerID
}

func (p *IndicConformerProvider) cleanupSession() {
	if p.diarizationURL == "" || p.sessionID == "" {
		return
	}
	url := strings.TrimRight(p.diarizationURL, "/") + "/sessions/" + p.sessionID
	req, err := http.NewRequestWithContext(context.Background(), "DELETE", url, nil)
	if err != nil {
		return
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}
