package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

type ffmpegTranscoder struct {
	logger *zap.Logger
}

func NewFFmpegTranscoder() AudioTranscoder {
	return &ffmpegTranscoder{
		logger: observability.Logger().Named("ffmpeg"),
	}
}

func (t *ffmpegTranscoder) Transcode(ctx context.Context, inputPath, outputPath string) error {
	args := []string{
		"-i", inputPath,
		"-ar", "16000",
		"-ac", "1",
		"-c:a", "pcm_s16le",
		"-f", "wav",
		"-y",
		outputPath,
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.logger.Error("transcode failed",
			zap.String("input", inputPath),
			zap.String("output", string(output)),
			zap.Error(err),
		)
		return fmt.Errorf("ffmpeg transcode: %w", err)
	}

	return nil
}

func (t *ffmpegTranscoder) Probe(ctx context.Context, inputPath string) (*ProbeResult, error) {
	args := []string{
		"-v", "quiet",
		"-print_format", "compact",
		"-show_entries", "format=duration:stream=sample_rate,channels,codec_name",
		"-select_streams", "a:0",
		inputPath,
	}

	cmd := exec.CommandContext(ctx, "ffprobe", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffprobe: %w", err)
	}

	result := &ProbeResult{Codec: "pcm_s16le"}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "stream|") {
			parts := parsePipeDelimited(line)
			if v, ok := parts["codec_name"]; ok {
				result.Codec = v
			}
			if v, ok := parts["sample_rate"]; ok {
				n, _ := strconv.Atoi(v)
				result.SampleRate = int32(n)
			}
			if v, ok := parts["channels"]; ok {
				n, _ := strconv.Atoi(v)
				result.Channels = int32(n)
			}
		}
		if strings.HasPrefix(line, "format|") {
			parts := parsePipeDelimited(line)
			if v, ok := parts["duration"]; ok {
				f, _ := strconv.ParseFloat(v, 64)
				result.DurationMs = int64(f * 1000)
			}
		}
	}

	return result, nil
}

func (t *ffmpegTranscoder) SplitChunks(ctx context.Context, inputPath, outputDir string, chunkDurationSec int) ([]ChunkInfo, error) {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating chunk dir: %w", err)
	}

	probe, err := t.Probe(ctx, inputPath)
	if err != nil {
		return nil, fmt.Errorf("probing for chunks: %w", err)
	}

	totalMs := probe.DurationMs
	chunkMs := int64(chunkDurationSec) * 1000
	overlapMs := int64(30000) // 30 second overlap

	var chunks []ChunkInfo
	var startMs int64
	index := 0

	for startMs < totalMs {
		endMs := startMs + chunkMs
		if endMs > totalMs {
			endMs = totalMs
		}

		chunkPath := filepath.Join(outputDir, fmt.Sprintf("chunk_%03d.wav", index))
		startSec := float64(startMs) / 1000.0
		durationSec := float64(endMs-startMs) / 1000.0

		args := []string{
			"-i", inputPath,
			"-ss", fmt.Sprintf("%.3f", startSec),
			"-t", fmt.Sprintf("%.3f", durationSec),
			"-c:a", "pcm_s16le",
			"-ar", "16000",
			"-ac", "1",
			"-y",
			chunkPath,
		}

		cmd := exec.CommandContext(ctx, "ffmpeg", args...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.logger.Error("chunk split failed",
				zap.Int("index", index),
				zap.String("output", string(output)),
			)
			return nil, fmt.Errorf("splitting chunk %d: %w", index, err)
		}

		chunks = append(chunks, ChunkInfo{
			Index:      index,
			Path:       chunkPath,
			DurationMs: endMs - startMs,
			StartMs:    startMs,
			EndMs:      endMs,
		})

		index++
		startMs = endMs - overlapMs
		if startMs >= totalMs {
			break
		}
	}

	return chunks, nil
}

func parsePipeDelimited(line string) map[string]string {
	result := make(map[string]string)
	parts := strings.Split(line, "|")
	for _, part := range parts[1:] {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			result[kv[0]] = kv[1]
		}
	}
	return result
}
