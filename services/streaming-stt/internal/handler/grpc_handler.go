package handler

import (
	"context"
	"io"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sttv1 "github.com/unifiedvoice/proto/gen/stt/v1"
	"github.com/unifiedvoice/services/streaming-stt/internal/service"
)

// GRPCHandler implements StreamingSTTServiceServer for gRPC streaming STT.
type GRPCHandler struct {
	sttv1.UnimplementedStreamingSTTServiceServer
	svc    service.StreamingSTTService
	logger *zap.Logger
}

// NewGRPCHandler creates a new gRPC handler wrapping the streaming STT service.
func NewGRPCHandler(svc service.StreamingSTTService, logger *zap.Logger) *GRPCHandler {
	return &GRPCHandler{
		svc:    svc,
		logger: logger.Named("grpc-handler"),
	}
}

// Register registers the gRPC handler with the provided gRPC server.
func (h *GRPCHandler) Register(s *grpc.Server) {
	sttv1.RegisterStreamingSTTServiceServer(s, h)
}

// StreamTranscribe handles bidirectional streaming STT transcription.
// Expects first message to contain StreamConfig (tenant_id, language, sample_rate, etc.).
// Subsequent messages contain audio chunks.
// Streams back partial and final transcription results.
func (h *GRPCHandler) StreamTranscribe(stream grpc.BidiStreamingServer[sttv1.StreamTranscribeRequest, sttv1.StreamTranscribeResponse]) error {
	ctx := stream.Context()
	logger := h.logger

	// Read initial config message
	configMsg, err := stream.Recv()
	if err != nil {
		if err == io.EOF {
			return nil
		}
		logger.Error("failed to receive config message", zap.Error(err))
		return err
	}

	// Expect config in first message
	config := configMsg.GetConfig()
	if config == nil {
		logger.Error("first message must contain config")
		return status.Errorf(codes.InvalidArgument, "first message must contain config")
	}

	// Start session with streaming-stt service
	session, err := h.svc.StartSession(ctx, config.TenantId, "grpc-client", config.Language)
	if err != nil {
		logger.Error("failed to start session", zap.Error(err))
		return status.Errorf(codes.Internal, "failed to start session: %v", err)
	}

	sessionID := session.SessionID
	logger.Info("gRPC session started", zap.String("session_id", sessionID), zap.String("tenant_id", config.TenantId))

	// Main streaming loop: receive audio chunks and process them
	for {
		msg, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				// Client closed stream, end session gracefully
				logger.Info("client closed stream", zap.String("session_id", sessionID))
				_, endErr := h.svc.EndSession(ctx, sessionID)
				if endErr != nil {
					logger.Warn("failed to end session on EOF", zap.Error(endErr))
				}
				return nil
			}
			logger.Error("stream receive error", zap.Error(err))
			// Try to cleanup session
			_ = h.cleanupSession(ctx, sessionID)
			return err
		}

		// Process audio chunk
		chunk := msg.GetAudioChunk()
		if len(chunk) == 0 {
			continue
		}

		partial, final, err := h.svc.ProcessAudioChunk(ctx, sessionID, chunk)
		if err != nil {
			logger.Warn("chunk processing error", zap.Error(err))
			// Continue processing on chunk error (don't disconnect)
			continue
		}

		// Send partial result if available
		if partial != nil {
			resp := &sttv1.StreamTranscribeResponse{
				Result: &sttv1.StreamTranscribeResponse_Partial{
					Partial: &sttv1.PartialTranscript{
						Text:         partial.Text,
						Confidence:   partial.Confidence,
						SegmentIndex: int32(partial.SegmentIndex),
					},
				},
			}
			if err := stream.Send(resp); err != nil {
				logger.Error("failed to send partial result", zap.Error(err))
				_ = h.cleanupSession(ctx, sessionID)
				return err
			}
		}

		// Send final result if available
		if final != nil {
			resp := &sttv1.StreamTranscribeResponse{
				Result: &sttv1.StreamTranscribeResponse_Final{
					Final: &sttv1.FinalTranscript{
						Text:         final.Text,
						StartMs:      final.StartMs,
						EndMs:        final.EndMs,
						Confidence:   final.Confidence,
						SegmentIndex: int32(final.SegmentIndex),
						SpeakerId:    final.SpeakerID,
					},
				},
			}
			if err := stream.Send(resp); err != nil {
				logger.Error("failed to send final result", zap.Error(err))
				_ = h.cleanupSession(ctx, sessionID)
				return err
			}
		}
	}
}

// cleanupSession attempts to end a session gracefully.
func (h *GRPCHandler) cleanupSession(ctx context.Context, sessionID string) error {
	_, err := h.svc.EndSession(ctx, sessionID)
	return err
}
