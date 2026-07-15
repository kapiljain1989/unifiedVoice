package provider

import (
	"context"
	"fmt"
	"io"
	"sync"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	ttsv1 "github.com/unifiedvoice/proto/gen/tts/v1"
)

// ServiceProxyTTSProvider implements TTSStreamingProvider by delegating to the TTS gRPC service.
// This provider dials the TTS service (e.g., "tts:8096") and streams audio synthesis requests.
type ServiceProxyTTSProvider struct {
	addr     string
	tenantID string
	logger   *zap.Logger

	mu   sync.Mutex
	conn *grpc.ClientConn
}

// NewServiceProxyTTSProvider creates a new service proxy TTS provider.
// addr should be the gRPC address of the TTS service (e.g., "tts:8096").
// tenantID is the tenant context for all synthesis requests.
func NewServiceProxyTTSProvider(addr, tenantID string, logger *zap.Logger) *ServiceProxyTTSProvider {
	return &ServiceProxyTTSProvider{
		addr:     addr,
		tenantID: tenantID,
		logger:   logger.Named("tts-service-proxy"),
	}
}

// dial establishes a lazy gRPC connection to the TTS service.
// Connections are reused and protected by a mutex.
func (p *ServiceProxyTTSProvider) dial() (*grpc.ClientConn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.conn != nil {
		return p.conn, nil
	}

	conn, err := grpc.NewClient(p.addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial TTS service: %w", err)
	}

	p.conn = conn
	return conn, nil
}

// Close closes the underlying gRPC connection if it exists.
func (p *ServiceProxyTTSProvider) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// Synthesize converts text to speech by delegating to the TTS gRPC service.
// It returns a channel of PCM audio chunks that streams until synthesis is complete.
// The channel is closed when the stream ends or an error occurs.
func (p *ServiceProxyTTSProvider) Synthesize(ctx context.Context, text string, config TTSConfig) (<-chan []byte, error) {
	conn, err := p.dial()
	if err != nil {
		return nil, err
	}

	client := ttsv1.NewStreamingTTSServiceClient(conn)

	// Map TTS config to gRPC request.
	voice := config.Voice
	if voice == "" {
		voice = "alloy"
	}
	speed := config.Speed
	if speed == 0 {
		speed = 1.0
	}
	format := config.Format
	if format == "" {
		format = "mp3"
	}

	req := &ttsv1.StreamSynthesizeRequest{
		TenantId: p.tenantID,
		Text:     text,
		Voice:    voice,
		Speed:    speed,
		Format:   format,
		Provider: "auto",
		Language: config.Language,
	}

	stream, err := client.StreamSynthesize(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to start synthesis stream: %w", err)
	}

	// Create output channel and start a goroutine to stream audio.
	out := make(chan []byte, 64)
	go p.streamAudio(ctx, stream, out)

	return out, nil
}

// streamAudio reads audio chunks from the gRPC stream and sends them via a channel.
// It closes the channel when the stream ends or an error occurs.
func (p *ServiceProxyTTSProvider) streamAudio(
	ctx context.Context,
	stream grpc.ServerStreamingClient[ttsv1.StreamSynthesizeResponse],
	out chan<- []byte,
) {
	defer close(out)

	for {
		select {
		case <-ctx.Done():
			p.logger.Debug("synthesis stream cancelled")
			return
		default:
		}

		resp, err := stream.Recv()
		if err == io.EOF {
			p.logger.Debug("synthesis stream completed")
			return
		}
		if err != nil {
			p.logger.Error("error reading synthesis stream", zap.Error(err))
			return
		}

		if len(resp.AudioChunk) > 0 {
			select {
			case out <- resp.AudioChunk:
			case <-ctx.Done():
				p.logger.Debug("synthesis stream cancelled")
				return
			}
		}

		if resp.IsLast {
			return
		}
	}
}
