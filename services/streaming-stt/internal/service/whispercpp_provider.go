package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

const (
	wcppSampleRate     = 16000
	wcppBytesPerSample = 2 // int16

	wcppWindowSec   = 8
	wcppWindowBytes  = wcppSampleRate * wcppBytesPerSample * wcppWindowSec
	wcppOverlapSec  = 1
	wcppOverlapBytes = wcppSampleRate * wcppBytesPerSample * wcppOverlapSec

	wcppSilenceRMS     = 300 // int16 RMS threshold
	wcppEndpointChunks = 8   // ~2s silence = endpoint
	wcppSilenceSkip    = 12  // skip inference after ~3s silence
	wcppInferMs        = 1500
	wcppMinBufferSec   = 2.5
)

type WhisperCppProvider struct {
	serverURL      string
	diarizationURL string
	sessionID      string
	language       string
	basePrompt     string
	mu             sync.Mutex
	httpClient     *http.Client

	audioBuffer []byte
	hasSpeech   bool
	silChunks   int

	done      chan struct{}
	started   bool
	inferring bool
	bufferGen uint64 // incremented on buffer reset — stale inference results are discarded

	partialText     string
	lastPartialSent string
	lastFinalText   string // previous final — used for duplicate detection
	finalQueue      []*domain.FinalResult
	segmentCount    int

	lastCommitAudio []byte // audio for the last committed segment, used for speaker ID
}

func NewWhisperCppProvider(serverURL, language, prompt, diarizationURL, sessionID string) *WhisperCppProvider {
	if language == "" || language == "auto" {
		language = "hi"
	}
	if prompt == "" && language == "hi" {
		prompt = "हिंदी में बातचीत।"
	}
	return &WhisperCppProvider{
		serverURL:      serverURL,
		diarizationURL: diarizationURL,
		sessionID:      sessionID,
		language:        language,
		basePrompt:     prompt,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type whisperCppResponse struct {
	Text     string              `json:"text"`
	Segments []whisperCppSegment `json:"segments,omitempty"`
}

type whisperCppSegment struct {
	ID           int     `json:"id"`
	Text         string  `json:"text"`
	Start        float64 `json:"start"`
	End          float64 `json:"end"`
	NoSpeechProb float64 `json:"no_speech_prob"`
}

func (p *WhisperCppProvider) ProcessChunk(_ context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if language != "" && language != "auto" && p.language != language {
		p.language = language
	}

	rms := pcmInt16RMS(audioData)

	if rms < wcppSilenceRMS {
		p.silChunks++
		if p.hasSpeech {
			p.audioBuffer = append(p.audioBuffer, audioData...)
		}
		if p.silChunks >= wcppEndpointChunks && p.partialText != "" {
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

		if len(p.audioBuffer) >= wcppWindowBytes {
			p.lastCommitAudio = make([]byte, len(p.audioBuffer))
			copy(p.lastCommitAudio, p.audioBuffer)
			p.commitPartial("window full")
			// Keep last 1s as overlap so boundary words aren't lost
			if len(p.audioBuffer) > wcppOverlapBytes {
				overlap := make([]byte, wcppOverlapBytes)
				copy(overlap, p.audioBuffer[len(p.audioBuffer)-wcppOverlapBytes:])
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

	// Return queued finals first
	if len(p.finalQueue) > 0 {
		final := p.finalQueue[0]
		p.finalQueue = p.finalQueue[1:]
		return nil, final, nil
	}

	// Return partial if changed
	if p.partialText != "" && p.partialText != p.lastPartialSent {
		p.lastPartialSent = p.partialText
		return &domain.PartialResult{
			Type:         "partial",
			Text:         p.partialText,
			Confidence:   0.8,
			SegmentIndex: p.segmentCount,
		}, nil, nil
	}

	return nil, nil, nil
}

func (p *WhisperCppProvider) commitPartial(reason string) {
	if p.partialText == "" {
		return
	}
	text := strings.TrimSpace(p.partialText)
	if text == "" || isSTTHallucination(text) || hasPhraseRepetition(text) {
		log.Printf("[wcpp] filtered commit (%s): %q", reason, text[:min(len(text), 60)])
		p.partialText = ""
		p.lastPartialSent = ""
		return
	}

	// Duplicate detection: skip if too similar to previous final
	if p.lastFinalText != "" && wordOverlap(p.lastFinalText, text) > 0.5 {
		log.Printf("[wcpp] duplicate skip (%s): %q", reason, text[:min(len(text), 60)])
		p.partialText = ""
		p.lastPartialSent = ""
		return
	}

	speakerID := ""
	if p.diarizationURL != "" && len(p.lastCommitAudio) > 0 {
		speakerID = p.identifySpeaker(p.lastCommitAudio)
	}

	log.Printf("[wcpp] final (%s): %q speaker=%s", reason, text, speakerID)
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

func (p *WhisperCppProvider) inferenceLoop() {
	ticker := time.NewTicker(time.Duration(wcppInferMs) * time.Millisecond)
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

func (p *WhisperCppProvider) runInference() {
	p.mu.Lock()
	if p.inferring || p.bufferDuration() < wcppMinBufferSec || p.silChunks >= wcppSilenceSkip {
		p.mu.Unlock()
		return
	}
	p.inferring = true
	gen := p.bufferGen // snapshot generation before inference
	pcmCopy := make([]byte, len(p.audioBuffer))
	copy(pcmCopy, p.audioBuffer)
	lang := p.language
	prompt := p.basePrompt
	p.mu.Unlock()

	text, segments, err := p.transcribe(pcmCopy, lang, prompt)

	p.mu.Lock()
	p.inferring = false
	if err != nil {
		log.Printf("[wcpp] transcribe error: %v", err)
		p.mu.Unlock()
		return
	}
	// If buffer was reset while inference was running, discard stale result
	if gen != p.bufferGen {
		log.Printf("[wcpp] discarding stale inference (gen %d→%d)", gen, p.bufferGen)
		p.mu.Unlock()
		return
	}
	p.processResult(text, segments)
	p.mu.Unlock()
}

func (p *WhisperCppProvider) processResult(fullText string, segments []whisperCppSegment) {
	var parts []string
	for _, seg := range segments {
		text := strings.TrimSpace(seg.Text)
		if text == "" || isSTTHallucination(text) {
			continue
		}
		if seg.NoSpeechProb > 0.6 {
			log.Printf("[wcpp] no-speech skip: %q (prob=%.2f)", text[:min(len(text), 40)], seg.NoSpeechProb)
			continue
		}
		parts = append(parts, text)
	}

	combined := strings.Join(parts, " ")
	if combined == "" {
		combined = strings.TrimSpace(fullText)
	}
	if combined == "" || isSTTHallucination(combined) || hasPhraseRepetition(combined) {
		return
	}

	p.partialText = combined
}

func (p *WhisperCppProvider) transcribe(pcm []byte, language, prompt string) (string, []whisperCppSegment, error) {
	wav := pcmToWAVBuffer(pcm, wcppSampleRate, 1, 16)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", nil, fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(wav); err != nil {
		return "", nil, fmt.Errorf("writing wav: %w", err)
	}

	writer.WriteField("response_format", "verbose_json")
	writer.WriteField("language", language)
	if prompt != "" {
		writer.WriteField("prompt", prompt)
	}
	writer.Close()

	url := strings.TrimRight(p.serverURL, "/") + "/inference"
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, &body)
	if err != nil {
		return "", nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("http post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result whisperCppResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", nil, fmt.Errorf("decoding response: %w", err)
	}

	return result.Text, result.Segments, nil
}

func (p *WhisperCppProvider) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.partialText != "" {
		p.commitPartial("reset")
	}

	if p.done != nil {
		close(p.done)
	}

	go p.cleanupSession()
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

func (p *WhisperCppProvider) bufferDuration() float64 {
	return float64(len(p.audioBuffer)) / float64(wcppSampleRate*wcppBytesPerSample)
}

func pcmInt16RMS(pcm []byte) int {
	samples := len(pcm) / 2
	if samples == 0 {
		return 0
	}
	var sum int64
	for i := 0; i < samples; i++ {
		s := int16(pcm[i*2]) | int16(pcm[i*2+1])<<8
		sum += int64(s) * int64(s)
	}
	return int(math.Sqrt(float64(sum) / float64(samples)))
}

// hasPhraseRepetition detects model looping — same 3-5 word phrase repeating 3+ times.
func hasPhraseRepetition(text string) bool {
	words := strings.Fields(text)
	if len(words) < 10 {
		return false
	}
	for n := 3; n <= 5; n++ {
		if n > len(words) {
			continue
		}
		counts := make(map[string]int)
		for i := 0; i <= len(words)-n; i++ {
			phrase := strings.Join(words[i:i+n], " ")
			counts[phrase]++
			if counts[phrase] >= 3 {
				return true
			}
		}
	}
	return false
}

// wordOverlap returns fraction of words in b that also appear in a (0.0 to 1.0).
func wordOverlap(a, b string) float64 {
	aWords := make(map[string]bool)
	for _, w := range strings.Fields(a) {
		aWords[w] = true
	}
	bWords := strings.Fields(b)
	if len(bWords) == 0 {
		return 0
	}
	matches := 0
	for _, w := range bWords {
		if aWords[w] {
			matches++
		}
	}
	return float64(matches) / float64(len(bWords))
}

func (p *WhisperCppProvider) identifySpeaker(audioData []byte) string {
	if p.diarizationURL == "" || len(audioData) == 0 {
		return ""
	}

	wav := pcmToWAVBuffer(audioData, wcppSampleRate, 1, 16)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", "segment.wav")
	if err != nil {
		log.Printf("[wcpp] speaker-id form error: %v", err)
		return ""
	}
	if _, err := part.Write(wav); err != nil {
		log.Printf("[wcpp] speaker-id write error: %v", err)
		return ""
	}
	writer.WriteField("session_id", p.sessionID)
	writer.Close()

	url := strings.TrimRight(p.diarizationURL, "/") + "/identify"
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, &body)
	if err != nil {
		log.Printf("[wcpp] speaker-id request error: %v", err)
		return ""
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := p.httpClient.Do(req)
	if err != nil {
		log.Printf("[wcpp] speaker-id http error: %v", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		log.Printf("[wcpp] speaker-id server %d: %s", resp.StatusCode, string(respBody))
		return ""
	}

	var result struct {
		SpeakerID  string  `json:"speaker_id"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[wcpp] speaker-id decode error: %v", err)
		return ""
	}

	log.Printf("[wcpp] speaker identified: %s (conf=%.2f)", result.SpeakerID, result.Confidence)
	return result.SpeakerID
}

func (p *WhisperCppProvider) cleanupSession() {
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

func pcmToWAVBuffer(pcm []byte, sampleRate, channels, bitsPerSample int) []byte {
	dataSize := len(pcm)
	fileSize := 36 + dataSize

	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(fileSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sampleRate*channels*bitsPerSample/8))
	binary.LittleEndian.PutUint16(buf[32:34], uint16(channels*bitsPerSample/8))
	binary.LittleEndian.PutUint16(buf[34:36], uint16(bitsPerSample))
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))
	copy(buf[44:], pcm)

	return buf
}
