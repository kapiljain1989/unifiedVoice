package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/preprocessing/internal/domain"
)

const (
	maxChunkDurationSec = 1800 // 30 minutes
	rawBucket           = "audio-raw"
	processedBucket     = "audio-processed"
)

type preprocessingService struct {
	transcoder AudioTranscoder
	storage    StorageClient
	logger     *zap.Logger
}

func NewPreprocessingService(transcoder AudioTranscoder, storage StorageClient) PreprocessingService {
	return &preprocessingService{
		transcoder: transcoder,
		storage:    storage,
		logger:     observability.Logger().Named("preprocessing"),
	}
}

func (s *preprocessingService) Process(ctx context.Context, jobID, tenantID, filePath string) (*domain.ProcessingResult, error) {
	tmpDir, err := os.MkdirTemp("", "preprocess-"+jobID+"-")
	if err != nil {
		return nil, fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	s.logger.Info("downloading raw audio",
		zap.String("job_id", jobID),
		zap.String("path", filePath),
	)

	rawData, err := s.storage.Download(ctx, rawBucket, filePath)
	if err != nil {
		return nil, fmt.Errorf("downloading raw audio: %w", err)
	}

	inputPath := filepath.Join(tmpDir, "input"+filepath.Ext(filePath))
	if err := os.WriteFile(inputPath, rawData, 0o644); err != nil {
		return nil, fmt.Errorf("writing temp input: %w", err)
	}

	transcodedPath := filepath.Join(tmpDir, "transcoded.wav")
	s.logger.Info("transcoding", zap.String("job_id", jobID))

	if err := s.transcoder.Transcode(ctx, inputPath, transcodedPath); err != nil {
		return nil, fmt.Errorf("transcoding: %w", err)
	}

	probe, err := s.transcoder.Probe(ctx, transcodedPath)
	if err != nil {
		return nil, fmt.Errorf("probing transcoded: %w", err)
	}

	result := &domain.ProcessingResult{
		TotalDuration: probe.DurationMs,
		SampleRate:    16000,
		Channels:      1,
		Codec:         "pcm_s16le",
	}

	needsChunking := probe.DurationMs > int64(maxChunkDurationSec)*1000

	if !needsChunking {
		objectPath := fmt.Sprintf("%s/%s/processed.wav", tenantID, jobID)

		processedData, err := os.ReadFile(transcodedPath)
		if err != nil {
			return nil, fmt.Errorf("reading transcoded file: %w", err)
		}

		if err := s.storage.Upload(ctx, processedBucket, objectPath, processedData, "audio/wav"); err != nil {
			return nil, fmt.Errorf("uploading processed audio: %w", err)
		}

		result.ProcessedPath = objectPath
		result.Chunks = []domain.AudioChunk{{
			Index:      0,
			Path:       objectPath,
			DurationMs: probe.DurationMs,
			StartMs:    0,
			EndMs:      probe.DurationMs,
		}}

		s.logger.Info("processing complete (single file)",
			zap.String("job_id", jobID),
			zap.Int64("duration_ms", probe.DurationMs),
		)
		return result, nil
	}

	s.logger.Info("chunking long audio",
		zap.String("job_id", jobID),
		zap.Int64("duration_ms", probe.DurationMs),
	)

	chunkDir := filepath.Join(tmpDir, "chunks")
	chunkInfos, err := s.transcoder.SplitChunks(ctx, transcodedPath, chunkDir, maxChunkDurationSec)
	if err != nil {
		return nil, fmt.Errorf("splitting chunks: %w", err)
	}

	chunks := make([]domain.AudioChunk, 0, len(chunkInfos))
	for _, ci := range chunkInfos {
		objectPath := fmt.Sprintf("%s/%s/chunk_%03d.wav", tenantID, jobID, ci.Index)

		chunkData, err := os.ReadFile(ci.Path)
		if err != nil {
			return nil, fmt.Errorf("reading chunk %d: %w", ci.Index, err)
		}

		if err := s.storage.Upload(ctx, processedBucket, objectPath, chunkData, "audio/wav"); err != nil {
			return nil, fmt.Errorf("uploading chunk %d: %w", ci.Index, err)
		}

		chunks = append(chunks, domain.AudioChunk{
			Index:      ci.Index,
			Path:       objectPath,
			DurationMs: ci.DurationMs,
			StartMs:    ci.StartMs,
			EndMs:      ci.EndMs,
		})
	}

	result.ProcessedPath = fmt.Sprintf("%s/%s/", tenantID, jobID)
	result.Chunks = chunks

	s.logger.Info("processing complete (chunked)",
		zap.String("job_id", jobID),
		zap.Int("chunks", len(chunks)),
		zap.Int64("duration_ms", probe.DurationMs),
	)

	return result, nil
}
