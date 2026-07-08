package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

type STTClient struct {
	agentEngineURL string
	httpClient     *http.Client
}

func NewSTTClient(agentEngineURL string) *STTClient {
	return &STTClient{
		agentEngineURL: agentEngineURL,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *STTClient) Transcribe(ctx context.Context, wav []byte, language string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile("file", "audio.wav")
	if err != nil {
		return "", fmt.Errorf("creating form file: %w", err)
	}
	if _, err := part.Write(wav); err != nil {
		return "", fmt.Errorf("writing audio: %w", err)
	}

	tenantID := envOr("DEFAULT_TENANT_ID", "default")
	w.WriteField("tenant_id", tenantID)
	if language != "" {
		w.WriteField("language", language)
	}
	w.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", c.agentEngineURL+"/internal/v1/stt/transcribe", &body)
	if err != nil {
		return "", fmt.Errorf("creating STT request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("agent-engine STT: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("agent-engine STT %d: %s", resp.StatusCode, b)
	}

	var result struct {
		Text     string `json:"text"`
		Language string `json:"language"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding STT response: %w", err)
	}

	return result.Text, nil
}
