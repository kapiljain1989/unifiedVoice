package provider

import (
	"context"
	"encoding/binary"

	"github.com/unifiedvoice/services/tts/internal/domain"
	"github.com/unifiedvoice/services/tts/internal/service"
)

type stubProvider struct{}

func NewStubProvider() service.TTSProvider {
	return &stubProvider{}
}

func (p *stubProvider) Name() string {
	return "stub"
}

func (p *stubProvider) Synthesize(_ context.Context, text, voice, format string) (*domain.SynthesisResult, error) {
	durationMs := int64(len(text)) * 50
	samples := int(durationMs * 16) // 16000 Hz / 1000 ms
	dataSize := samples * 2         // 16-bit

	wav := makeWAV(dataSize)

	return &domain.SynthesisResult{
		AudioData:  wav,
		Format:     "wav",
		DurationMs: durationMs,
		Provider:   "stub",
		Model:      "stub",
	}, nil
}

func (p *stubProvider) ListVoices(_ context.Context) ([]domain.Voice, error) {
	return []domain.Voice{
		{
			ID:        "01VOICE_STUB000000",
			Name:      "Stub Voice",
			Language:  "en",
			Gender:    "neutral",
			Provider:  "stub",
			IsDefault: true,
		},
	}, nil
}

func makeWAV(dataSize int) []byte {
	buf := make([]byte, 44+dataSize)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")

	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16) // chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)  // PCM
	binary.LittleEndian.PutUint16(buf[22:24], 1)  // mono
	binary.LittleEndian.PutUint32(buf[24:28], 16000) // sample rate
	binary.LittleEndian.PutUint32(buf[28:32], 32000) // byte rate
	binary.LittleEndian.PutUint16(buf[32:34], 2)  // block align
	binary.LittleEndian.PutUint16(buf[34:36], 16) // bits per sample

	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))

	return buf
}
