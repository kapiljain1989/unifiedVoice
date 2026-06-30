package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
)

type GraphExecutionEngine interface {
	LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credResolver CredentialResolver) (*CompiledGraph, error)
	ExecuteTurn(ctx context.Context, session *ExecutionSession, userText string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error
	RouteAudioChunk(ctx context.Context, session *ExecutionSession, audioData []byte) (*domain.OutPartialSTT, *domain.OutFinalSTT, error)
	HandleBargeIn(ctx context.Context, session *ExecutionSession) error
	Shutdown(ctx context.Context, session *ExecutionSession) error
}

type CompiledGraph struct {
	VoiceTrigger domain.GraphNode
	STTNode      domain.GraphNode
	STTConfig    domain.STTConfig
	LLMNode      domain.GraphNode
	LLMConfig    domain.LLMBrainConfig
	TTSNode      domain.GraphNode
	TTSConfig    domain.TTSConfig
	ToolNodes    []domain.GraphNode
	MemoryNode   *domain.GraphNode
	MemoryConfig *domain.ConversationMemoryConfig
	Conditionals []domain.GraphNode
	Variables    []domain.GraphNode
	Edges        []domain.GraphEdge
	ToolDefs     []LLMToolDefinition
}

type LLMToolDefinition struct {
	Type         string         `json:"type"`
	Function     LLMFunctionDef `json:"function"`
	SourceNodeID string         `json:"-"`
}

type LLMFunctionDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

type ExecutionSession struct {
	SessionID        string
	TenantID         string
	UserID           string
	Graph            *CompiledGraph
	STTProvider      provider.STTStreamingProvider
	STTHandle        provider.STTStreamHandle
	LLMProvider      provider.LLMStreamingProvider
	TTSProvider      provider.TTSStreamingProvider
	MCPClients       map[string]*integration.MCPClient
	RAGFlowClient    *integration.RAGFlowClient
	RAGFlowSessionID string
	RAGFlowChatID    string
	DatabaseService  DatabaseService
	ConvHistory      []domain.ConversationMessage
	Variables        domain.SessionVariables
	TurnNumber       int
	CurrentTurn      *domain.ConversationTurn
	AudioBuffer      *AudioBuffer
	BargeInCancel    context.CancelFunc
	MaxToolCalls     int
	TotalToolCalls   int
}

type graphExecutionEngine struct {
	credSvc         CredentialService
	providerFactory provider.ProviderFactory
	mcpPool         *integration.MCPConnectionPool
	logger          *zap.Logger
}

func NewGraphExecutionEngine(
	credSvc CredentialService,
	providerFactory provider.ProviderFactory,
	mcpPool *integration.MCPConnectionPool,
) GraphExecutionEngine {
	return &graphExecutionEngine{
		credSvc:         credSvc,
		providerFactory: providerFactory,
		mcpPool:         mcpPool,
		logger:          observability.Logger().Named("graph-engine"),
	}
}

func (e *graphExecutionEngine) LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credResolver CredentialResolver) (*CompiledGraph, error) {
	compiled := &CompiledGraph{
		Edges: graphData.Edges,
	}

	for _, node := range graphData.Nodes {
		switch node.Type {
		case domain.NodeVoiceTrigger:
			compiled.VoiceTrigger = node
		case domain.NodeSTT:
			compiled.STTNode = node
			if cfg, err := parseNodeConfig[domain.STTConfig](node); err == nil {
				compiled.STTConfig = cfg
			}
		case domain.NodeLLMBrain:
			compiled.LLMNode = node
			if cfg, err := parseNodeConfig[domain.LLMBrainConfig](node); err == nil {
				compiled.LLMConfig = cfg
			}
		case domain.NodeTTS:
			compiled.TTSNode = node
			if cfg, err := parseNodeConfig[domain.TTSConfig](node); err == nil {
				compiled.TTSConfig = cfg
			}
		case domain.NodeRAGFlow, domain.NodeMCPTool, domain.NodeDatabase:
			compiled.ToolNodes = append(compiled.ToolNodes, node)
		case domain.NodeConversationMemory:
			compiled.MemoryNode = &node
			if cfg, err := parseNodeConfig[domain.ConversationMemoryConfig](node); err == nil {
				compiled.MemoryConfig = &cfg
			}
		case domain.NodeConditional:
			compiled.Conditionals = append(compiled.Conditionals, node)
		case domain.NodeVariable:
			compiled.Variables = append(compiled.Variables, node)
		}
	}

	for _, toolNode := range compiled.ToolNodes {
		switch toolNode.Type {
		case domain.NodeMCPTool:
			mcpCfg, err := parseNodeConfig[domain.MCPToolConfig](toolNode)
			if err != nil {
				continue
			}
			for _, toolName := range mcpCfg.SelectedTools {
				compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
					Type: "function",
					Function: LLMFunctionDef{
						Name:        toolName,
						Description: "MCP tool: " + toolName,
						Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
					},
					SourceNodeID: toolNode.ID,
				})
			}
		case domain.NodeRAGFlow:
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "search_knowledge",
					Description: "Search the knowledge base for relevant information",
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"query": map[string]interface{}{
								"type":        "string",
								"description": "The search query",
							},
						},
						"required": []string{"query"},
					},
				},
				SourceNodeID: toolNode.ID,
			})

		case domain.NodeDatabase:
			dbCfg, err := parseNodeConfig[domain.DatabaseConfig](toolNode)
			if err != nil {
				continue
			}
			if dbCfg.Mode == "text_to_sql" {
				compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
					Type: "function",
					Function: LLMFunctionDef{
						Name:        "query_database",
						Description: "Query the connected database using natural language. The system will generate and execute the appropriate SQL.",
						Parameters: map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"question": map[string]interface{}{
									"type":        "string",
									"description": "Natural language question about the data",
								},
							},
							"required": []string{"question"},
						},
					},
					SourceNodeID: toolNode.ID,
				})
			} else {
				compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
					Type: "function",
					Function: LLMFunctionDef{
						Name:        "run_saved_query",
						Description: "Execute a pre-configured database query to retrieve relevant data",
						Parameters: map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"params": map[string]interface{}{
									"type":        "object",
									"description": "Optional parameters for the query template",
								},
							},
						},
					},
					SourceNodeID: toolNode.ID,
				})
			}
		}
	}

	return compiled, nil
}

func (e *graphExecutionEngine) ExecuteTurn(ctx context.Context, session *ExecutionSession, userText string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error {
	session.TurnNumber++
	now := time.Now()
	session.CurrentTurn = &domain.ConversationTurn{
		TurnNumber:   session.TurnNumber,
		UserText:     userText,
		STTStartedAt: now,
	}

	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    session.Graph.LLMNode.ID,
		NodeType:  string(domain.NodeLLMBrain),
		Event:     "enter",
		Timestamp: now.UnixMilli(),
	}

	messages := e.buildContext(session, userText)

	var tools []provider.LLMToolDefinition
	if session.Graph.LLMConfig.ToolsEnabled && len(session.Graph.ToolDefs) > 0 {
		for _, td := range session.Graph.ToolDefs {
			tools = append(tools, provider.LLMToolDefinition{
				Type: td.Type,
				Function: provider.LLMFunctionDef{
					Name:        td.Function.Name,
					Description: td.Function.Description,
					Parameters:  td.Function.Parameters,
				},
			})
		}
	}

	llmConfig := provider.LLMConfig{
		Model:       session.Graph.LLMConfig.Model,
		Temperature: session.Graph.LLMConfig.Temperature,
		MaxTokens:   session.Graph.LLMConfig.MaxTokens,
	}

	session.ConvHistory = append(session.ConvHistory,
		domain.ConversationMessage{Role: "user", Content: userText},
	)

	return e.streamLLMAndTTS(ctx, session, messages, tools, llmConfig, audioOut, traceOut, 0)
}

func (e *graphExecutionEngine) streamLLMAndTTS(
	ctx context.Context,
	session *ExecutionSession,
	messages []provider.LLMMessage,
	tools []provider.LLMToolDefinition,
	llmConfig provider.LLMConfig,
	audioOut chan<- []byte,
	traceOut chan<- domain.OutTraceEvent,
	turnToolCallCount int,
) error {
	stream, err := session.LLMProvider.StreamCompletion(ctx, messages, tools, llmConfig)
	if err != nil {
		return fmt.Errorf("starting LLM stream: %w", err)
	}

	sentenceBuffer := ""
	fullResponse := ""
	toolCallAccumulator := make(map[string]*pendingToolCall)
	firstToken := true

	for chunk := range stream {
		switch chunk.Type {
		case provider.LLMChunkTextDelta:
			if firstToken {
				session.CurrentTurn.LLMFirstToken = time.Now()
				firstToken = false
			}
			sentenceBuffer += chunk.Text
			fullResponse += chunk.Text

			if boundary := findSentenceBoundary(sentenceBuffer); boundary >= 0 {
				sentence := sentenceBuffer[:boundary+1]
				sentenceBuffer = sentenceBuffer[boundary+1:]

				ttsCtx, ttsCancel := context.WithCancel(ctx)
				session.BargeInCancel = ttsCancel
				go e.streamTTSToClient(ttsCtx, session, sentence, audioOut, traceOut)
			}

		case provider.LLMChunkToolCallDelta:
			tc, ok := toolCallAccumulator[chunk.ToolCallID]
			if !ok {
				tc = &pendingToolCall{ID: chunk.ToolCallID, Name: chunk.ToolCallName}
				toolCallAccumulator[chunk.ToolCallID] = tc
			}
			if chunk.ToolCallName != "" && tc.Name == "" {
				tc.Name = chunk.ToolCallName
			}
			tc.ArgumentsBuffer += chunk.ToolCallArgFragment

		case provider.LLMChunkDone:
			// handled below

		case provider.LLMChunkError:
			return fmt.Errorf("LLM stream error: %w", chunk.Error)
		}
	}

	if len(toolCallAccumulator) > 0 {
		turnToolCallCount += len(toolCallAccumulator)
		if turnToolCallCount > session.MaxToolCalls {
			limitMsg := "I've reached the maximum number of tool calls for this turn."
			session.ConvHistory = append(session.ConvHistory,
				domain.ConversationMessage{Role: "assistant", Content: limitMsg},
			)
			go e.streamTTSToClient(ctx, session, limitMsg, audioOut, traceOut)
			return nil
		}

		session.TotalToolCalls += len(toolCallAccumulator)
		if session.TotalToolCalls > 50 {
			limitMsg := "I've reached the maximum number of tool calls for this session."
			session.ConvHistory = append(session.ConvHistory,
				domain.ConversationMessage{Role: "assistant", Content: limitMsg},
			)
			go e.streamTTSToClient(ctx, session, limitMsg, audioOut, traceOut)
			return nil
		}

		results := e.parallelToolDispatch(ctx, session, toolCallAccumulator, traceOut)

		var llmToolCalls []provider.LLMToolCall
		for _, tc := range toolCallAccumulator {
			llmToolCalls = append(llmToolCalls, provider.LLMToolCall{
				ID:   tc.ID,
				Type: "function",
				Function: provider.LLMFunctionCall{
					Name:      tc.Name,
					Arguments: tc.ArgumentsBuffer,
				},
			})
		}

		messages = append(messages, provider.LLMMessage{
			Role:      "assistant",
			Content:   fullResponse,
			ToolCalls: llmToolCalls,
		})

		for _, r := range results {
			content := r.Content
			if r.Error != nil {
				content = "Error: " + r.Error.Error()
			}
			messages = append(messages, provider.LLMMessage{
				Role:       "tool",
				Content:    content,
				ToolCallID: r.CallID,
			})
		}

		return e.streamLLMAndTTS(ctx, session, messages, tools, llmConfig, audioOut, traceOut, turnToolCallCount)
	}

	if sentenceBuffer != "" {
		go e.streamTTSToClient(ctx, session, sentenceBuffer, audioOut, traceOut)
	}

	session.ConvHistory = append(session.ConvHistory,
		domain.ConversationMessage{Role: "assistant", Content: fullResponse},
	)

	session.CurrentTurn.AgentText = fullResponse
	session.CurrentTurn.CompletedAt = time.Now()

	elapsed := time.Since(session.CurrentTurn.STTStartedAt).Milliseconds()
	elapsedInt := int(elapsed)
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     session.Graph.LLMNode.ID,
		NodeType:   string(domain.NodeLLMBrain),
		Event:      "exit",
		DurationMs: &elapsedInt,
		Timestamp:  time.Now().UnixMilli(),
	}

	return nil
}

func (e *graphExecutionEngine) RouteAudioChunk(ctx context.Context, session *ExecutionSession, audioData []byte) (*domain.OutPartialSTT, *domain.OutFinalSTT, error) {
	if session.STTProvider == nil || session.STTHandle == nil {
		return nil, nil, fmt.Errorf("STT provider not initialized")
	}

	partial, final, err := session.STTProvider.SendAudio(ctx, session.STTHandle, audioData)
	if err != nil {
		return nil, nil, fmt.Errorf("sending audio to STT: %w", err)
	}

	var outPartial *domain.OutPartialSTT
	var outFinal *domain.OutFinalSTT

	if partial != nil {
		outPartial = &domain.OutPartialSTT{
			Type: "stt_partial",
			Text: partial.Text,
		}
	}

	if final != nil {
		outFinal = &domain.OutFinalSTT{
			Type: "stt_final",
			Text: final.Text,
		}
	}

	return outPartial, outFinal, nil
}

func (e *graphExecutionEngine) HandleBargeIn(_ context.Context, session *ExecutionSession) error {
	if session.BargeInCancel != nil {
		session.BargeInCancel()
		session.BargeInCancel = nil
	}

	if session.AudioBuffer != nil {
		session.AudioBuffer.Flush()
	}

	if session.CurrentTurn != nil {
		session.CurrentTurn.WasInterrupted = true
		session.CurrentTurn.InterruptedAt = len(session.CurrentTurn.AgentText)
	}

	return nil
}

func (e *graphExecutionEngine) Shutdown(ctx context.Context, session *ExecutionSession) error {
	if session.BargeInCancel != nil {
		session.BargeInCancel()
	}

	if session.STTHandle != nil && session.STTProvider != nil {
		session.STTProvider.Close(session.STTHandle)
	}

	for uri, client := range session.MCPClients {
		if err := client.Close(); err != nil {
			e.logger.Warn("error closing MCP client", zap.String("uri", uri), zap.Error(err))
		}
		if e.mcpPool != nil {
			e.mcpPool.Release(client.ServerURI())
		}
	}

	if session.RAGFlowClient != nil {
		if session.RAGFlowSessionID != "" && session.RAGFlowChatID != "" {
			if err := session.RAGFlowClient.DeleteSession(ctx, session.RAGFlowChatID, session.RAGFlowSessionID); err != nil {
				e.logger.Warn("error cleaning up RAGFlow session", zap.String("session_id", session.RAGFlowSessionID), zap.Error(err))
			}
		}
		session.RAGFlowClient.Close()
	}

	return nil
}

func (e *graphExecutionEngine) buildContext(session *ExecutionSession, userText string) []provider.LLMMessage {
	var messages []provider.LLMMessage

	if session.Graph.LLMConfig.SystemPrompt != "" {
		messages = append(messages, provider.LLMMessage{
			Role:    "system",
			Content: session.Graph.LLMConfig.SystemPrompt,
		})
	}

	for _, msg := range session.ConvHistory {
		messages = append(messages, provider.LLMMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	messages = append(messages, provider.LLMMessage{
		Role:    "user",
		Content: userText,
	})

	return messages
}

type pendingToolCall struct {
	ID              string
	Name            string
	ArgumentsBuffer string
}

type toolResult struct {
	CallID  string
	Content string
	Error   error
}

func (e *graphExecutionEngine) parallelToolDispatch(
	ctx context.Context,
	session *ExecutionSession,
	toolCalls map[string]*pendingToolCall,
	traceOut chan<- domain.OutTraceEvent,
) []toolResult {
	var wg sync.WaitGroup
	results := make([]toolResult, 0, len(toolCalls))
	resultsCh := make(chan toolResult, len(toolCalls))

	for _, tc := range toolCalls {
		wg.Add(1)
		go func(call *pendingToolCall) {
			defer wg.Done()

			sourceNodeID := e.findToolSourceNode(session, call.Name)

			traceOut <- domain.OutTraceEvent{
				Type:      "trace",
				NodeID:    sourceNodeID,
				NodeType:  "tool",
				Event:     "enter",
				Timestamp: time.Now().UnixMilli(),
			}

			start := time.Now()
			toolCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			result, err := e.dispatchToolCall(toolCtx, session, call)

			elapsed := int(time.Since(start).Milliseconds())
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     sourceNodeID,
				NodeType:   "tool",
				Event:      "exit",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}

			resultsCh <- toolResult{CallID: call.ID, Content: result, Error: err}
		}(tc)
	}

	wg.Wait()
	close(resultsCh)

	for r := range resultsCh {
		results = append(results, r)
	}

	return results
}

func (e *graphExecutionEngine) dispatchToolCall(ctx context.Context, session *ExecutionSession, call *pendingToolCall) (string, error) {
	for _, toolDef := range session.Graph.ToolDefs {
		if toolDef.Function.Name != call.Name {
			continue
		}

		sourceNode := e.findNode(session, toolDef.SourceNodeID)
		if sourceNode == nil {
			continue
		}

		switch sourceNode.Type {
		case domain.NodeRAGFlow:
			if session.RAGFlowClient == nil {
				return "", fmt.Errorf("RAGFlow client not initialized")
			}
			var args struct {
				Query string `json:"query"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			ragCfg, _ := parseNodeConfig[domain.RAGFlowConfig](*sourceNode)

			if ragCfg.ChatID != "" {
				if session.RAGFlowSessionID == "" {
					sessID, err := session.RAGFlowClient.CreateSession(ctx, ragCfg.ChatID, "session-"+session.SessionID)
					if err != nil {
						return "", fmt.Errorf("creating RAGFlow session: %w", err)
					}
					session.RAGFlowSessionID = sessID
					session.RAGFlowChatID = ragCfg.ChatID
				}

				convResp, err := session.RAGFlowClient.Converse(ctx, integration.ConversationRequest{
					ChatID:    ragCfg.ChatID,
					SessionID: session.RAGFlowSessionID,
					Question:  args.Query,
				})
				if err != nil {
					return "", err
				}
				return convResp.Answer, nil
			}

			result, err := session.RAGFlowClient.Retrieve(ctx, integration.RetrievalRequest{
				DatasetID:           ragCfg.DatasetID,
				Question:            args.Query,
				TopK:                ragCfg.TopK,
				SimilarityThreshold: ragCfg.SimilarityThreshold,
				Reranking:           ragCfg.Reranking,
			})
			if err != nil {
				return "", err
			}
			var sb strings.Builder
			for _, chunk := range result.Chunks {
				sb.WriteString(chunk.Content)
				sb.WriteString("\n---\n")
			}
			return sb.String(), nil

		case domain.NodeMCPTool:
			client, ok := session.MCPClients[sourceNode.ID]
			if !ok {
				return "", fmt.Errorf("MCP client not found for node %s", sourceNode.ID)
			}
			var args interface{}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			result, err := client.CallTool(ctx, call.Name, args)
			if err != nil {
				return "", err
			}
			if result.IsError {
				return "", fmt.Errorf("tool error: %s", result.Content[0].Text)
			}
			var sb strings.Builder
			for _, c := range result.Content {
				if c.Type == "text" {
					sb.WriteString(c.Text)
				}
			}
			return sb.String(), nil

		case domain.NodeDatabase:
			if session.DatabaseService == nil {
				return "", fmt.Errorf("database service not initialized")
			}
			dbCfg, _ := parseNodeConfig[domain.DatabaseConfig](*sourceNode)

			if dbCfg.Mode == "text_to_sql" {
				var args struct {
					Question string `json:"question"`
				}
				json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

				result, err := session.DatabaseService.TextToSQL(ctx, session.TenantID, session.UserID, dbCfg.CredentialID, args.Question)
				if err != nil {
					return "", err
				}
				data, _ := json.Marshal(result.Rows)
				return fmt.Sprintf("Query: %s\nResults (%d rows):\n%s", result.GeneratedSQL, result.RowCount, string(data)), nil
			}

			var args struct {
				Params map[string]string `json:"params"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
			if args.Params == nil {
				args.Params = map[string]string{}
			}

			result, err := session.DatabaseService.ExecuteSavedQuery(ctx, session.TenantID, session.UserID, dbCfg.SavedQueryID, args.Params)
			if err != nil {
				return "", err
			}
			data, _ := json.Marshal(result.Rows)
			return fmt.Sprintf("Results (%d rows):\n%s", result.RowCount, string(data)), nil
		}
	}

	return "", fmt.Errorf("unknown tool: %s", call.Name)
}

func (e *graphExecutionEngine) findToolSourceNode(session *ExecutionSession, toolName string) string {
	for _, td := range session.Graph.ToolDefs {
		if td.Function.Name == toolName {
			return td.SourceNodeID
		}
	}
	return ""
}

func (e *graphExecutionEngine) findNode(session *ExecutionSession, nodeID string) *domain.GraphNode {
	for _, tn := range session.Graph.ToolNodes {
		if tn.ID == nodeID {
			return &tn
		}
	}
	return nil
}

func (e *graphExecutionEngine) streamTTSToClient(ctx context.Context, session *ExecutionSession, text string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) {
	if session.TTSProvider == nil {
		return
	}

	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    session.Graph.TTSNode.ID,
		NodeType:  string(domain.NodeTTS),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}

	start := time.Now()
	ttsConfig := provider.TTSConfig{
		Voice:      session.Graph.TTSConfig.Voice,
		Speed:      session.Graph.TTSConfig.Speed,
		Format:     session.Graph.TTSConfig.Format,
		SampleRate: 16000,
	}

	audioCh, err := session.TTSProvider.Synthesize(ctx, text, ttsConfig)
	if err != nil {
		e.logger.Error("TTS synthesis failed", zap.Error(err))
		return
	}

	firstByte := true
	for chunk := range audioCh {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if firstByte {
			session.CurrentTurn.TTSFirstByte = time.Now()
			firstByte = false
		}

		select {
		case audioOut <- chunk:
		case <-ctx.Done():
			return
		}
	}

	elapsed := int(time.Since(start).Milliseconds())
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     session.Graph.TTSNode.ID,
		NodeType:   string(domain.NodeTTS),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}
}

func findSentenceBoundary(text string) int {
	for i := len(text) - 1; i >= 0; i-- {
		switch text[i] {
		case '.', '!', '?', '\n':
			return i
		}
	}
	return -1
}

func parseNodeConfig[T any](node domain.GraphNode) (T, error) {
	var cfg T
	if node.Data.Config == nil {
		return cfg, fmt.Errorf("no config")
	}

	data, err := json.Marshal(node.Data.Config)
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
