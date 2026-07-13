package provider

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	sttv1 "github.com/unifiedvoice/proto/gen/stt/v1"
)

// ServiceProxySTTProvider implements STTStreamingProvider by delegating to the
// streaming-stt gRPC service. This allows agent-engine to offload STT processing
// to a dedicated microservice.
type ServiceProxySTTProvider struct {
	addr     string           // gRPC server address (e.g., "streaming-stt:8092")
	tenantID string           // tenant ID for this session
	conn     *grpc.ClientConn // shared gRPC connection
	mu       sync.Mutex       // protects conn
	logger   *zap.Logger
}

// grpcSTTHandle implements STTStreamHandle for gRPC streams.
type grpcSTTHandle struct {
	id     string // unique handle ID
	stream grpc.BidiStreamingClient[sttv1.StreamTranscribeRequest, sttv1.StreamTranscribeResponse]
	cancel context.CancelFunc
}

// ID returns the unique identifier for this STT stream.
func (h *grpcSTTHandle) ID() string { return h.id }

// NewServiceProxySTTProvider creates a new proxy provider that delegates to streaming-stt gRPC service.
func NewServiceProxySTTProvider(addr, tenantID string, logger *zap.Logger) *ServiceProxySTTProvider {
	return &ServiceProxySTTProvider{
		addr:     addr,
		tenantID: tenantID,
		logger:   logger.Named("stt-service-proxy"),
	}
}

// dial establishes or reuses a gRPC connection to the streaming-stt service.
func (p *ServiceProxySTTProvider) dial(ctx context.Context) (*grpc.ClientConn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.conn != nil {
		return p.conn, nil
	}

	conn, err := grpc.NewClient(
		p.addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to dial streaming-stt service at %s: %w", p.addr, err)
	}

	p.conn = conn
	return conn, nil
}

// StartStream initializes a new streaming session by creating a gRPC bidirectional stream
// and sending the initial config message.
func (p *ServiceProxySTTProvider) StartStream(ctx context.Context, language string, sampleRate int) (STTStreamHandle, error) {
	conn, err := p.dial(ctx)
	if err != nil {
		return nil, err
	}

	client := sttv1.NewStreamingSTTServiceClient(conn)

	// Create a cancellable context for this stream
	streamCtx, cancel := context.WithCancel(ctx)

	// Initiate bidirectional stream
	stream, err := client.StreamTranscribe(streamCtx)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create stream: %w", err)
	}

	// Send initial config message
	configReq := &sttv1.StreamTranscribeRequest{
		Request: &sttv1.StreamTranscribeRequest_Config{
			Config: &sttv1.StreamConfig{
				TenantId:   p.tenantID,
				Language:   language,
				SampleRate: int32(sampleRate),
			},
		},
	}

	if err := stream.Send(configReq); err != nil {
		cancel()
		stream.CloseSend()
		return nil, fmt.Errorf("failed to send config: %w", err)
	}

	handleID := fmt.Sprintf("stt-proxy-%d", time.Now().UnixNano())

	p.logger.Info("stream started", zap.String("handle_id", handleID), zap.String("language", language), zap.Int("sample_rate", sampleRate))

	return &grpcSTTHandle{
		id:     handleID,
		stream: stream,
		cancel: cancel,
	}, nil
}

// SendAudio sends an audio chunk to the streaming-stt service and returns any
// partial or final transcription results.
func (p *ServiceProxySTTProvider) SendAudio(ctx context.Context, handle STTStreamHandle, chunk []byte) (*STTPartialResult, *STTFinalResult, error) {
	h, ok := handle.(*grpcSTTHandle)
	if !ok {
		return nil, nil, fmt.Errorf("invalid handle type for service proxy")
	}

	if len(chunk) == 0 {
		return nil, nil, nil
	}

	// Send audio chunk
	audioReq := &sttv1.StreamTranscribeRequest{
		Request: &sttv1.StreamTranscribeRequest_AudioChunk{
			AudioChunk: chunk,
		},
	}

	if err := h.stream.Send(audioReq); err != nil {
		p.logger.Error("failed to send audio chunk", zap.Error(err))
		return nil, nil, fmt.Errorf("failed to send audio: %w", err)
	}

	// Receive response (partial or final)
	resp, err := h.stream.Recv()
	if err != nil {
		if err == io.EOF {
			// Stream closed by server
			return nil, nil, nil
		}
		p.logger.Error("failed to receive transcription result", zap.Error(err))
		return nil, nil, fmt.Errorf("failed to receive result: %w", err)
	}

	var partial *STTPartialResult
	var final *STTFinalResult

	switch result := resp.GetResult().(type) {
	case *sttv1.StreamTranscribeResponse_Partial:
		if result.Partial != nil {
			partial = &STTPartialResult{
				Text:       result.Partial.Text,
				Confidence: result.Partial.Confidence,
			}
		}

	case *sttv1.StreamTranscribeResponse_Final:
		if result.Final != nil {
			duration := result.Final.EndMs - result.Final.StartMs
			final = &STTFinalResult{
				Text:       result.Final.Text,
				Confidence: result.Final.Confidence,
				DurationMs: duration,
			}
		}
	}

	return partial, final, nil
}

// EndStream closes the audio stream and returns any remaining final transcription.
func (p *ServiceProxySTTProvider) EndStream(ctx context.Context, handle STTStreamHandle) (*STTFinalResult, error) {
	h, ok := handle.(*grpcSTTHandle)
	if !ok {
		return nil, fmt.Errorf("invalid handle type for service proxy")
	}

	// Signal end of stream
	if err := h.stream.CloseSend(); err != nil {
		p.logger.Warn("error closing send on stream", zap.Error(err))
		// Continue to try receiving remaining results
	}

	var lastFinal *STTFinalResult

	// Receive any remaining responses
	for {
		resp, err := h.stream.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			p.logger.Warn("error receiving final results", zap.Error(err))
			break
		}

		if final := resp.GetFinal(); final != nil {
			duration := final.EndMs - final.StartMs
			lastFinal = &STTFinalResult{
				Text:       final.Text,
				Confidence: final.Confidence,
				DurationMs: duration,
			}
		}
	}

	p.logger.Info("stream ended", zap.String("handle_id", h.ID()))

	return lastFinal, nil
}

// Close releases resources associated with the stream handle.
func (p *ServiceProxySTTProvider) Close(handle STTStreamHandle) error {
	h, ok := handle.(*grpcSTTHandle)
	if !ok {
		return fmt.Errorf("invalid handle type for service proxy")
	}

	h.cancel()
	return nil
}
