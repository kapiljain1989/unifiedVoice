package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMClient interface {
	Chat(ctx context.Context, messages []LLMMessage, systemPrompt string, maxTokens int) (string, error)
	StreamChat(ctx context.Context, messages []LLMMessage, systemPrompt string, maxTokens int) (<-chan string, error)
	Name() string
}

type LLMProvider struct {
	agentEngineURL string
}

func NewLLMProvider(agentEngineURL string) *LLMProvider {
	return &LLMProvider{agentEngineURL: agentEngineURL}
}

func (p *LLMProvider) Client(provider, model string) LLMClient {
	return &AgentEngineLLMClient{provider: p, model: model, llmProvider: provider}
}

type AgentEngineLLMClient struct {
	provider    *LLMProvider
	model       string
	llmProvider string
}

func (c *AgentEngineLLMClient) Name() string { return c.llmProvider + ":" + c.model }

func (c *AgentEngineLLMClient) Chat(ctx context.Context, messages []LLMMessage, systemPrompt string, maxTokens int) (string, error) {
	allMessages := make([]map[string]string, 0, len(messages)+1)
	if systemPrompt != "" {
		allMessages = append(allMessages, map[string]string{"role": "system", "content": systemPrompt})
	}
	for _, m := range messages {
		allMessages = append(allMessages, map[string]string{"role": m.Role, "content": m.Content})
	}

	tenantID := envOr("DEFAULT_TENANT_ID", "default")
	payload, _ := json.Marshal(map[string]any{
		"tenant_id":   tenantID,
		"messages":    allMessages,
		"max_tokens":  maxTokens,
		"temperature": 0.7,
		"model":       c.model,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", c.provider.agentEngineURL+"/internal/v1/llm/complete", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("agent-engine LLM: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("agent-engine LLM %d: %s", resp.StatusCode, b)
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding LLM response: %w", err)
	}
	return result.Text, nil
}

func (c *AgentEngineLLMClient) StreamChat(ctx context.Context, messages []LLMMessage, systemPrompt string, maxTokens int) (<-chan string, error) {
	text, err := c.Chat(ctx, messages, systemPrompt, maxTokens)
	if err != nil {
		return nil, err
	}
	ch := make(chan string, 1)
	go func() {
		ch <- text
		close(ch)
	}()
	return ch, nil
}
