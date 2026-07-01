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
	LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credResolver CredentialResolver, tenantID string) (*CompiledGraph, error)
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
	Conditionals     []domain.GraphNode
	Variables        []domain.GraphNode
	WaitNodes        []domain.GraphNode
	TextNodes        []domain.GraphNode
	Edges            []domain.GraphEdge
	ToolDefs         []LLMToolDefinition
	PreQueryNodes    []PreQueryNode
	PreRAGNodes      []PreRAGNode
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

type PreQueryNode struct {
	NodeID       string
	CredentialID string
	SavedQueryID string
	QueryName    string
	Params       map[string]string
}

type PreRAGNode struct {
	NodeID              string
	CredentialID        string
	DatasetID           string
	ChatID              string
	TopK                int
	SimilarityThreshold float64
	Reranking           bool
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
	TextOut          chan<- domain.OutLLMToken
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
	credSvc            CredentialService
	providerFactory    provider.ProviderFactory
	mcpPool            *integration.MCPConnectionPool
	defaultLLMProvider provider.LLMStreamingProvider
	defaultTTSProvider provider.TTSStreamingProvider
	dbSvc              DatabaseService
	logger             *zap.Logger
}

func NewGraphExecutionEngine(
	credSvc CredentialService,
	providerFactory provider.ProviderFactory,
	mcpPool *integration.MCPConnectionPool,
	defaultLLM provider.LLMStreamingProvider,
	defaultTTS provider.TTSStreamingProvider,
	dbSvc DatabaseService,
) GraphExecutionEngine {
	return &graphExecutionEngine{
		credSvc:            credSvc,
		providerFactory:    providerFactory,
		mcpPool:            mcpPool,
		defaultLLMProvider: defaultLLM,
		defaultTTSProvider: defaultTTS,
		dbSvc:              dbSvc,
		logger:             observability.Logger().Named("graph-engine"),
	}
}

func (e *graphExecutionEngine) LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credResolver CredentialResolver, tenantID string) (*CompiledGraph, error) {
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
		case domain.NodeRAGFlow:
			ragCfg, _ := parseNodeConfig[domain.RAGFlowConfig](node)
			compiled.PreRAGNodes = append(compiled.PreRAGNodes, PreRAGNode{
				NodeID:              node.ID,
				CredentialID:        ragCfg.CredentialID,
				DatasetID:           ragCfg.DatasetID,
				ChatID:              ragCfg.ChatID,
				TopK:                ragCfg.TopK,
				SimilarityThreshold: ragCfg.SimilarityThreshold,
				Reranking:           ragCfg.Reranking,
			})
		case domain.NodeMCPTool:
			compiled.ToolNodes = append(compiled.ToolNodes, node)
		case domain.NodeDatabase:
			dbCfg, _ := parseNodeConfig[domain.DatabaseConfig](node)
			if dbCfg.Mode == "saved_query" && dbCfg.SavedQueryID != "" {
				queryName := dbCfg.SavedQueryID
				if e.dbSvc != nil {
					if sq, err := e.dbSvc.GetSavedQuery(ctx, tenantID, dbCfg.SavedQueryID); err == nil && sq != nil {
						queryName = sq.Name
					}
				}
				compiled.PreQueryNodes = append(compiled.PreQueryNodes, PreQueryNode{
					NodeID:       node.ID,
					CredentialID: dbCfg.CredentialID,
					SavedQueryID: dbCfg.SavedQueryID,
					QueryName:    queryName,
					Params:       dbCfg.Params,
				})
			} else {
				compiled.ToolNodes = append(compiled.ToolNodes, node)
			}
		case domain.NodeConversationMemory:
			compiled.MemoryNode = &node
			if cfg, err := parseNodeConfig[domain.ConversationMemoryConfig](node); err == nil {
				compiled.MemoryConfig = &cfg
			}
		case domain.NodeConditional:
			compiled.Conditionals = append(compiled.Conditionals, node)
		case domain.NodeVariable:
			compiled.Variables = append(compiled.Variables, node)
		case domain.NodeWait:
			compiled.WaitNodes = append(compiled.WaitNodes, node)
		case domain.NodeText:
			compiled.TextNodes = append(compiled.TextNodes, node)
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
		case domain.NodeDatabase:
			dbCfg, err := parseNodeConfig[domain.DatabaseConfig](toolNode)
			if err != nil {
				continue
			}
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
			_ = dbCfg
		}
	}

	e.logger.Info("graph compiled",
		zap.Int("total_nodes", len(graphData.Nodes)),
		zap.Int("tool_nodes", len(compiled.ToolNodes)),
		zap.Int("tool_defs", len(compiled.ToolDefs)),
		zap.Int("pre_query_nodes", len(compiled.PreQueryNodes)),
		zap.Int("pre_rag_nodes", len(compiled.PreRAGNodes)),
	)
	for _, pq := range compiled.PreQueryNodes {
		e.logger.Info("pre-query registered",
			zap.String("node_id", pq.NodeID),
			zap.String("saved_query_id", pq.SavedQueryID),
			zap.String("query_name", pq.QueryName),
		)
	}
	for _, td := range compiled.ToolDefs {
		e.logger.Info("tool def registered", zap.String("name", td.Function.Name))
	}

	return compiled, nil
}

func (e *graphExecutionEngine) ExecuteTurn(ctx context.Context, session *ExecutionSession, userText string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error {
	if session.LLMProvider == nil {
		if session.Graph.LLMConfig.CredentialID != "" {
			_, cred, err := e.credSvc.GetDecrypted(ctx, session.TenantID, session.Graph.LLMConfig.CredentialID)
			if err != nil {
				return fmt.Errorf("resolving LLM credential: %w", err)
			}
			llmProv, err := e.providerFactory.CreateLLMProvider(session.Graph.LLMConfig.Provider, cred)
			if err != nil {
				return fmt.Errorf("creating LLM provider: %w", err)
			}
			session.LLMProvider = llmProv
		} else if e.defaultLLMProvider != nil {
			session.LLMProvider = e.defaultLLMProvider
		} else {
			return fmt.Errorf("no LLM provider available")
		}
	}

	if session.TTSProvider == nil {
		if session.Graph.TTSConfig.CredentialID != "" {
			_, cred, err := e.credSvc.GetDecrypted(ctx, session.TenantID, session.Graph.TTSConfig.CredentialID)
			if err != nil {
				e.logger.Warn("failed to resolve TTS credential", zap.Error(err))
			} else if cred != nil {
				ttsProv, err := e.providerFactory.CreateTTSProvider(session.Graph.TTSConfig.Provider, cred)
				if err != nil {
					e.logger.Warn("failed to create TTS provider from credential", zap.Error(err))
				} else {
					session.TTSProvider = ttsProv
				}
			}
		}
		if session.TTSProvider == nil && e.defaultTTSProvider != nil {
			session.TTSProvider = e.defaultTTSProvider
		}
	}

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

	e.logger.Info("ExecuteTurn pre-enrichment check",
		zap.Int("pre_query_count", len(session.Graph.PreQueryNodes)),
		zap.Bool("has_db_svc", session.DatabaseService != nil),
		zap.Int("pre_rag_count", len(session.Graph.PreRAGNodes)),
		zap.Int("tool_defs", len(session.Graph.ToolDefs)),
	)

	if len(session.Graph.PreQueryNodes) > 0 && session.DatabaseService != nil {
		for _, pq := range session.Graph.PreQueryNodes {
			traceOut <- domain.OutTraceEvent{
				Type:      "trace",
				NodeID:    pq.NodeID,
				NodeType:  string(domain.NodeDatabase),
				Event:     "enter",
				Timestamp: time.Now().UnixMilli(),
			}
			start := time.Now()
			result, err := session.DatabaseService.ExecuteSavedQuery(ctx, session.TenantID, session.UserID, pq.SavedQueryID, pq.Params)
			elapsed := int(time.Since(start).Milliseconds())
			if err != nil {
				e.logger.Warn("pre-query failed", zap.String("query", pq.QueryName), zap.Error(err))
				traceOut <- domain.OutTraceEvent{
					Type:       "trace",
					NodeID:     pq.NodeID,
					NodeType:   string(domain.NodeDatabase),
					Event:      "error",
					DurationMs: &elapsed,
					Timestamp:  time.Now().UnixMilli(),
				}
				continue
			}
			data, _ := json.Marshal(result.Rows)
			contextMsg := fmt.Sprintf("[Database: %s — %d rows, %dms]\n%s", pq.QueryName, result.RowCount, result.ExecutionMs, string(data))
			messages = append(messages, provider.LLMMessage{
				Role:    "user",
				Content: contextMsg,
			})
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     pq.NodeID,
				NodeType:   string(domain.NodeDatabase),
				Event:      "exit",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}
			e.logger.Info("pre-query executed",
				zap.String("query", pq.QueryName),
				zap.Int("rows", result.RowCount),
				zap.Int("ms", result.ExecutionMs),
			)
		}
	}

	if len(session.Graph.PreRAGNodes) > 0 {
		for _, pr := range session.Graph.PreRAGNodes {
			traceOut <- domain.OutTraceEvent{
				Type:      "trace",
				NodeID:    pr.NodeID,
				NodeType:  string(domain.NodeRAGFlow),
				Event:     "enter",
				Timestamp: time.Now().UnixMilli(),
			}
			start := time.Now()

			ragClient, err := e.resolveRAGFlowClient(ctx, session.TenantID, pr.CredentialID)
			if err != nil {
				elapsed := int(time.Since(start).Milliseconds())
				e.logger.Warn("failed to resolve RAGFlow client", zap.Error(err))
				traceOut <- domain.OutTraceEvent{
					Type:       "trace",
					NodeID:     pr.NodeID,
					NodeType:   string(domain.NodeRAGFlow),
					Event:      "error",
					DurationMs: &elapsed,
					Timestamp:  time.Now().UnixMilli(),
				}
				continue
			}

			var contextText string
			if pr.ChatID != "" {
				convResp, err := ragClient.Converse(ctx, integration.ConversationRequest{
					ChatID:   pr.ChatID,
					Question: userText,
				})
				if err != nil {
					elapsed := int(time.Since(start).Milliseconds())
					e.logger.Warn("RAGFlow converse failed", zap.Error(err))
					traceOut <- domain.OutTraceEvent{
						Type:       "trace",
						NodeID:     pr.NodeID,
						NodeType:   string(domain.NodeRAGFlow),
						Event:      "error",
						DurationMs: &elapsed,
						Timestamp:  time.Now().UnixMilli(),
					}
					ragClient.Close()
					continue
				}
				contextText = convResp.Answer
			} else if pr.DatasetID != "" {
				topK := pr.TopK
				if topK == 0 {
					topK = 5
				}
				result, err := ragClient.Retrieve(ctx, integration.RetrievalRequest{
					DatasetID:           pr.DatasetID,
					Question:            userText,
					TopK:                topK,
					SimilarityThreshold: pr.SimilarityThreshold,
					Reranking:           pr.Reranking,
				})
				if err != nil {
					elapsed := int(time.Since(start).Milliseconds())
					e.logger.Warn("RAGFlow retrieve failed", zap.Error(err))
					traceOut <- domain.OutTraceEvent{
						Type:       "trace",
						NodeID:     pr.NodeID,
						NodeType:   string(domain.NodeRAGFlow),
						Event:      "error",
						DurationMs: &elapsed,
						Timestamp:  time.Now().UnixMilli(),
					}
					ragClient.Close()
					continue
				}
				var sb strings.Builder
				for _, chunk := range result.Chunks {
					sb.WriteString(chunk.Content)
					sb.WriteString("\n---\n")
				}
				contextText = sb.String()
			}
			ragClient.Close()

			elapsed := int(time.Since(start).Milliseconds())
			if contextText != "" {
				messages = append(messages, provider.LLMMessage{
					Role:    "user",
					Content: fmt.Sprintf("[Knowledge Base Context]\n%s", contextText),
				})
			}
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     pr.NodeID,
				NodeType:   string(domain.NodeRAGFlow),
				Event:      "exit",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}
			e.logger.Info("RAGFlow pre-enrichment done", zap.Int("ms", elapsed), zap.Int("context_len", len(contextText)))
		}
	}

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

			if session.TextOut != nil {
				session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: chunk.Text}
			}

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
	if session.STTProvider == nil {
		sttCfg := session.Graph.STTConfig
		if sttCfg.CredentialID != "" {
			_, cred, err := e.credSvc.GetDecrypted(ctx, session.TenantID, sttCfg.CredentialID)
			if err != nil {
				return nil, nil, fmt.Errorf("resolving STT credential: %w", err)
			}
			sttProv, err := e.providerFactory.CreateSTTProvider(sttCfg.Provider, cred)
			if err != nil {
				return nil, nil, fmt.Errorf("creating STT provider: %w", err)
			}
			session.STTProvider = sttProv
		} else if sttCfg.Provider != "" {
			sttProv, err := e.providerFactory.CreateSTTProvider(sttCfg.Provider, &domain.DecryptedCredential{})
			if err != nil {
				return nil, nil, fmt.Errorf("creating STT provider (no credential): %w", err)
			}
			session.STTProvider = sttProv
		} else {
			return nil, nil, fmt.Errorf("no STT provider configured")
		}
	}

	if session.STTHandle == nil {
		lang := session.Graph.STTConfig.Language
		if lang == "" {
			lang = "en-US"
		}
		handle, err := session.STTProvider.StartStream(ctx, lang, 16000)
		if err != nil {
			return nil, nil, fmt.Errorf("starting STT stream: %w", err)
		}
		session.STTHandle = handle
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

			if session.TextOut != nil {
				session.TextOut <- domain.OutLLMToken{Type: "tool_call_start", Token: call.Name}
			}

			start := time.Now()
			timeout := 30 * time.Second
			if call.Name == "query_database" || call.Name == "execute_saved_query" {
				timeout = 60 * time.Second
			}
			toolCtx, cancel := context.WithTimeout(ctx, timeout)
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

			if session.TextOut != nil {
				resultPreview := result
				if len(resultPreview) > 500 {
					resultPreview = resultPreview[:500] + "..."
				}
				session.TextOut <- domain.OutLLMToken{Type: "tool_call_end", Token: resultPreview}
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
				e.logger.Info("database tool call",
					zap.String("mode", "text_to_sql"),
					zap.String("credential_id", dbCfg.CredentialID),
					zap.String("tenant_id", session.TenantID),
					zap.String("question", args.Question),
				)

				result, err := session.DatabaseService.TextToSQL(ctx, session.TenantID, session.UserID, dbCfg.CredentialID, args.Question)
				if err != nil {
					e.logger.Error("database tool call failed", zap.Error(err))
					return "", err
				}
				data, _ := json.Marshal(result.Rows)
				return fmt.Sprintf("Query: %s\nResults (%d rows):\n%s", result.GeneratedSQL, result.RowCount, string(data)), nil
			}

			params := make(map[string]string)
			var args struct {
				Params map[string]string `json:"params"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)
			for k, v := range args.Params {
				params[k] = v
			}
			for k, v := range dbCfg.Params {
				params[k] = v
			}

			result, err := session.DatabaseService.ExecuteSavedQuery(ctx, session.TenantID, session.UserID, dbCfg.SavedQueryID, params)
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

func (e *graphExecutionEngine) resolveRAGFlowClient(ctx context.Context, tenantID, credentialID string) (*integration.RAGFlowClient, error) {
	if credentialID == "" {
		return nil, fmt.Errorf("no credential ID for RAGFlow node")
	}
	_, cred, err := e.credSvc.GetDecrypted(ctx, tenantID, credentialID)
	if err != nil {
		return nil, fmt.Errorf("resolving RAGFlow credential: %w", err)
	}
	if cred == nil {
		return nil, fmt.Errorf("RAGFlow credential not found")
	}
	return integration.NewRAGFlowClient(cred.BaseURL, cred.APIKey), nil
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
