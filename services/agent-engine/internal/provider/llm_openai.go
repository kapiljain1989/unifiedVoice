package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

// OpenAILLMProvider implements LLMStreamingProvider for OpenAI-compatible APIs.
// It supports gpt-4, gpt-4-turbo, gpt-3.5-turbo and other OpenAI models,
// as well as Anthropic's OpenAI-compatible endpoint.
type OpenAILLMProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
	logger  *zap.Logger
}

// NewOpenAILLMProvider creates a new OpenAI-compatible LLM provider.
// If baseURL is empty, defaults to "https://api.openai.com".
// apiKey can be empty for authenticated local services.
//
// Example:
//
//	provider := NewOpenAILLMProvider("sk-...", "https://api.openai.com")
func NewOpenAILLMProvider(apiKey, baseURL string) LLMStreamingProvider {
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	return &OpenAILLMProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		client:  &http.Client{Timeout: 120 * time.Second},
		logger:  observability.Logger().Named("llm-openai"),
	}
}

type openAIChatRequest struct {
	Model         string              `json:"model"`
	Messages      []openAIChatMessage `json:"messages"`
	Stream        bool                `json:"stream"`
	StreamOptions *streamOptions      `json:"stream_options,omitempty"`
	Temperature   float64             `json:"temperature,omitempty"`
	MaxTokens     int                 `json:"max_tokens,omitempty"`
	Tools         []LLMToolDefinition `json:"tools,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type openAIChatMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []LLMToolCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
}

type openAISSEResponse struct {
	Choices []openAIChoice `json:"choices"`
	Usage   *LLMUsage      `json:"usage,omitempty"`
}

type openAIChoice struct {
	Delta        openAIDelta `json:"delta"`
	FinishReason *string     `json:"finish_reason"`
}

type openAIDelta struct {
	Content   string              `json:"content,omitempty"`
	ToolCalls []openAIToolCallDelta `json:"tool_calls,omitempty"`
}

type openAIToolCallDelta struct {
	Index    int                    `json:"index"`
	ID       string                 `json:"id,omitempty"`
	Type     string                 `json:"type,omitempty"`
	Function openAIFunctionDelta    `json:"function,omitempty"`
}

type openAIFunctionDelta struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

// StreamCompletion sends a streaming completion request to the OpenAI API and returns a channel of LLMChunks.
// Supports tool (function) calling and includes token usage in the final chunk.
// The returned channel is closed after LLMChunkDone or LLMChunkError is sent.
func (p *OpenAILLMProvider) StreamCompletion(ctx context.Context, messages []LLMMessage, tools []LLMToolDefinition, config LLMConfig) (<-chan LLMChunk, error) {
	chatMessages := make([]openAIChatMessage, len(messages))
	for i, m := range messages {
		chatMessages[i] = openAIChatMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCalls:  m.ToolCalls,
			ToolCallID: m.ToolCallID,
		}
	}

	reqBody := openAIChatRequest{
		Model:         config.Model,
		Messages:      chatMessages,
		Stream:        true,
		StreamOptions: &streamOptions{IncludeUsage: true},
		Temperature:   config.Temperature,
		MaxTokens:     config.MaxTokens,
	}
	if len(tools) > 0 {
		reqBody.Tools = tools
	}

	bodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/chat/completions", bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenAI LLM error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	out := make(chan LLMChunk, 64)
	go p.readSSE(ctx, resp.Body, out)

	return out, nil
}

// readSSE parses Server-Sent Events from the OpenAI streaming response and sends LLMChunks.
// Handles text deltas, tool calls, and token usage statistics.
func (p *OpenAILLMProvider) readSSE(ctx context.Context, body io.ReadCloser, out chan<- LLMChunk) {
	defer close(out)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	var lastUsage *LLMUsage

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			out <- LLMChunk{Type: LLMChunkError, Error: ctx.Err()}
			return
		default:
		}

		line := scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			out <- LLMChunk{Type: LLMChunkDone, Usage: lastUsage}
			return
		}

		var sseResp openAISSEResponse
		if err := json.Unmarshal([]byte(data), &sseResp); err != nil {
			p.logger.Warn("failed to parse SSE chunk", zap.Error(err))
			continue
		}

		if sseResp.Usage != nil {
			lastUsage = sseResp.Usage
		}

		if len(sseResp.Choices) == 0 {
			continue
		}

		choice := sseResp.Choices[0]
		delta := choice.Delta

		if delta.Content != "" {
			out <- LLMChunk{
				Type: LLMChunkTextDelta,
				Text: delta.Content,
			}
		}

		for _, tc := range delta.ToolCalls {
			out <- LLMChunk{
				Type:                LLMChunkToolCallDelta,
				ToolCallID:          tc.ID,
				ToolCallName:        tc.Function.Name,
				ToolCallArgFragment: tc.Function.Arguments,
			}
		}
	}

	if err := scanner.Err(); err != nil {
		out <- LLMChunk{Type: LLMChunkError, Error: fmt.Errorf("reading SSE stream: %w", err)}
	}
}
