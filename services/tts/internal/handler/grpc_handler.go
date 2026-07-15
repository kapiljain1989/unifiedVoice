package handler

import (
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
	"github.com/unifiedvoice/services/tts/internal/service"
)

// GRPCHandler implements the gRPC server for TTS streaming synthesis.
// It bridges gRPC requests to the underlying TTSService for synthesis and audio retrieval.
type GRPCHandler struct {
	ttsv1.UnimplementedStreamingTTSServiceServer
	svc    service.TTSService
	logger *zap.Logger
}

// NewGRPCHandler creates a new gRPC handler for TTS streaming.
func NewGRPCHandler(svc service.TTSService, logger *zap.Logger) *GRPCHandler {
	return &GRPCHandler{
		svc:    svc,
		logger: logger,
	}
}

// Register registers the gRPC handler on the given gRPC server.
func (h *GRPCHandler) Register(s *grpc.Server) {
	ttsv1.RegisterStreamingTTSServiceServer(s, h)
}

// StreamSynthesize implements the gRPC server-side streaming method for text-to-speech.
// It synthesizes text to speech and streams the resulting audio in chunks.
func (h *GRPCHandler) StreamSynthesize(
	req *ttsv1.StreamSynthesizeRequest,
	stream grpc.ServerStreamingServer[ttsv1.StreamSynthesizeResponse],
) error {
	ctx := stream.Context()

	h.logger.Info("starting TTS synthesis stream",
		zap.String("tenant_id", req.TenantId),
		zap.String("voice", req.Voice),
		zap.String("format", req.Format),
		zap.String("provider", req.Provider),
		zap.String("language", req.Language),
	)

	// Synthesize the text using the TTS service.
	input := service.SynthesizeInput{
		TenantID: req.TenantId,
		Text:     req.Text,
		VoiceID:  req.Voice,
		Format:   req.Format,
		Provider: req.Provider,
		Language: req.Language,
	}

	ttsReq, err := h.svc.Synthesize(ctx, input)
	if err != nil {
		h.logger.Error("synthesis failed", zap.Error(err))
		return fmt.Errorf("synthesis failed: %w", err)
	}

	// Download the synthesized audio.
	audioData, _, err := h.svc.GetAudio(ctx, req.TenantId, ttsReq.ID)
	if err != nil {
		h.logger.Error("failed to retrieve audio", zap.Error(err))
		return fmt.Errorf("failed to retrieve audio: %w", err)
	}

	// Stream audio in 4KB chunks.
	const chunkSize = 4096
	for i := 0; i < len(audioData); i += chunkSize {
		end := i + chunkSize
		if end > len(audioData) {
			end = len(audioData)
		}

		chunk := audioData[i:end]
		isLast := end >= len(audioData)

		if err := stream.Send(&ttsv1.StreamSynthesizeResponse{
			AudioChunk: chunk,
			IsLast:     isLast,
		}); err != nil {
			h.logger.Error("failed to send chunk", zap.Error(err))
			return fmt.Errorf("failed to send chunk: %w", err)
		}

		// Check context to allow cancellation.
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}

	h.logger.Info("TTS synthesis stream completed",
		zap.String("tenant_id", req.TenantId),
		zap.String("request_id", ttsReq.ID),
		zap.Int("audio_size", len(audioData)),
	)

	return nil
}
