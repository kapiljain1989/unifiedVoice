package provider

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

// PiperTTSProvider implements TTSStreamingProvider for Piper, a local open-source TTS engine.
// Supports multiple voices and automatically resamples audio to 16kHz if needed.
// Piper runs as a separate service and returns WAV audio that is converted to PCM.
type PiperTTSProvider struct {
	baseURL string  // Piper service base URL
	voice   string  // Voice identifier (e.g., "en_US-lessac-medium")
	client  *http.Client
	logger  *zap.Logger
}

// NewPiperTTSProvider creates a new Piper TTS provider.
// If baseURL is empty, defaults to "http://piper-tts:5000".
// If voice is empty, defaults to "en_US-lessac-medium".
// Voice names follow format: lang_COUNTRY-speaker-quality (e.g., en_US-lessac-medium).
//
// Example:
//
//	provider := NewPiperTTSProvider("http://piper-tts:5000", "en_US-lessac-medium")
func NewPiperTTSProvider(baseURL, voice string) TTSStreamingProvider {
	if baseURL == "" {
		baseURL = "http://piper-tts:5000"
	}
	if voice == "" {
		voice = "en_US-lessac-medium"
	}
	return &PiperTTSProvider{
		baseURL: baseURL,
		voice:   voice,
		client:  &http.Client{Timeout: 60 * time.Second},
		logger:  observability.Logger().Named("tts-piper"),
	}
}

// Synthesize converts text to speech using Piper and streams PCM audio at 16kHz.
// The TTSConfig is unused as Piper's voice and audio format are fixed.
// Returns a channel of PCM audio chunks that closes when synthesis is complete.
func (p *PiperTTSProvider) Synthesize(ctx context.Context, text string, _ TTSConfig) (<-chan []byte, error) {
	voice := p.voice

	params := url.Values{}
	params.Set("text", text)
	params.Set("voice", voice)

	reqURL := fmt.Sprintf("%s/api/tts?%s", p.baseURL, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating piper request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling piper TTS: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("piper TTS error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	out := make(chan []byte, 64)
	go p.processWAV(ctx, resp.Body, out)
	return out, nil
}

// processWAV reads a WAV response from Piper, resamples to 16kHz if needed, and streams PCM audio.
func (p *PiperTTSProvider) processWAV(ctx context.Context, body io.ReadCloser, out chan<- []byte) {
	defer close(out)
	defer body.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, body); err != nil {
		p.logger.Warn("error reading piper response", zap.Error(err))
		return
	}

	data := buf.Bytes()
	if len(data) < 44 {
		p.logger.Warn("piper response too short for WAV header", zap.Int("len", len(data)))
		return
	}

	srcRate := int(binary.LittleEndian.Uint32(data[24:28]))
	pcm := data[44:]

	if len(pcm) < 2 {
		return
	}

	srcSamples := len(pcm) / 2
	src16 := make([]int16, srcSamples)
	for i := 0; i < srcSamples; i++ {
		src16[i] = int16(binary.LittleEndian.Uint16(pcm[i*2 : i*2+2]))
	}

	const dstRate = 16000
	var dst16 []int16
	if srcRate != dstRate {
		dst16 = resample(src16, srcRate, dstRate)
	} else {
		dst16 = src16
	}

	const chunkSamples = 2048
	for i := 0; i < len(dst16); i += chunkSamples {
		select {
		case <-ctx.Done():
			return
		default:
		}

		end := i + chunkSamples
		if end > len(dst16) {
			end = len(dst16)
		}
		chunk := dst16[i:end]

		raw := make([]byte, len(chunk)*2)
		for j, s := range chunk {
			binary.LittleEndian.PutUint16(raw[j*2:], uint16(s))
		}

		select {
		case out <- raw:
		case <-ctx.Done():
			return
		}
	}
}

// resample performs linear interpolation resampling from srcRate to dstRate.
// Used to convert Piper output to 16kHz if needed.
func resample(src []int16, srcRate, dstRate int) []int16 {
	ratio := float64(srcRate) / float64(dstRate)
	dstLen := int(float64(len(src)) / ratio)
	dst := make([]int16, dstLen)
	for i := 0; i < dstLen; i++ {
		srcPos := float64(i) * ratio
		idx := int(srcPos)
		frac := srcPos - float64(idx)
		if idx+1 < len(src) {
			dst[i] = int16(float64(src[idx])*(1-frac) + float64(src[idx+1])*frac)
		} else if idx < len(src) {
			dst[i] = src[idx]
		}
	}
	return dst
}
