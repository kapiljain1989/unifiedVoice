package service

import (
	"context"

	"github.com/unifiedvoice/services/preprocessing/internal/domain"
)

type PreprocessingService interface {
	Process(ctx context.Context, jobID, tenantID, filePath string) (*domain.ProcessingResult, error)
}

type AudioTranscoder interface {
	Transcode(ctx context.Context, inputPath, outputPath string) error
	Probe(ctx context.Context, inputPath string) (*ProbeResult, error)
	SplitChunks(ctx context.Context, inputPath, outputDir string, chunkDurationSec int) ([]ChunkInfo, error)
}

type StorageClient interface {
	Download(ctx context.Context, bucket, objectPath string) ([]byte, error)
	Upload(ctx context.Context, bucket, objectPath string, data []byte, contentType string) error
}

type ProbeResult struct {
	DurationMs int64
	SampleRate int32
	Channels   int32
	Codec      string
}

type ChunkInfo struct {
	Index      int
	Path       string
	DurationMs int64
	StartMs    int64
	EndMs      int64
}
