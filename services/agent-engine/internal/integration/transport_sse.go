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

type SSETransport struct {
	baseURL    string
	httpClient *http.Client
	eventCh    chan []byte
	sendURL    string
	cancel     context.CancelFunc
	mu         sync.Mutex
}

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

func (t *SSETransport) Close() error {
	t.cancel()
	return nil
}
