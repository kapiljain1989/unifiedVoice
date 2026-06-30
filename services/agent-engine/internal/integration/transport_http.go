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

type StreamableHTTPTransport struct {
	baseURL    string
	httpClient *http.Client
	sessionID  string
	responseCh chan []byte
	mu         sync.Mutex
}

func NewStreamableHTTPTransport(baseURL string) *StreamableHTTPTransport {
	return &StreamableHTTPTransport{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		responseCh: make(chan []byte, 64),
	}
}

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

func (t *StreamableHTTPTransport) Close() error {
	close(t.responseCh)
	return nil
}
