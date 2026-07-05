package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
)

// Transport defines the interface for MCP message transport mechanisms.
// Implementations include Stdio, SSE, and HTTP transports.
type Transport interface {
	Send(ctx context.Context, msg []byte) error
	Receive(ctx context.Context) ([]byte, error)
	Close() error
}

// ToolDefinition represents a tool offered by an MCP server.
//
// It includes the tool's name, human-readable description, and a JSON schema
// for the tool's input parameters.
type ToolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// ToolResult represents the result of calling a tool via MCP.
//
// It contains one or more content items and an error flag. Results larger than
// maxResultBytes (10 KB) are truncated.
type ToolResult struct {
	Content []ToolResultContent `json:"content"`
	IsError bool                `json:"isError"`
}

// ToolResultContent is a single content item in a ToolResult.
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

// MCPClient is a Model Context Protocol client for communicating with MCP servers.
//
// It manages JSON-RPC request/response communication over a Transport, handles
// tool discovery and invocation, and manages prompts. The client must be initialized
// before use.
//
// The client automatically assigns request IDs and manages the protocol version.
type MCPClient struct {
	transport   Transport
	serverURI   string
	tools       []ToolDefinition
	initialized bool
	nextID      atomic.Int64
}

// NewMCPClient creates a new MCP client with the given transport and server URI.
//
// The client is not yet initialized. Call Initialize() before use.
//
// Example:
//
//	transport, err := NewStdioTransport("my-mcp-server", []string{}, nil)
//	if err != nil {
//		return err
//	}
//	client := NewMCPClient(transport, "stdio://my-mcp-server")
//	if err := client.Initialize(ctx); err != nil {
//		return err
//	}
//	tools, err := client.ListTools(ctx)
func NewMCPClient(transport Transport, serverURI string) *MCPClient {
	return &MCPClient{
		transport: transport,
		serverURI: serverURI,
	}
}

// Initialize establishes the MCP connection by sending the initialize request
// and initialized notification.
//
// This must be called before ListTools, CallTool, or any other operations.
// It negotiates the protocol version (2024-11-05) with the server.
//
// Returns an error if the handshake fails or the server is unreachable.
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

// ListTools retrieves all tools available from the MCP server.
//
// The client must be initialized before calling this method.
// Results are cached in the client and can also be accessed via Tools().
//
// Returns a slice of ToolDefinition describing each available tool.
// Returns an error if the client is not initialized or the server request fails.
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

// CallTool invokes a tool on the MCP server and returns its result.
//
// The tool must exist on the server (use ListTools to discover available tools).
// Arguments can be any type that marshals to JSON; the server expects them to match
// the tool's InputSchema.
//
// Results larger than maxResultBytes (10 KB) are truncated.
// The client must be initialized before calling this method.
//
// Example:
//
//	result, err := client.CallTool(ctx, "get_weather", map[string]interface{}{
//		"location": "San Francisco",
//		"unit": "celsius",
//	})
//	if err != nil {
//		return err
//	}
//	if result.IsError {
//		return fmt.Errorf("tool error: %v", result.Content)
//	}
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

// PromptDefinition represents a prompt template offered by an MCP server.
//
// Prompts are reusable message templates that can accept arguments.
type PromptDefinition struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Arguments   []PromptArgument   `json:"arguments,omitempty"`
}

// PromptArgument describes a parameter that can be passed to a prompt.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// PromptMessage is a single message in a prompt result.
type PromptMessage struct {
	Role    string              `json:"role"`
	Content PromptMessageContent `json:"content"`
}

// PromptMessageContent is the content of a single prompt message.
type PromptMessageContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// PromptResult is the result of retrieving a prompt from the server.
// It contains zero or more messages that constitute the prompt.
type PromptResult struct {
	Description string          `json:"description,omitempty"`
	Messages    []PromptMessage `json:"messages"`
}

// ListPrompts retrieves all prompts available from the MCP server.
//
// The client must be initialized before calling this method.
//
// Returns a slice of PromptDefinition describing each available prompt.
// Returns an error if the client is not initialized or the server request fails.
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

// GetPrompt retrieves a specific prompt by name and optional arguments.
//
// The prompt must exist on the server (use ListPrompts to discover available prompts).
// Arguments can be nil if the prompt does not take arguments, or a map of argument names
// to string values.
//
// The client must be initialized before calling this method.
//
// Example:
//
//	result, err := client.GetPrompt(ctx, "code_review", map[string]string{
//		"language": "go",
//	})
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

// Tools returns the cached list of tools from the most recent ListTools call.
// Returns nil if ListTools has not been called yet.
func (c *MCPClient) Tools() []ToolDefinition {
	return c.tools
}

// ServerURI returns the URI of the MCP server this client is connected to.
func (c *MCPClient) ServerURI() string {
	return c.serverURI
}

// Close closes the underlying transport connection.
// The client should not be used after Close is called.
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
