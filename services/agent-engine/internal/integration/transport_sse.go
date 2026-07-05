package integration

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// SSETransport implements the Transport interface for MCP using Server-Sent Events (SSE).
//
// It establishes a bidirectional connection using an SSE stream for receiving messages
// and HTTP POST for sending. The server provides the send endpoint via the first SSE event.
//
// Example usage:
//
//	transport, err := NewSSETransport("https://mcp.example.com/api/mcp")
//	if err != nil {
//		return err
//	}
//	client := NewMCPClient(transport, "sse://mcp.example.com")
//	if err := client.Initialize(ctx); err != nil {
//		return err
//	}
type SSETransport struct {
	baseURL    string
	httpClient *http.Client
	eventCh    chan []byte
	sendURL    string
	cancel     context.CancelFunc
	mu         sync.Mutex
}

// NewSSETransport creates a new SSE transport for MCP.
//
// It connects to baseURL+"/sse" and waits for the first event to determine
// the send endpoint. If no event is received within 10 seconds, an error is returned.
//
// The HTTP client has no timeout to allow long-lived SSE connections.
// The transport spawns a background goroutine to read SSE events.
func NewSSETransport(baseURL string) (*SSETransport, error) {
	ctx, cancel := context.WithCancel(context.Background())

	t := &SSETransport{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 0},
		eventCh:    make(chan []byte, 64),
		cancel:     cancel,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/sse", nil)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("creating SSE request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("connecting to SSE endpoint: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		return nil, fmt.Errorf("SSE endpoint returned HTTP %d", resp.StatusCode)
	}

	go t.readSSE(ctx, resp)

	// Wait for the endpoint URL (first event)
	select {
	case <-time.After(10 * time.Second):
		cancel()
		return nil, fmt.Errorf("timeout waiting for SSE endpoint event")
	case msg := <-t.eventCh:
		t.sendURL = string(msg)
		if !strings.HasPrefix(t.sendURL, "http") {
			t.sendURL = baseURL + "/" + strings.TrimPrefix(t.sendURL, "/")
		}
	}

	return t, nil
}

// readSSE is a background goroutine that parses Server-Sent Events from the response stream.
// It extracts the "data: " lines and sends them to the event channel.
func (t *SSETransport) readSSE(ctx context.Context, resp *http.Response) {
	defer resp.Body.Close()
	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
		}

		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			select {
			case t.eventCh <- []byte(data):
			case <-ctx.Done():
				return
			}
		}
	}
}

// Send sends a JSON-RPC message to the send endpoint via HTTP POST.
//
// The send endpoint is provided by the server via the first SSE event.
// Returns an error if the endpoint has not been established or the HTTP request fails.
func (t *SSETransport) Send(ctx context.Context, msg []byte) error {
	t.mu.Lock()
	url := t.sendURL
	t.mu.Unlock()

	if url == "" {
		return fmt.Errorf("send URL not established")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(msg))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending message: %w", err)
	}
	resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("server returned HTTP %d", resp.StatusCode)
	}

	return nil
}

// Receive waits for a message from the SSE stream.
//
// Blocks until a message is available or the context is cancelled.
// Returns an error if the SSE connection is closed.
func (t *SSETransport) Receive(ctx context.Context) ([]byte, error) {
	select {
	case msg, ok := <-t.eventCh:
		if !ok {
			return nil, fmt.Errorf("SSE connection closed")
		}
		return msg, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close cancels the context, which stops the SSE reader goroutine and closes the connection.
func (t *SSETransport) Close() error {
	t.cancel()
	return nil
}
