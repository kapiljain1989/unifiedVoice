package integration

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// StreamableHTTPTransport implements the Transport interface for MCP over HTTP.
//
// It sends JSON-RPC messages via HTTP POST and receives responses via the same channel.
// The transport maintains a session ID (if provided by the server) to track conversations.
//
// Example usage:
//
//	transport := NewStreamableHTTPTransport("https://mcp.example.com/api/mcp")
//	client := NewMCPClient(transport, "http://mcp.example.com")
//	if err := client.Initialize(ctx); err != nil {
//		return err
//	}
type StreamableHTTPTransport struct {
	baseURL    string
	httpClient *http.Client
	sessionID  string
	responseCh chan []byte
	mu         sync.Mutex
}

// NewStreamableHTTPTransport creates a new HTTP transport for MCP.
//
// baseURL is the endpoint that accepts MCP JSON-RPC messages.
// The transport uses a 30-second HTTP timeout and a buffered response channel.
func NewStreamableHTTPTransport(baseURL string) *StreamableHTTPTransport {
	return &StreamableHTTPTransport{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		responseCh: make(chan []byte, 64),
	}
}

// Send sends a JSON-RPC message to the MCP server via HTTP POST.
//
// If the server returns a session ID header, it is stored for subsequent requests.
// The response is buffered on the response channel for later retrieval via Receive.
//
// Returns an error if the HTTP request fails or the server returns a 4xx/5xx status.
func (t *StreamableHTTPTransport) Send(ctx context.Context, msg []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL, bytes.NewReader(msg))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	t.mu.Lock()
	if t.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", t.sessionID)
	}
	t.mu.Unlock()

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		t.mu.Lock()
		t.sessionID = sid
		t.mu.Unlock()
	}

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if len(body) > 0 {
		select {
		case t.responseCh <- body:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

// Receive waits for a response message that was previously buffered by Send.
//
// Blocks until a message is available or the context is cancelled.
// Returns an error if the connection is closed.
func (t *StreamableHTTPTransport) Receive(ctx context.Context) ([]byte, error) {
	select {
	case msg, ok := <-t.responseCh:
		if !ok {
			return nil, fmt.Errorf("connection closed")
		}
		return msg, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close closes the response channel and prevents further receives.
func (t *StreamableHTTPTransport) Close() error {
	close(t.responseCh)
	return nil
}
