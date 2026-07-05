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
	"golang.org/x/oauth2/google"

	"github.com/unifiedvoice/pkg/observability"
)

// VertexClaudeConfig holds configuration for Google Vertex AI Claude provider.
type VertexClaudeConfig struct {
	ProjectID string `mapstructure:"project_id"` // GCP project ID (required)
	Location  string `mapstructure:"location"`   // GCP region (defaults to "us-east5")
	Model     string `mapstructure:"model"`      // Claude model (defaults to "claude-sonnet-4-5")
}

// VertexClaudeLLMProvider implements LLMStreamingProvider for Google Vertex AI Claude models.
// It uses service account credentials from the environment (GOOGLE_APPLICATION_CREDENTIALS).
type VertexClaudeLLMProvider struct {
	projectID string
	location  string
	model     string
	client    *http.Client
	logger    *zap.Logger
}

// NewVertexClaudeLLMProvider creates a new Vertex AI Claude provider.
// Requires a valid GCP project ID. Location defaults to "us-east5", model to "claude-sonnet-4-5".
// GCP credentials are loaded from GOOGLE_APPLICATION_CREDENTIALS environment variable.
//
// Example:
//
//	provider, err := NewVertexClaudeLLMProvider(VertexClaudeConfig{
//		ProjectID: "my-gcp-project",
//		Location:  "us-east5",
//		Model:     "claude-sonnet-4-5",
//	})
func NewVertexClaudeLLMProvider(cfg VertexClaudeConfig) (LLMStreamingProvider, error) {
	if cfg.ProjectID == "" {
		return nil, fmt.Errorf("vertex project_id is required")
	}
	if cfg.Location == "" {
		cfg.Location = "us-east5"
	}
	if cfg.Model == "" {
		cfg.Model = "claude-sonnet-4-5"
	}
	return &VertexClaudeLLMProvider{
		projectID: cfg.ProjectID,
		location:  cfg.Location,
		model:     cfg.Model,
		client:    &http.Client{Timeout: 120 * time.Second},
		logger:    observability.Logger().Named("llm-vertex-claude"),
	}, nil
}

type vertexClaudeRequest struct {
	AnthropicVersion string                `json:"anthropic_version"`
	Messages         []vertexClaudeMessage `json:"messages"`
	System           string                `json:"system,omitempty"`
	MaxTokens        int                   `json:"max_tokens"`
	Temperature      float64               `json:"temperature,omitempty"`
	Stream           bool                  `json:"stream"`
	Tools            []vertexClaudeTool    `json:"tools,omitempty"`
}

type vertexClaudeMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type vertexClaudeTool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"input_schema"`
}

type vertexClaudeContentBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type vertexClaudeSSEEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index,omitempty"`
	Delta *struct {
		Type        string `json:"type,omitempty"`
		Text        string `json:"text,omitempty"`
		PartialJSON string `json:"partial_json,omitempty"`
	} `json:"delta,omitempty"`
	ContentBlock *vertexClaudeContentBlock `json:"content_block,omitempty"`
	Message      *struct {
		Usage *struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage,omitempty"`
	} `json:"message,omitempty"`
	Usage *struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage,omitempty"`
}

// StreamCompletion sends a streaming completion request to Vertex AI Claude and returns a channel of LLMChunks.
// Converts OpenAI-style messages to Anthropic/Claude format.
// Supports tool use and includes token usage in the final chunk.
// The returned channel is closed after LLMChunkDone or LLMChunkError is sent.
func (p *VertexClaudeLLMProvider) StreamCompletion(ctx context.Context, messages []LLMMessage, tools []LLMToolDefinition, config LLMConfig) (<-chan LLMChunk, error) {
	model := config.Model
	if model == "" {
		model = p.model
	}

	var systemPrompt string
	var claudeMessages []vertexClaudeMessage
	for _, m := range messages {
		if m.Role == "system" {
			systemPrompt = m.Content
			continue
		}

		if m.Role == "tool" {
			claudeMessages = append(claudeMessages, vertexClaudeMessage{
				Role: "user",
				Content: []map[string]interface{}{
					{
						"type":        "tool_result",
						"tool_use_id": m.ToolCallID,
						"content":     m.Content,
					},
				},
			})
			continue
		}

		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			var blocks []map[string]interface{}
			if m.Content != "" {
				blocks = append(blocks, map[string]interface{}{
					"type": "text",
					"text": m.Content,
				})
			}
			for _, tc := range m.ToolCalls {
				blocks = append(blocks, map[string]interface{}{
					"type":  "tool_use",
					"id":    tc.ID,
					"name":  tc.Function.Name,
					"input": json.RawMessage(tc.Function.Arguments),
				})
			}
			claudeMessages = append(claudeMessages, vertexClaudeMessage{
				Role:    "assistant",
				Content: blocks,
			})
			continue
		}

		claudeMessages = append(claudeMessages, vertexClaudeMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	maxTokens := config.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096
	}

	reqBody := vertexClaudeRequest{
		AnthropicVersion: "vertex-2023-10-16",
		Messages:         claudeMessages,
		System:           systemPrompt,
		MaxTokens:        maxTokens,
		Temperature:      config.Temperature,
		Stream:           true,
	}

	if len(tools) > 0 {
		var claudeTools []vertexClaudeTool
		for _, t := range tools {
			claudeTools = append(claudeTools, vertexClaudeTool{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				InputSchema: t.Function.Parameters,
			})
		}
		reqBody.Tools = claudeTools
	}

	bodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	token, err := p.getAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting access token: %w", err)
	}

	endpoint := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/anthropic/models/%s:streamRawPredict",
		p.location, p.projectID, p.location, model,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Vertex Claude error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	out := make(chan LLMChunk, 64)
	go p.readSSE(ctx, resp.Body, out)

	return out, nil
}

// getAccessToken retrieves a GCP access token using service account credentials.
func (p *VertexClaudeLLMProvider) getAccessToken(ctx context.Context) (string, error) {
	creds, err := google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return "", fmt.Errorf("finding default credentials: %w", err)
	}
	token, err := creds.TokenSource.Token()
	if err != nil {
		return "", fmt.Errorf("getting token: %w", err)
	}
	return token.AccessToken, nil
}

// readSSE parses Server-Sent Events from Vertex AI Claude streaming response and sends LLMChunks.
// Handles text deltas, tool use (tool_use), and token usage statistics.
func (p *VertexClaudeLLMProvider) readSSE(ctx context.Context, body io.ReadCloser, out chan<- LLMChunk) {
	defer close(out)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 256*1024), 256*1024)

	var activeToolCallID string
	var activeToolCallName string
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

		var event vertexClaudeSSEEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			p.logger.Warn("failed to parse SSE event", zap.Error(err))
			continue
		}

		switch event.Type {
		case "content_block_start":
			if event.ContentBlock != nil && event.ContentBlock.Type == "tool_use" {
				activeToolCallID = event.ContentBlock.ID
				activeToolCallName = event.ContentBlock.Name
				out <- LLMChunk{
					Type:         LLMChunkToolCallDelta,
					ToolCallID:   activeToolCallID,
					ToolCallName: activeToolCallName,
				}
			}

		case "content_block_delta":
			if event.Delta == nil {
				continue
			}
			switch event.Delta.Type {
			case "text_delta":
				out <- LLMChunk{
					Type: LLMChunkTextDelta,
					Text: event.Delta.Text,
				}
			case "input_json_delta":
				out <- LLMChunk{
					Type:                LLMChunkToolCallDelta,
					ToolCallID:          activeToolCallID,
					ToolCallName:        activeToolCallName,
					ToolCallArgFragment: event.Delta.PartialJSON,
				}
			}

		case "content_block_stop":
			activeToolCallID = ""
			activeToolCallName = ""

		case "message_delta":
			if event.Usage != nil {
				lastUsage = &LLMUsage{
					PromptTokens:     event.Usage.InputTokens,
					CompletionTokens: event.Usage.OutputTokens,
					TotalTokens:      event.Usage.InputTokens + event.Usage.OutputTokens,
				}
			}

		case "message_start":
			if event.Message != nil && event.Message.Usage != nil {
				lastUsage = &LLMUsage{
					PromptTokens: event.Message.Usage.InputTokens,
				}
			}

		case "message_stop":
			out <- LLMChunk{Type: LLMChunkDone, Usage: lastUsage}
			return
		}
	}

	if err := scanner.Err(); err != nil {
		out <- LLMChunk{Type: LLMChunkError, Error: fmt.Errorf("reading SSE stream: %w", err)}
	}
}
