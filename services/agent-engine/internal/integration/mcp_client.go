package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
)

type Transport interface {
	Send(ctx context.Context, msg []byte) error
	Receive(ctx context.Context) ([]byte, error)
	Close() error
}

type ToolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

type ToolResult struct {
	Content []ToolResultContent `json:"content"`
	IsError bool                `json:"isError"`
}

type ToolResultContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

const maxResultBytes = 10240

type MCPClient struct {
	transport   Transport
	serverURI   string
	tools       []ToolDefinition
	initialized bool
	nextID      atomic.Int64
}

func NewMCPClient(transport Transport, serverURI string) *MCPClient {
	return &MCPClient{
		transport: transport,
		serverURI: serverURI,
	}
}

func (c *MCPClient) Initialize(ctx context.Context) error {
	resp, err := c.call(ctx, "initialize", map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]interface{}{},
		"clientInfo": map[string]interface{}{
			"name":    "unifiedvoice-agent-engine",
			"version": "1.0",
		},
	})
	if err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	_ = resp

	notif := jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	}
	notifBytes, _ := json.Marshal(notif)
	if err := c.transport.Send(ctx, notifBytes); err != nil {
		return fmt.Errorf("sending initialized notification: %w", err)
	}

	c.initialized = true
	return nil
}

func (c *MCPClient) ListTools(ctx context.Context) ([]ToolDefinition, error) {
	if !c.initialized {
		return nil, fmt.Errorf("client not initialized")
	}

	resp, err := c.call(ctx, "tools/list", nil)
	if err != nil {
		return nil, fmt.Errorf("tools/list: %w", err)
	}

	var result struct {
		Tools []ToolDefinition `json:"tools"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("parsing tools response: %w", err)
	}

	c.tools = result.Tools
	return result.Tools, nil
}

func (c *MCPClient) CallTool(ctx context.Context, name string, arguments interface{}) (*ToolResult, error) {
	if !c.initialized {
		return nil, fmt.Errorf("client not initialized")
	}

	resp, err := c.call(ctx, "tools/call", map[string]interface{}{
		"name":      name,
		"arguments": arguments,
	})
	if err != nil {
		return nil, fmt.Errorf("tools/call %s: %w", name, err)
	}

	if len(resp) > maxResultBytes {
		resp = resp[:maxResultBytes]
	}

	var result ToolResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("parsing tool result: %w", err)
	}

	return &result, nil
}

type PromptDefinition struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Arguments   []PromptArgument   `json:"arguments,omitempty"`
}

type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

type PromptMessage struct {
	Role    string              `json:"role"`
	Content PromptMessageContent `json:"content"`
}

type PromptMessageContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type PromptResult struct {
	Description string          `json:"description,omitempty"`
	Messages    []PromptMessage `json:"messages"`
}

func (c *MCPClient) ListPrompts(ctx context.Context) ([]PromptDefinition, error) {
	if !c.initialized {
		return nil, fmt.Errorf("client not initialized")
	}

	resp, err := c.call(ctx, "prompts/list", nil)
	if err != nil {
		return nil, fmt.Errorf("prompts/list: %w", err)
	}

	var result struct {
		Prompts []PromptDefinition `json:"prompts"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("parsing prompts response: %w", err)
	}

	return result.Prompts, nil
}

func (c *MCPClient) GetPrompt(ctx context.Context, name string, arguments map[string]string) (*PromptResult, error) {
	if !c.initialized {
		return nil, fmt.Errorf("client not initialized")
	}

	resp, err := c.call(ctx, "prompts/get", map[string]interface{}{
		"name":      name,
		"arguments": arguments,
	})
	if err != nil {
		return nil, fmt.Errorf("prompts/get %s: %w", name, err)
	}

	var result PromptResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("parsing prompt result: %w", err)
	}

	return &result, nil
}

func (c *MCPClient) Tools() []ToolDefinition {
	return c.tools
}

func (c *MCPClient) ServerURI() string {
	return c.serverURI
}

func (c *MCPClient) Close() error {
	return c.transport.Close()
}

func (c *MCPClient) call(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	id := c.nextID.Add(1)
	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	reqBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	if err := c.transport.Send(ctx, reqBytes); err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	respBytes, err := c.transport.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("receiving response: %w", err)
	}

	var resp jsonRPCResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("JSON-RPC error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	return resp.Result, nil
}
