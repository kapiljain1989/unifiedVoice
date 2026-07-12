package service

import (
	"context"
	"encoding/binary"
	"fmt"

	"go.uber.org/zap"
	"github.com/unifiedvoice/pkg/observability"
)

type langDetectService struct {
	provider      LangDetectProvider
	storageClient StorageClient
	logger        *zap.Logger
}

func NewLangDetectService(provider LangDetectProvider, storageClient StorageClient) LangDetectService {
	logger := observability.Logger().Named("langdetect_service")
	return &langDetectService{
		provider:      provider,
		storageClient: storageClient,
		logger:        logger,
	}
}

func (s *langDetectService) DetectLanguage(ctx context.Context, jobID, tenantID, bucket, audioPath string) (*LangDetectResult, error) {
	s.logger.Info("detecting language",
		zap.String("job_id", jobID),
		zap.String("tenant_id", tenantID),
		zap.String("bucket", bucket),
		zap.String("audio_path", audioPath),
	)

	audioData, err := s.storageClient.Download(ctx, bucket, audioPath)
	if err != nil {
		return nil, fmt.Errorf("downloading audio from storage: %w", err)
	}

	if len(audioData) == 0 {
		return nil, fmt.Errorf("audio data is empty")
	}

	s.logger.Debug("downloaded audio",
		zap.String("job_id", jobID),
		zap.Int("size_bytes", len(audioData)),
	)

	audioData = truncateWAV(audioData, 30)

	result, err := s.provider.Detect(ctx, audioData)
	if err != nil {
		return nil, fmt.Errorf("language detection failed: %w", err)
	}

	s.logger.Info("language detected",
		zap.String("job_id", jobID),
		zap.String("primary_language", result.PrimaryLanguage),
		zap.Float64("confidence", result.Confidence),
	)

	return result, nil
}

// truncateWAV returns the first maxSeconds of a PCM WAV file with a valid header.
// If the audio is shorter or not a valid WAV, returns the original data unchanged.
func truncateWAV(data []byte, maxSeconds int) []byte {
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return data
	}

	byteRate := int(binary.LittleEndian.Uint32(data[28:32]))
	if byteRate == 0 {
		return data
	}

	// Find the "data" subchunk
	dataOffset := 12
	for dataOffset+8 <= len(data) {
		chunkID := string(data[dataOffset : dataOffset+4])
		chunkSize := int(binary.LittleEndian.Uint32(data[dataOffset+4 : dataOffset+8]))
		if chunkID == "data" {
			break
		}
		dataOffset += 8 + chunkSize
	}
	if dataOffset+8 > len(data) {
		return data
	}

	headerEnd := dataOffset + 8
	audioStart := headerEnd
	audioLen := len(data) - audioStart
	maxAudioBytes := byteRate * maxSeconds

	if audioLen <= maxAudioBytes {
		return data
	}

	truncated := make([]byte, headerEnd+maxAudioBytes)
	copy(truncated, data[:headerEnd+maxAudioBytes])

	// Fix data chunk size
	binary.LittleEndian.PutUint32(truncated[dataOffset+4:dataOffset+8], uint32(maxAudioBytes))
	// Fix RIFF size
	binary.LittleEndian.PutUint32(truncated[4:8], uint32(len(truncated)-8))

	return truncated
}
