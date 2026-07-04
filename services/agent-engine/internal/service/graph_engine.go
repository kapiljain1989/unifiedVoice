package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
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
	ExecuteCampaignTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables, audioOut chan<- []byte) (string, error)
	ExecuteCampaignSIPTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables) (string, []byte, error)
	SetGatewayConfig(gatewayURL, audioBaseURL string, audioStore *sync.Map)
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
	SIPGateway         *domain.GraphNode
	SIPGatewayConfig   *domain.SIPGatewayConfig
	OutboundDialNode   *domain.GraphNode
	OutboundDialConfig *domain.OutboundDialConfig
	Conditionals     []domain.GraphNode
	Variables        []domain.GraphNode
	WaitNodes        []domain.GraphNode
	TextNodes        []domain.GraphNode
	Edges            []domain.GraphEdge
	ToolDefs         []LLMToolDefinition
	PreQueryNodes    []PreQueryNode
	PreRAGNodes      []PreRAGNode
	PreTemplateNodes []PreTemplateNode
	OutputNodes      []OutputNode
}

type OutputNode struct {
	NodeID         string
	OutputType     string
	SourceVariable string
	Message        string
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
	NodeID        string
	CredentialID  string
	SavedQueryID  string
	QueryName     string
	Params        map[string]string
	OutputMapping map[string]string
}

type PreRAGNode struct {
	NodeID              string
	CredentialID        string
	DatasetID           string
	ChatID              string
	TopK                int
	SimilarityThreshold float64
	Reranking           bool
	OutputMapping       map[string]string
	FetchMode           string
}

type PreTemplateNode struct {
	NodeID         string
	Template       string
	OutputVariable string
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
	TelephonyProvider provider.TelephonyProvider
	CallID            string
	CallMetadata      map[string]string
	MaxToolCalls      int
	TotalToolCalls    int
	FlowComplete      bool
	CampaignMode  bool
	TTSWg         sync.WaitGroup
	TTSAudio      []byte
	ttsAudioMu    sync.Mutex
}

type graphExecutionEngine struct {
	credSvc            CredentialService
	providerFactory    provider.ProviderFactory
	mcpPool            *integration.MCPConnectionPool
	defaultLLMProvider provider.LLMStreamingProvider
	defaultTTSProvider provider.TTSStreamingProvider
	dbSvc              DatabaseService
	gatewayURL         string
	audioBaseURL       string
	audioStore         *sync.Map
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

func (e *graphExecutionEngine) SetGatewayConfig(gatewayURL, audioBaseURL string, audioStore *sync.Map) {
	e.gatewayURL = gatewayURL
	e.audioBaseURL = audioBaseURL
	e.audioStore = audioStore
}

func (e *graphExecutionEngine) LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credResolver CredentialResolver, tenantID string) (*CompiledGraph, error) {
	compiled := &CompiledGraph{
		Edges: graphData.Edges,
	}

	for _, node := range graphData.Nodes {
		switch node.Type {
		case domain.NodeVoiceTrigger, domain.NodeStartTrigger:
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
				OutputMapping:       node.Data.OutputMapping,
				FetchMode:           ragCfg.FetchMode,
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
					NodeID:        node.ID,
					CredentialID:  dbCfg.CredentialID,
					SavedQueryID:  dbCfg.SavedQueryID,
					QueryName:     queryName,
					Params:        dbCfg.Params,
					OutputMapping: node.Data.OutputMapping,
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
		case domain.NodeSIPGateway:
			compiled.SIPGateway = &node
			if cfg, err := parseNodeConfig[domain.SIPGatewayConfig](node); err == nil {
				compiled.SIPGatewayConfig = &cfg
			}
		case domain.NodeTextTemplate:
			cfg, _ := parseNodeConfig[domain.TextTemplateConfig](node)
			compiled.PreTemplateNodes = append(compiled.PreTemplateNodes, PreTemplateNode{
				NodeID:         node.ID,
				Template:       cfg.Template,
				OutputVariable: cfg.OutputVariable,
			})
		case domain.NodeOutputText:
			cfg, _ := parseNodeConfig[domain.OutputTextConfig](node)
			compiled.OutputNodes = append(compiled.OutputNodes, OutputNode{
				NodeID:         node.ID,
				OutputType:     "text",
				SourceVariable: cfg.SourceVariable,
			})
		case domain.NodeOutputVoice:
			cfg, _ := parseNodeConfig[domain.OutputVoiceConfig](node)
			compiled.OutputNodes = append(compiled.OutputNodes, OutputNode{
				NodeID:         node.ID,
				OutputType:     "voice",
				SourceVariable: cfg.SourceVariable,
			})
		case domain.NodeOutputEnd:
			cfg, _ := parseNodeConfig[domain.OutputEndConfig](node)
			compiled.OutputNodes = append(compiled.OutputNodes, OutputNode{
				NodeID:         node.ID,
				OutputType:     "end",
				Message:        cfg.Message,
			})
		case domain.NodeOutboundDial:
			compiled.OutboundDialNode = &node
			if cfg, err := parseNodeConfig[domain.OutboundDialConfig](node); err == nil {
				compiled.OutboundDialConfig = &cfg
			}
			compiled.ToolNodes = append(compiled.ToolNodes, node)
		case domain.NodeDTMF, domain.NodeCallTransfer, domain.NodeCallControl,
			domain.NodeConference:
			compiled.ToolNodes = append(compiled.ToolNodes, node)
		}
	}

	e.autoResolveCredentials(ctx, compiled, tenantID)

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
		case domain.NodeDTMF:
			dtmfCfg, _ := parseNodeConfig[domain.DTMFConfig](toolNode)
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "collect_dtmf",
					Description: fmt.Sprintf("Collect DTMF digit input from the caller. Stores result in variable '%s'.", dtmfCfg.VariableName),
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"prompt": map[string]interface{}{
								"type":        "string",
								"description": "What to say to the caller before collecting digits",
							},
						},
					},
				},
				SourceNodeID: toolNode.ID,
			})
		case domain.NodeCallTransfer:
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "transfer_call",
					Description: "Transfer the current call to another number or agent",
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"target": map[string]interface{}{
								"type":        "string",
								"description": "Phone number or SIP URI to transfer to",
							},
							"mode": map[string]interface{}{
								"type":        "string",
								"enum":        []string{"blind", "attended"},
								"description": "Transfer mode: blind (immediate) or attended (announce first)",
							},
							"announcement": map[string]interface{}{
								"type":        "string",
								"description": "Message to say before transferring (attended mode only)",
							},
						},
						"required": []string{"target"},
					},
				},
				SourceNodeID: toolNode.ID,
			})
		case domain.NodeCallControl:
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "call_control",
					Description: "Control the current call: hold, resume, mute, unmute, or hangup",
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"action": map[string]interface{}{
								"type":        "string",
								"enum":        []string{"hold", "resume", "mute", "unmute", "hangup"},
								"description": "The call control action to perform",
							},
						},
						"required": []string{"action"},
					},
				},
				SourceNodeID: toolNode.ID,
			})
		case domain.NodeOutboundDial:
			// handled by executeOutputNodes, not as LLM tool
		case domain.NodeConference:
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "conference",
					Description: "Create a conference call or add/remove participants",
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"action": map[string]interface{}{
								"type":        "string",
								"enum":        []string{"create", "add", "remove"},
								"description": "Conference action to perform",
							},
							"participant_number": map[string]interface{}{
								"type":        "string",
								"description": "Phone number of participant to add/remove",
							},
						},
						"required": []string{"action"},
					},
				},
				SourceNodeID: toolNode.ID,
			})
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
	seen := make(map[string]bool)
	deduped := compiled.ToolDefs[:0]
	for _, td := range compiled.ToolDefs {
		if seen[td.Function.Name] {
			continue
		}
		seen[td.Function.Name] = true
		deduped = append(deduped, td)
		e.logger.Info("tool def registered", zap.String("name", td.Function.Name))
	}
	compiled.ToolDefs = deduped

	return compiled, nil
}

func (e *graphExecutionEngine) autoResolveCredentials(ctx context.Context, compiled *CompiledGraph, tenantID string) {
	resolve := func(credID *string, credType domain.CredentialType) {
		if *credID != "" {
			return
		}
		cred, err := e.credSvc.GetByType(ctx, tenantID, credType)
		if err != nil || cred == nil {
			return
		}
		*credID = cred.CredentialID
		e.logger.Info("auto-resolved credential",
			zap.String("type", string(credType)),
			zap.String("credential_id", cred.CredentialID),
		)
	}

	resolve(&compiled.STTConfig.CredentialID, domain.CredTypeSTTProvider)
	resolve(&compiled.LLMConfig.CredentialID, domain.CredTypeLLMProvider)
	resolve(&compiled.TTSConfig.CredentialID, domain.CredTypeTTSProvider)

	if compiled.SIPGatewayConfig != nil {
		resolve(&compiled.SIPGatewayConfig.CredentialID, domain.CredTypeTelephony)
	}

	for i := range compiled.PreQueryNodes {
		resolve(&compiled.PreQueryNodes[i].CredentialID, domain.CredTypeDatabase)
	}
	for i := range compiled.PreRAGNodes {
		resolve(&compiled.PreRAGNodes[i].CredentialID, domain.CredTypeRAGFlow)
	}
}

func (e *graphExecutionEngine) ExecuteTurn(ctx context.Context, session *ExecutionSession, userText string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error {
	hasLLMNode := session.Graph.LLMNode.ID != "" && isNodeConnected(session.Graph.Edges, session.Graph.LLMNode.ID)
	hasOutputNodes := len(session.Graph.OutputNodes) > 0

	if hasLLMNode && session.LLMProvider == nil {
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
		} else if !hasOutputNodes {
			return fmt.Errorf("no LLM provider available")
		}
	}

	needsTTS := hasLLMNode && session.Graph.TTSNode.ID != ""
	if !needsTTS {
		for _, out := range session.Graph.OutputNodes {
			if out.OutputType == "voice" {
				needsTTS = true
				break
			}
		}
	}

	if needsTTS && session.TTSProvider == nil {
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

	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	session.Variables["user_input"] = userText

	e.logger.Info("ExecuteTurn starting",
		zap.Int("pre_query_count", len(session.Graph.PreQueryNodes)),
		zap.Bool("has_db_svc", session.DatabaseService != nil),
		zap.Int("pre_rag_count", len(session.Graph.PreRAGNodes)),
		zap.Int("tool_defs", len(session.Graph.ToolDefs)),
		zap.Bool("has_llm", hasLLMNode),
		zap.Bool("has_outputs", hasOutputNodes),
	)

	order := e.topologicalSort(session.Graph)
	e.logger.Info("execution order", zap.Strings("order", order))

	for _, nodeID := range order {
		nodeType := e.getNodeType(session.Graph, nodeID)

		switch nodeType {
		case string(domain.NodeVoiceTrigger), string(domain.NodeStartTrigger), string(domain.NodeText):
			continue
		case string(domain.NodeSTT), string(domain.NodeTTS), string(domain.NodeConversationMemory),
			string(domain.NodeSIPGateway):
			continue

		case string(domain.NodeDatabase):
			if session.CampaignMode || session.DatabaseService == nil {
				continue
			}
			for _, pq := range session.Graph.PreQueryNodes {
				if pq.NodeID == nodeID {
					e.executePreQueryNode(ctx, session, pq, traceOut)
					break
				}
			}

		case string(domain.NodeRAGFlow):
			if session.CampaignMode {
				continue
			}
			for _, pr := range session.Graph.PreRAGNodes {
				if pr.NodeID == nodeID {
					e.executePreRAGNode(ctx, session, pr, userText, traceOut)
					break
				}
			}

		case string(domain.NodeTextTemplate):
			for _, pt := range session.Graph.PreTemplateNodes {
				if pt.NodeID == nodeID {
					e.executePreTemplateNode(session, pt, traceOut)
					break
				}
			}

		case string(domain.NodeLLMBrain):
			if session.LLMProvider == nil {
				continue
			}
			traceOut <- domain.OutTraceEvent{
				Type:      "trace",
				NodeID:    session.Graph.LLMNode.ID,
				NodeType:  string(domain.NodeLLMBrain),
				Event:     "enter",
				Timestamp: time.Now().UnixMilli(),
			}
			messages := e.buildContext(session, userText)
			upstream := e.getUpstreamOutputs(session, nodeID)
			if len(upstream) > 0 {
				var parts []string
				for _, val := range upstream {
					if val != "" {
						parts = append(parts, val)
					}
				}
				if len(parts) > 0 {
					contextMsg := provider.LLMMessage{Role: "user", Content: "Context:\n" + strings.Join(parts, "\n")}
					userMsg := messages[len(messages)-1]
					messages = append(messages[:len(messages)-1], contextMsg, userMsg)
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
			if err := e.streamLLMAndTTS(ctx, session, messages, tools, llmConfig, audioOut, traceOut, 0); err != nil {
				return err
			}

		case string(domain.NodeOutputVoice):
			llmIsUpstream := false
			if session.Graph.LLMNode.ID != "" {
				llmIsUpstream = e.isAncestor(session.Graph.Edges, session.Graph.LLMNode.ID, nodeID)
			}
			if llmIsUpstream {
				continue
			}
			upstream := e.getUpstreamOutputs(session, nodeID)
			text := e.resolveOutputText(session, nodeID, upstream)
			if text != "" {
				traceOut <- domain.OutTraceEvent{
					Type:      "trace",
					NodeID:    nodeID,
					NodeType:  "output_voice",
					Event:     "enter",
					Timestamp: time.Now().UnixMilli(),
				}
				start := time.Now()
				e.streamTTSToClient(ctx, session, text, audioOut, traceOut)
				elapsed := int(time.Since(start).Milliseconds())
				traceOut <- domain.OutTraceEvent{
					Type:       "trace",
					NodeID:     nodeID,
					NodeType:   "output_voice",
					Event:      "exit",
					DurationMs: &elapsed,
					Timestamp:  time.Now().UnixMilli(),
				}
			}

		case string(domain.NodeOutputText):
			upstream := e.getUpstreamOutputs(session, nodeID)
			text := e.resolveOutputText(session, nodeID, upstream)
			if text != "" && session.TextOut != nil {
				traceOut <- domain.OutTraceEvent{
					Type:      "trace",
					NodeID:    nodeID,
					NodeType:  "output_text",
					Event:     "enter",
					Timestamp: time.Now().UnixMilli(),
				}
				start := time.Now()
				select {
				case session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: text}:
				case <-ctx.Done():
				}
				elapsed := int(time.Since(start).Milliseconds())
				traceOut <- domain.OutTraceEvent{
					Type:       "trace",
					NodeID:     nodeID,
					NodeType:   "output_text",
					Event:      "exit",
					DurationMs: &elapsed,
					Timestamp:  time.Now().UnixMilli(),
				}
			}

		case string(domain.NodeOutputEnd):
			traceOut <- domain.OutTraceEvent{
				Type:      "trace",
				NodeID:    nodeID,
				NodeType:  "output_end",
				Event:     "enter",
				Timestamp: time.Now().UnixMilli(),
			}
			start := time.Now()
			session.FlowComplete = true
			if session.TextOut != nil {
				select {
				case session.TextOut <- domain.OutLLMToken{Type: "flow_complete"}:
				case <-ctx.Done():
				}
			}
			elapsed := int(time.Since(start).Milliseconds())
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     nodeID,
				NodeType:   "output_end",
				Event:      "exit",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}

		case string(domain.NodeOutboundDial):
			if !session.CampaignMode && session.Graph.OutboundDialConfig != nil && e.gatewayURL != "" {
				if err := e.executeOutboundDial(ctx, session, traceOut); err != nil {
					e.logger.Error("outbound dial failed", zap.Error(err))
				}
				session.FlowComplete = true
			}

		default:
			continue
		}
	}

	e.logger.Info("ExecuteTurn completed", zap.Bool("flow_complete", session.FlowComplete))
	return nil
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
				select {
				case session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: chunk.Text}:
				case <-ctx.Done():
					return fmt.Errorf("context cancelled during LLM streaming")
				}
			}

			if boundary := findSentenceBoundary(sentenceBuffer); boundary >= 0 {
				sentence := sentenceBuffer[:boundary+1]
				sentenceBuffer = sentenceBuffer[boundary+1:]

				if session.Graph.TTSNode.ID != "" {
					ttsCtx, ttsCancel := context.WithCancel(ctx)
					session.BargeInCancel = ttsCancel
					session.TTSWg.Add(1)
					go func() {
						defer session.TTSWg.Done()
						e.streamTTSToClient(ttsCtx, session, sentence, audioOut, traceOut)
					}()
				}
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
			if session.Graph.TTSNode.ID != "" {
				session.TTSWg.Add(1)
				go func() {
					defer session.TTSWg.Done()
					e.streamTTSToClient(ctx, session, limitMsg, audioOut, traceOut)
				}()
			}
			return nil
		}

		session.TotalToolCalls += len(toolCallAccumulator)
		if session.TotalToolCalls > 50 {
			limitMsg := "I've reached the maximum number of tool calls for this session."
			session.ConvHistory = append(session.ConvHistory,
				domain.ConversationMessage{Role: "assistant", Content: limitMsg},
			)
			if session.Graph.TTSNode.ID != "" {
				session.TTSWg.Add(1)
				go func() {
					defer session.TTSWg.Done()
					e.streamTTSToClient(ctx, session, limitMsg, audioOut, traceOut)
				}()
			}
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

	if sentenceBuffer != "" && session.Graph.TTSNode.ID != "" {
		session.TTSWg.Add(1)
		go func() {
			defer session.TTSWg.Done()
			e.streamTTSToClient(ctx, session, sentenceBuffer, audioOut, traceOut)
		}()
	}

	if session.Graph.TTSConfig.OutputMode == "wav" {
		session.TTSWg.Wait()
		if len(session.TTSAudio) > 0 {
			if session.Variables == nil {
				session.Variables = make(domain.SessionVariables)
			}
			session.Variables["tts_audio"] = BuildWAV(session.TTSAudio, 16000, 1, 16)
			e.logger.Info("stored tts_audio WAV", zap.Int("pcm_bytes", len(session.TTSAudio)))
		}
	}

	session.ConvHistory = append(session.ConvHistory,
		domain.ConversationMessage{Role: "assistant", Content: fullResponse},
	)

	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	session.Variables["llm_response"] = fullResponse

	session.CurrentTurn.AgentText = fullResponse
	session.CurrentTurn.CompletedAt = time.Now()

	elapsed := time.Since(session.CurrentTurn.STTStartedAt).Milliseconds()
	elapsedInt := int(elapsed)
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     session.Graph.LLMNode.ID,
		NodeType:   string(domain.NodeLLMBrain),
		Event:      "exit",
		DurationMs: &elapsedInt,
		Timestamp:  time.Now().UnixMilli(),
	}:
	default:
	}

	e.logger.Info("LLM streaming completed", zap.Int("response_len", len(fullResponse)))
	return nil
}

func (e *graphExecutionEngine) executePreQueryNode(ctx context.Context, session *ExecutionSession, pq PreQueryNode, traceOut chan<- domain.OutTraceEvent) {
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
		return
	}
	if len(pq.OutputMapping) > 0 && len(result.Rows) > 0 {
		if session.Variables == nil {
			session.Variables = make(domain.SessionVariables)
		}
		row := result.Rows[0]
		for srcCol, varName := range pq.OutputMapping {
			if val, ok := row[srcCol]; ok {
				session.Variables[varName] = fmt.Sprintf("%v", val)
			}
		}
	}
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

func (e *graphExecutionEngine) executePreRAGNode(ctx context.Context, session *ExecutionSession, pr PreRAGNode, userText string, traceOut chan<- domain.OutTraceEvent) {
	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    pr.NodeID,
		NodeType:  string(domain.NodeRAGFlow),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()

	e.logger.Info("RAGFlow pre-enrichment starting",
		zap.String("node_id", pr.NodeID),
		zap.String("credential_id", pr.CredentialID),
		zap.String("dataset_id", pr.DatasetID),
		zap.String("chat_id", pr.ChatID),
		zap.String("user_text", userText),
		zap.Int("output_mapping_count", len(pr.OutputMapping)),
	)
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
		return
	}

	var contextText string
	var retrievedChunks []integration.RetrievedChunk
	if pr.FetchMode == "fetch_all" && pr.DatasetID != "" {
		chunks, err := ragClient.FetchAllChunks(ctx, pr.DatasetID)
		if err != nil {
			elapsed := int(time.Since(start).Milliseconds())
			e.logger.Warn("RAGFlow fetch all failed", zap.Error(err))
			traceOut <- domain.OutTraceEvent{
				Type:       "trace",
				NodeID:     pr.NodeID,
				NodeType:   string(domain.NodeRAGFlow),
				Event:      "error",
				DurationMs: &elapsed,
				Timestamp:  time.Now().UnixMilli(),
			}
			ragClient.Close()
			return
		}
		retrievedChunks = chunks
		var sb strings.Builder
		for _, chunk := range retrievedChunks {
			sb.WriteString(chunk.Content)
			sb.WriteString("\n---\n")
		}
		contextText = sb.String()
	} else if pr.ChatID != "" {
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
			return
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
			return
		}
		retrievedChunks = result.Chunks
		e.logger.Info("RAGFlow retrieve result",
			zap.Int("chunks_returned", len(retrievedChunks)),
			zap.Float64("threshold", pr.SimilarityThreshold),
			zap.Int("top_k", topK),
		)
		var sb strings.Builder
		for _, chunk := range retrievedChunks {
			sb.WriteString(chunk.Content)
			sb.WriteString("\n---\n")
		}
		contextText = sb.String()
	}
	ragClient.Close()

	elapsed := int(time.Since(start).Milliseconds())
	if len(pr.OutputMapping) > 0 && len(retrievedChunks) > 0 {
		if session.Variables == nil {
			session.Variables = make(domain.SessionVariables)
		}
		row := ParseChunkFields(retrievedChunks[0].Content)
		for srcCol, varName := range pr.OutputMapping {
			col := strings.TrimPrefix(srcCol, "- ")
			if val, ok := row[col]; ok {
				session.Variables[varName] = val
			} else if val, ok := row[srcCol]; ok {
				session.Variables[varName] = val
			}
		}
		e.logger.Info("RAGFlow output mapping applied",
			zap.Int("mappings", len(pr.OutputMapping)),
			zap.Any("session_vars", session.Variables),
		)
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

func (e *graphExecutionEngine) executePreTemplateNode(session *ExecutionSession, pt PreTemplateNode, traceOut chan<- domain.OutTraceEvent) {
	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    pt.NodeID,
		NodeType:  string(domain.NodeTextTemplate),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()
	rendered := pt.Template
	for k, v := range session.Variables {
		if s, ok := v.(string); ok {
			rendered = strings.ReplaceAll(rendered, "{{"+k+"}}", s)
		}
	}
	if session.Variables == nil {
		session.Variables = make(domain.SessionVariables)
	}
	if pt.OutputVariable != "" {
		session.Variables[pt.OutputVariable] = rendered
	}
	elapsed := int(time.Since(start).Milliseconds())
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     pt.NodeID,
		NodeType:   string(domain.NodeTextTemplate),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}
	e.logger.Info("text template rendered",
		zap.String("output_var", pt.OutputVariable),
		zap.Int("rendered_len", len(rendered)),
	)
}

func (e *graphExecutionEngine) executeOutputNodes(ctx context.Context, session *ExecutionSession, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error {
	e.logger.Info("executeOutputNodes starting",
		zap.Int("output_count", len(session.Graph.OutputNodes)),
		zap.Bool("has_tts", session.TTSProvider != nil),
	)

	var lastTemplateVar string
	for _, pt := range session.Graph.PreTemplateNodes {
		if pt.OutputVariable != "" {
			lastTemplateVar = pt.OutputVariable
		}
	}

	for _, out := range session.Graph.OutputNodes {
		traceOut <- domain.OutTraceEvent{
			Type:      "trace",
			NodeID:    out.NodeID,
			NodeType:  "output_" + out.OutputType,
			Event:     "enter",
			Timestamp: time.Now().UnixMilli(),
		}
		start := time.Now()

		var text string
		srcVar := out.SourceVariable
		srcVar = strings.TrimPrefix(srcVar, "{{")
		srcVar = strings.TrimSuffix(srcVar, "}}")
		srcVar = strings.TrimSpace(srcVar)
		if srcVar != "" {
			if v, ok := session.Variables[srcVar]; ok {
				text, _ = v.(string)
			}
		}
		if text == "" && out.Message != "" {
			text = out.Message
		}
		if text == "" && lastTemplateVar != "" && out.OutputType == "voice" {
			if v, ok := session.Variables[lastTemplateVar]; ok {
				text, _ = v.(string)
			}
		}

		e.logger.Info("executing output node",
			zap.String("node_id", out.NodeID),
			zap.String("type", out.OutputType),
			zap.String("src_var", srcVar),
			zap.Int("text_len", len(text)),
		)

		switch out.OutputType {
		case "text":
			if session.TextOut != nil && text != "" {
				session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: text}
			}
		case "voice":
			if text != "" {
				e.streamTTSToClient(ctx, session, text, audioOut, traceOut)
			} else {
				e.logger.Warn("voice output skipped: no text", zap.String("node_id", out.NodeID), zap.String("src_var", srcVar))
			}
		case "end":
			if session.TextOut != nil && text != "" {
				session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: text}
			}
			session.FlowComplete = true
		}

		elapsed := int(time.Since(start).Milliseconds())
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     out.NodeID,
			NodeType:   "output_" + out.OutputType,
			Event:      "exit",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
	}

	return nil
}

func (e *graphExecutionEngine) executeOutboundDial(ctx context.Context, session *ExecutionSession, traceOut chan<- domain.OutTraceEvent) error {
	dialCfg := session.Graph.OutboundDialConfig
	node := session.Graph.OutboundDialNode

	traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    node.ID,
		NodeType:  "outboundDial",
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}
	start := time.Now()

	phoneNumber := dialCfg.PhoneNumber
	if dialCfg.PhoneNumberVariable != "" {
		if v, ok := session.Variables[dialCfg.PhoneNumberVariable]; ok {
			if s, ok := v.(string); ok && s != "" {
				phoneNumber = s
			}
		}
	}
	if strings.Contains(phoneNumber, "{{") {
		for k, v := range session.Variables {
			if s, ok := v.(string); ok {
				phoneNumber = strings.ReplaceAll(phoneNumber, "{{"+k+"}}", s)
			}
		}
		phoneNumber = strings.TrimSpace(phoneNumber)
	}
	if phoneNumber == "" {
		elapsed := int(time.Since(start).Milliseconds())
		traceOut <- domain.OutTraceEvent{
			Type:       "trace",
			NodeID:     node.ID,
			NodeType:   "outboundDial",
			Event:      "exit",
			DurationMs: &elapsed,
			Timestamp:  time.Now().UnixMilli(),
		}
		return fmt.Errorf("no phone number for outbound dial")
	}

	var wavData []byte
	var voiceText string

	if dialCfg.VoiceSource != "" {
		if raw, ok := session.Variables[dialCfg.VoiceSource]; ok {
			switch v := raw.(type) {
			case []byte:
				wavData = v
				e.logger.Info("executeOutboundDial: using WAV from voice_source", zap.String("var", dialCfg.VoiceSource), zap.Int("wav_bytes", len(wavData)))
			case string:
				voiceText = v
			}
		}
	}

	if wavData == nil && voiceText == "" {
		if cached, ok := session.Variables["tts_audio"].([]byte); ok && len(cached) > 0 {
			wavData = cached
			e.logger.Info("executeOutboundDial: using cached tts_audio WAV", zap.Int("wav_bytes", len(wavData)))
		}
	}

	if wavData == nil && voiceText == "" {
		if v, ok := session.Variables["llm_response"].(string); ok && v != "" {
			voiceText = v
		}
	}
	if wavData == nil && voiceText == "" {
		for _, out := range session.Graph.OutputNodes {
			if out.OutputType != "voice" {
				continue
			}
			srcVar := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(out.SourceVariable, "{{"), "}}"))
			if srcVar != "" {
				if v, ok := session.Variables[srcVar]; ok {
					if s, _ := v.(string); s != "" {
						voiceText = s
						break
					}
				}
			}
			if out.Message != "" {
				voiceText = out.Message
				break
			}
		}
	}
	if wavData == nil && voiceText == "" {
		var lastTemplateVar string
		for _, pt := range session.Graph.PreTemplateNodes {
			if pt.OutputVariable != "" {
				lastTemplateVar = pt.OutputVariable
			}
		}
		if lastTemplateVar != "" {
			if v, ok := session.Variables[lastTemplateVar]; ok {
				voiceText, _ = v.(string)
			}
		}
	}
	if wavData == nil && voiceText == "" {
		return fmt.Errorf("no voice text for outbound dial")
	}
	if voiceText != "" {
		e.logger.Info("executeOutboundDial: voice text resolved", zap.Int("text_len", len(voiceText)), zap.String("text_preview", truncate(voiceText, 100)))
	}

	if wavData == nil {
		ttsProv := session.TTSProvider
		if ttsProv == nil {
			ttsProv = e.defaultTTSProvider
		}
		if ttsProv == nil {
			return fmt.Errorf("no TTS provider for outbound dial")
		}

		ttsConfig := provider.TTSConfig{
			Voice:      session.Graph.TTSConfig.Voice,
			Speed:      session.Graph.TTSConfig.Speed,
			Format:     session.Graph.TTSConfig.Format,
			SampleRate: 16000,
		}
		audioCh, err := ttsProv.Synthesize(ctx, voiceText, ttsConfig)
		if err != nil {
			return fmt.Errorf("TTS synthesis for dial: %w", err)
		}
		var pcm []byte
		for chunk := range audioCh {
			pcm = append(pcm, chunk...)
		}
		if len(pcm) == 0 {
			return fmt.Errorf("no audio generated for outbound dial")
		}
		wavData = BuildWAV(pcm, 16000, 1, 16)
	}

	callerID := dialCfg.CallerID
	if callerID == "" {
		callerID = "0000000000"
	}

	reqBody := map[string]string{
		"to":         phoneNumber,
		"from":       callerID,
		"mode":       "playback",
		"trunk_id":   dialCfg.TrunkID,
		"audio_data": base64.StdEncoding.EncodeToString(wavData),
	}

	body, _ := json.Marshal(reqBody)

	e.logger.Info("originating outbound call",
		zap.String("to", phoneNumber),
		zap.String("trunk_id", dialCfg.TrunkID),
		zap.Int("audio_bytes", len(wavData)),
	)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.gatewayURL+"/call", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("building gateway request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("gateway call: %w", err)
	}
	defer resp.Body.Close()

	var gwResp struct {
		Status     string `json:"status"`
		CallID     string `json:"call_id"`
		CallStatus string `json:"call_status"`
		Error      string `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&gwResp)

	elapsed := int(time.Since(start).Milliseconds())
	traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     node.ID,
		NodeType:   "outboundDial",
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}

	if session.TextOut != nil {
		statusMsg := fmt.Sprintf("Call to %s: %s", phoneNumber, gwResp.CallStatus)
		if gwResp.Error != "" {
			statusMsg += " (" + gwResp.Error + ")"
		}
		session.TextOut <- domain.OutLLMToken{Type: "llm_token", Token: statusMsg}
	}

	if gwResp.Status == "error" {
		return fmt.Errorf("call failed: %s", gwResp.Error)
	}
	return nil
}

func (e *graphExecutionEngine) ExecuteCampaignTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables, audioOut chan<- []byte) (string, error) {
	vars := make(domain.SessionVariables, len(variables))
	for k, v := range variables {
		vars[k] = v
	}

	traceOut := make(chan domain.OutTraceEvent, 50)
	textOut := make(chan domain.OutLLMToken, 100)

	session := &ExecutionSession{
		SessionID:        fmt.Sprintf("campaign-%d", time.Now().UnixNano()),
		TenantID:         tenantID,
		Graph:            graph,
		DatabaseService:  e.dbSvc,
		Variables:        vars,
		TextOut:          textOut,
		MaxToolCalls:     5,
		CampaignMode: true,
	}

	go func() {
		for range traceOut {
		}
	}()

	var output strings.Builder
	go func() {
		for tok := range textOut {
			output.WriteString(tok.Token)
		}
	}()

	err := e.ExecuteTurn(ctx, session, "", audioOut, traceOut)
	session.TTSWg.Wait()
	close(traceOut)
	close(textOut)

	return output.String(), err
}

func (e *graphExecutionEngine) ExecuteCampaignSIPTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables) (string, []byte, error) {
	vars := make(domain.SessionVariables, len(variables))
	for k, v := range variables {
		vars[k] = v
	}

	audioOut := make(chan []byte, 100)
	traceOut := make(chan domain.OutTraceEvent, 50)
	textOut := make(chan domain.OutLLMToken, 100)

	session := &ExecutionSession{
		SessionID:        fmt.Sprintf("campaign-%d", time.Now().UnixNano()),
		TenantID:         tenantID,
		Graph:            graph,
		DatabaseService:  e.dbSvc,
		Variables:        vars,
		TextOut:          textOut,
		MaxToolCalls:     5,
		CampaignMode: true,
	}

	go func() {
		for range traceOut {
		}
	}()

	var output strings.Builder
	go func() {
		for tok := range textOut {
			output.WriteString(tok.Token)
		}
	}()

	var pcm []byte
	var audioDone chan struct{} = make(chan struct{})
	go func() {
		for chunk := range audioOut {
			pcm = append(pcm, chunk...)
		}
		close(audioDone)
	}()

	err := e.ExecuteTurn(ctx, session, "", audioOut, traceOut)
	session.TTSWg.Wait()
	close(audioOut)
	close(traceOut)
	close(textOut)
	<-audioDone

	outputText := output.String()
	if err != nil {
		return outputText, nil, err
	}

	if len(pcm) == 0 {
		return outputText, nil, nil
	}

	wavData := BuildWAV(pcm, 16000, 1, 16)
	return outputText, wavData, nil
}

func BuildWAV(pcm []byte, rate, channels, bitsPerSample int) []byte {
	dataLen := len(pcm)
	byteRate := rate * channels * bitsPerSample / 8
	blockAlign := channels * bitsPerSample / 8

	buf := make([]byte, 44+dataLen)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataLen))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(buf[24:28], uint32(rate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(byteRate))
	binary.LittleEndian.PutUint16(buf[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(buf[34:36], uint16(bitsPerSample))
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataLen))
	copy(buf[44:], pcm)
	return buf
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
		prompt := session.Graph.LLMConfig.SystemPrompt
		for k, v := range session.Variables {
			if s, ok := v.(string); ok {
				prompt = strings.ReplaceAll(prompt, "{{"+k+"}}", s)
			}
		}
		messages = append(messages, provider.LLMMessage{
			Role:    "system",
			Content: prompt,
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

		case domain.NodeDTMF:
			if session.TelephonyProvider == nil {
				return "", fmt.Errorf("telephony provider not initialized")
			}
			dtmfCfg, _ := parseNodeConfig[domain.DTMFConfig](*sourceNode)
			var args struct {
				MaxDigits   int    `json:"max_digits"`
				TimeoutS    int    `json:"timeout_s"`
				FinishOnKey string `json:"finish_on_key"`
				Prompt      string `json:"prompt"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			maxDigits := args.MaxDigits
			if maxDigits == 0 {
				maxDigits = dtmfCfg.MaxDigits
			}
			if maxDigits == 0 {
				maxDigits = 1
			}
			timeoutS := args.TimeoutS
			if timeoutS == 0 {
				timeoutS = dtmfCfg.Timeout
			}
			if timeoutS == 0 {
				timeoutS = 10
			}
			finishKey := args.FinishOnKey
			if finishKey == "" {
				finishKey = dtmfCfg.FinishOnKey
			}
			if finishKey == "" {
				finishKey = "#"
			}

			digits, err := session.TelephonyProvider.CollectDTMF(ctx, session.CallID, maxDigits, time.Duration(timeoutS)*time.Second, finishKey)
			if err != nil {
				return "", fmt.Errorf("collecting DTMF: %w", err)
			}

			varName := dtmfCfg.VariableName
			if varName == "" {
				varName = "dtmf_input"
			}
			if session.Variables == nil {
				session.Variables = make(domain.SessionVariables)
			}
			session.Variables[varName] = digits

			return fmt.Sprintf("Collected DTMF digits: %s", digits), nil

		case domain.NodeCallTransfer:
			if session.TelephonyProvider == nil {
				return "", fmt.Errorf("telephony provider not initialized")
			}
			xferCfg, _ := parseNodeConfig[domain.CallTransferConfig](*sourceNode)
			var args struct {
				Target       string `json:"target_number"`
				Mode         string `json:"mode"`
				Announcement string `json:"announcement"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			target := args.Target
			if target == "" {
				target = xferCfg.Target
			}
			if target == "" {
				return "", fmt.Errorf("transfer target number is required")
			}
			mode := args.Mode
			if mode == "" {
				mode = xferCfg.Mode
			}
			if mode == "" {
				mode = "blind"
			}
			callerID := xferCfg.CallerID

			switch mode {
			case "attended":
				announcement := args.Announcement
				if announcement == "" {
					announcement = xferCfg.Announcement
				}
				err := session.TelephonyProvider.AttendedTransfer(ctx, session.CallID, target, callerID, announcement)
				if err != nil {
					return "", fmt.Errorf("attended transfer: %w", err)
				}
				return fmt.Sprintf("Call transferred (attended) to %s", target), nil
			default:
				err := session.TelephonyProvider.BlindTransfer(ctx, session.CallID, target, callerID)
				if err != nil {
					return "", fmt.Errorf("blind transfer: %w", err)
				}
				return fmt.Sprintf("Call transferred (blind) to %s", target), nil
			}

		case domain.NodeCallControl:
			if session.TelephonyProvider == nil {
				return "", fmt.Errorf("telephony provider not initialized")
			}
			ctrlCfg, _ := parseNodeConfig[domain.CallControlConfig](*sourceNode)
			var args struct {
				Action string `json:"action"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			action := args.Action
			if action == "" {
				action = ctrlCfg.Action
			}

			switch action {
			case "hold":
				err := session.TelephonyProvider.HoldCall(ctx, session.CallID, ctrlCfg.HoldMusic)
				if err != nil {
					return "", fmt.Errorf("hold call: %w", err)
				}
				return "Call placed on hold", nil
			case "resume":
				err := session.TelephonyProvider.ResumeCall(ctx, session.CallID)
				if err != nil {
					return "", fmt.Errorf("resume call: %w", err)
				}
				return "Call resumed", nil
			case "mute":
				err := session.TelephonyProvider.MuteCall(ctx, session.CallID)
				if err != nil {
					return "", fmt.Errorf("mute call: %w", err)
				}
				return "Call muted", nil
			case "unmute":
				err := session.TelephonyProvider.UnmuteCall(ctx, session.CallID)
				if err != nil {
					return "", fmt.Errorf("unmute call: %w", err)
				}
				return "Call unmuted", nil
			case "hangup":
				err := session.TelephonyProvider.EndCall(ctx, session.CallID)
				if err != nil {
					return "", fmt.Errorf("hangup call: %w", err)
				}
				return "Call ended", nil
			default:
				return "", fmt.Errorf("unknown call control action: %s", action)
			}

		case domain.NodeOutboundDial:
			if session.TelephonyProvider == nil {
				return "", fmt.Errorf("telephony provider not initialized")
			}
			dialCfg, _ := parseNodeConfig[domain.OutboundDialConfig](*sourceNode)
			var args struct {
				PhoneNumber string `json:"phone_number"`
				CallerID    string `json:"caller_id"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			phoneNumber := args.PhoneNumber
			if phoneNumber == "" {
				phoneNumber = dialCfg.PhoneNumber
			}
			if phoneNumber == "" {
				return "", fmt.Errorf("phone_number is required for outbound dial")
			}
			callerID := args.CallerID
			if callerID == "" {
				callerID = dialCfg.CallerID
			}

			dialTimeout := time.Duration(dialCfg.DialTimeout) * time.Second
			if dialTimeout == 0 {
				dialTimeout = 30 * time.Second
			}

			callID, err := session.TelephonyProvider.MakeCall(ctx, callerID, phoneNumber, provider.OutboundOpts{
				DialTimeout: dialTimeout,
			})
			if err != nil {
				return "", fmt.Errorf("outbound dial: %w", err)
			}
			return fmt.Sprintf("Outbound call initiated, call_id: %s", callID), nil

		case domain.NodeConference:
			if session.TelephonyProvider == nil {
				return "", fmt.Errorf("telephony provider not initialized")
			}
			confCfg, _ := parseNodeConfig[domain.ConferenceConfig](*sourceNode)
			var args struct {
				Action            string `json:"action"`
				ParticipantNumber string `json:"participant_number"`
			}
			json.Unmarshal([]byte(call.ArgumentsBuffer), &args)

			switch args.Action {
			case "create":
				maxPart := confCfg.MaxParticipants
				if maxPart == 0 {
					maxPart = 10
				}
				confID, err := session.TelephonyProvider.CreateConference(ctx, provider.ConferenceOpts{
					MaxParticipants: maxPart,
					MuteOnJoin:      confCfg.MuteOnJoin,
					Record:          confCfg.RecordConf,
				})
				if err != nil {
					return "", fmt.Errorf("create conference: %w", err)
				}
				if session.Variables == nil {
					session.Variables = make(domain.SessionVariables)
				}
				session.Variables["conference_id"] = confID
				return fmt.Sprintf("Conference created, conference_id: %s", confID), nil
			case "add":
				confID, _ := session.Variables["conference_id"].(string)
				if confID == "" {
					return "", fmt.Errorf("no active conference found")
				}
				err := session.TelephonyProvider.AddToConference(ctx, confID, session.CallID)
				if err != nil {
					return "", fmt.Errorf("add to conference: %w", err)
				}
				return "Added to conference", nil
			case "remove":
				confID, _ := session.Variables["conference_id"].(string)
				if confID == "" {
					return "", fmt.Errorf("no active conference found")
				}
				err := session.TelephonyProvider.RemoveFromConference(ctx, confID, session.CallID)
				if err != nil {
					return "", fmt.Errorf("remove from conference: %w", err)
				}
				return "Removed from conference", nil
			default:
				return "", fmt.Errorf("unknown conference action: %s (expected create, add, or remove)", args.Action)
			}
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
		e.logger.Warn("streamTTSToClient: no TTS provider")
		return
	}
	e.logger.Info("streamTTSToClient starting", zap.Int("text_len", len(text)))

	select {
	case traceOut <- domain.OutTraceEvent{
		Type:      "trace",
		NodeID:    session.Graph.TTSNode.ID,
		NodeType:  string(domain.NodeTTS),
		Event:     "enter",
		Timestamp: time.Now().UnixMilli(),
	}:
	default:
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

		if session.Graph.TTSConfig.OutputMode == "wav" {
			session.ttsAudioMu.Lock()
			session.TTSAudio = append(session.TTSAudio, chunk...)
			session.ttsAudioMu.Unlock()
		}

		select {
		case audioOut <- chunk:
		case <-ctx.Done():
			return
		}
	}

	elapsed := int(time.Since(start).Milliseconds())
	select {
	case traceOut <- domain.OutTraceEvent{
		Type:       "trace",
		NodeID:     session.Graph.TTSNode.ID,
		NodeType:   string(domain.NodeTTS),
		Event:      "exit",
		DurationMs: &elapsed,
		Timestamp:  time.Now().UnixMilli(),
	}:
	default:
	}
}

func (e *graphExecutionEngine) isAncestor(edges []domain.GraphEdge, ancestorID, nodeID string) bool {
	visited := map[string]bool{}
	queue := []string{nodeID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, edge := range edges {
			if edge.Target == cur && !visited[edge.Source] {
				if edge.Source == ancestorID {
					return true
				}
				visited[edge.Source] = true
				queue = append(queue, edge.Source)
			}
		}
	}
	return false
}

func isNodeConnected(edges []domain.GraphEdge, nodeID string) bool {
	for _, e := range edges {
		if e.Source == nodeID || e.Target == nodeID {
			return true
		}
	}
	return false
}

func (e *graphExecutionEngine) topologicalSort(graph *CompiledGraph) []string {
	inDegree := map[string]int{}
	outEdges := map[string][]string{}
	allNodes := map[string]bool{}

	for _, edge := range graph.Edges {
		allNodes[edge.Source] = true
		allNodes[edge.Target] = true
	}
	for id := range allNodes {
		inDegree[id] = 0
	}
	for _, edge := range graph.Edges {
		inDegree[edge.Target]++
		outEdges[edge.Source] = append(outEdges[edge.Source], edge.Target)
	}

	var queue []string
	for id := range allNodes {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}

	var sorted []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		sorted = append(sorted, node)
		for _, next := range outEdges[node] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return sorted
}

func (e *graphExecutionEngine) getNodeType(graph *CompiledGraph, nodeID string) string {
	if graph.VoiceTrigger.ID == nodeID {
		return string(graph.VoiceTrigger.Type)
	}
	if graph.LLMNode.ID != "" && graph.LLMNode.ID == nodeID {
		return string(domain.NodeLLMBrain)
	}
	for _, n := range graph.TextNodes {
		if n.ID == nodeID {
			return string(domain.NodeText)
		}
	}
	for _, pt := range graph.PreTemplateNodes {
		if pt.NodeID == nodeID {
			return string(domain.NodeTextTemplate)
		}
	}
	for _, pr := range graph.PreRAGNodes {
		if pr.NodeID == nodeID {
			return string(domain.NodeRAGFlow)
		}
	}
	for _, pq := range graph.PreQueryNodes {
		if pq.NodeID == nodeID {
			return string(domain.NodeDatabase)
		}
	}
	for _, out := range graph.OutputNodes {
		if out.NodeID == nodeID {
			switch out.OutputType {
			case "voice":
				return string(domain.NodeOutputVoice)
			case "text":
				return string(domain.NodeOutputText)
			case "end":
				return string(domain.NodeOutputEnd)
			}
		}
	}
	if graph.OutboundDialNode != nil && graph.OutboundDialNode.ID == nodeID {
		return string(domain.NodeOutboundDial)
	}
	if graph.SIPGateway != nil && graph.SIPGateway.ID == nodeID {
		return string(domain.NodeSIPGateway)
	}
	if graph.MemoryNode != nil && graph.MemoryNode.ID == nodeID {
		return string(domain.NodeConversationMemory)
	}
	if graph.STTNode.ID == nodeID {
		return string(domain.NodeSTT)
	}
	if graph.TTSNode.ID == nodeID {
		return string(domain.NodeTTS)
	}
	for _, n := range graph.ToolNodes {
		if n.ID == nodeID {
			return string(n.Type)
		}
	}
	for _, n := range graph.Conditionals {
		if n.ID == nodeID {
			return string(domain.NodeConditional)
		}
	}
	for _, n := range graph.Variables {
		if n.ID == nodeID {
			return string(domain.NodeVariable)
		}
	}
	for _, n := range graph.WaitNodes {
		if n.ID == nodeID {
			return string(domain.NodeWait)
		}
	}
	return ""
}

func (e *graphExecutionEngine) getUpstreamOutputs(session *ExecutionSession, nodeID string) map[string]string {
	outputs := make(map[string]string)
	if session.Variables == nil {
		return outputs
	}
	for _, edge := range session.Graph.Edges {
		if edge.Target != nodeID {
			continue
		}
		sourceID := edge.Source
		for _, pt := range session.Graph.PreTemplateNodes {
			if pt.NodeID == sourceID && pt.OutputVariable != "" {
				if val, ok := session.Variables[pt.OutputVariable].(string); ok && val != "" {
					outputs[pt.OutputVariable] = val
				}
			}
		}
		for _, pr := range session.Graph.PreRAGNodes {
			if pr.NodeID == sourceID {
				for _, varName := range pr.OutputMapping {
					if val, ok := session.Variables[varName].(string); ok && val != "" {
						outputs[varName] = val
					}
				}
			}
		}
		for _, pq := range session.Graph.PreQueryNodes {
			if pq.NodeID == sourceID {
				for _, varName := range pq.OutputMapping {
					if val, ok := session.Variables[varName].(string); ok && val != "" {
						outputs[varName] = val
					}
				}
			}
		}
		if session.Graph.LLMNode.ID != "" && sourceID == session.Graph.LLMNode.ID {
			if val, ok := session.Variables["llm_response"].(string); ok && val != "" {
				outputs["llm_response"] = val
			}
		}
	}
	return outputs
}

func (e *graphExecutionEngine) resolveOutputText(session *ExecutionSession, nodeID string, upstream map[string]string) string {
	for _, out := range session.Graph.OutputNodes {
		if out.NodeID != nodeID {
			continue
		}
		srcVar := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(out.SourceVariable, "{{"), "}}"))
		if srcVar != "" {
			if v, ok := session.Variables[srcVar].(string); ok && v != "" {
				return v
			}
		}
		for _, val := range upstream {
			if val != "" {
				return val
			}
		}
		return out.Message
	}
	return ""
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

func ParseChunkFields(content string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(strings.TrimSpace(content), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == "---" {
			continue
		}
		if strings.HasPrefix(line, "- ") {
			line = line[2:]
		}
		if idx := strings.Index(line, ": "); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+2:])
			if key != "" {
				result[key] = val
			}
		}
	}

	if len(result) > 0 {
		return result
	}

	// Fallback: pipe-delimited markdown table (| col1 | col2 |)
	var dataLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == "---" {
			continue
		}
		if strings.Contains(line, "---") && strings.Contains(line, "|") {
			continue
		}
		if strings.HasPrefix(line, "|") {
			dataLines = append(dataLines, line)
		}
	}
	if len(dataLines) >= 2 {
		headers := splitPipeLine(dataLines[0])
		values := splitPipeLine(dataLines[1])
		for i, h := range headers {
			if i < len(values) && h != "" {
				result[h] = values[i]
			}
		}
		return result
	}

	// Fallback: CSV (header row, data row)
	var nonEmpty []string
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t != "" && t != "---" {
			nonEmpty = append(nonEmpty, t)
		}
	}
	if len(nonEmpty) >= 2 && strings.Contains(nonEmpty[0], ",") {
		headers := strings.Split(nonEmpty[0], ",")
		values := strings.Split(nonEmpty[1], ",")
		for i, h := range headers {
			h = strings.TrimSpace(h)
			if i < len(values) && h != "" {
				result[h] = strings.TrimSpace(values[i])
			}
		}
	}

	return result
}

func splitPipeLine(line string) []string {
	line = strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(line), "|"), "|")
	parts := strings.Split(line, "|")
	var out []string
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}
