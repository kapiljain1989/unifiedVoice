package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/integration"
	"github.com/unifiedvoice/services/agent-engine/internal/provider"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

// GraphExecutionEngine compiles and executes agent graphs in real-time voice sessions.
// It orchestrates the voice pipeline: STT -> LLM -> TTS -> speaker output, with support for tools, RAG, and telephony.
// Agents are defined as directed graphs with nodes (STT, LLM, TTS, tools, etc.) and edges defining execution order.
type GraphExecutionEngine interface {
	// LoadGraph compiles a graph definition into an executable form, resolving node types and credentials.
	// It performs topological analysis, auto-resolves missing credentials, and prepares tool definitions for LLM calling.
	// Returns a CompiledGraph ready for execution, or an error if compilation fails.
	//
	// Example:
	//   compiled, err := engine.LoadGraph(ctx, graphDef, credResolver, "tenant-123")
	//   if err != nil {
	//       return fmt.Errorf("failed to compile graph: %w", err)
	//   }
	LoadGraph(ctx context.Context, graphData domain.GraphDefinition, credResolver CredentialResolver, tenantID string) (*CompiledGraph, error)

	// ExecuteTurn processes one user input turn in a real-time session.
	// Executes the graph pipeline: pre-enrichment (RAG, DB queries, templates) -> LLM -> TTS -> output nodes.
	// Supports barge-in interruption and yields audio chunks and trace events for monitoring.
	//
	// Example:
	//   audioOut := make(chan []byte, 100)
	//   traceOut := make(chan domain.OutTraceEvent, 50)
	//   err := engine.ExecuteTurn(ctx, session, "What is the weather?", audioOut, traceOut)
	ExecuteTurn(ctx context.Context, session *ExecutionSession, userText string, audioOut chan<- []byte, traceOut chan<- domain.OutTraceEvent) error

	// ExecuteCampaignTask runs the graph in campaign mode (batch processing) with variables from a record.
	// Returns the final text output (LLM response) and any error.
	ExecuteCampaignTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables, audioOut chan<- []byte) (string, error)

	// ExecuteCampaignSIPTask runs the graph in campaign mode and returns both text and synthesized WAV audio for SIP playback.
	ExecuteCampaignSIPTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables) (string, []byte, error)

	// SetGatewayConfig configures the voice gateway URL for outbound dial nodes and audio storage.
	SetGatewayConfig(gatewayURL, audioBaseURL string, audioStore *sync.Map)

	// RouteAudioChunk sends incoming audio to the STT engine and returns partial/final transcriptions.
	// Handles provider initialization and streaming state management.
	RouteAudioChunk(ctx context.Context, session *ExecutionSession, audioData []byte) (*domain.OutPartialSTT, *domain.OutFinalSTT, error)

	// HandleBargeIn interrupts ongoing TTS playback and audio buffering when the user speaks.
	// Used to support natural interruption in voice conversations.
	HandleBargeIn(ctx context.Context, session *ExecutionSession) error

	// Shutdown tears down a session: closes STT/TTS streams, MCP clients, RAGFlow sessions, and cancels pending operations.
	Shutdown(ctx context.Context, session *ExecutionSession) error
}

// CompiledGraph is the compiled, executable form of a GraphDefinition.
// It organizes nodes by type for efficient dispatch during execution and includes pre-computed tool definitions for LLM calling.
// The graph is acyclic and execution follows topological order.
type CompiledGraph struct {
	VoiceTrigger       domain.GraphNode             // Entry point for voice interaction (microphone input)
	STTNode            domain.GraphNode             // Speech-to-text configuration
	STTConfig          domain.STTConfig             // STT provider settings (language, provider)
	LLMNode            domain.GraphNode             // LLM brain configuration
	LLMConfig          domain.LLMBrainConfig        // LLM settings (model, temperature, system prompt)
	TTSNode            domain.GraphNode             // Text-to-speech configuration
	TTSConfig          domain.TTSConfig             // TTS provider settings (voice, speed, format)
	ToolNodes          []domain.GraphNode           // MCP tools, database queries, call control, etc.
	MemoryNode         *domain.GraphNode            // Optional conversation memory node
	MemoryConfig       *domain.ConversationMemoryConfig
	SIPGateway         *domain.GraphNode            // Optional SIP gateway configuration for inbound calls
	SIPGatewayConfig   *domain.SIPGatewayConfig
	OutboundDialNode   *domain.GraphNode            // Optional outbound calling node
	OutboundDialConfig *domain.OutboundDialConfig
	Conditionals       []domain.GraphNode           // Conditional branch nodes
	Variables          []domain.GraphNode           // Variable assignment nodes
	WaitNodes          []domain.GraphNode           // Wait/delay nodes
	TextNodes          []domain.GraphNode           // Static text nodes
	Edges              []domain.GraphEdge           // Graph connectivity
	ToolDefs           []LLMToolDefinition          // Pre-compiled tool definitions for LLM schema
	PreQueryNodes      []PreQueryNode               // Database queries executed before LLM
	PreRAGNodes        []PreRAGNode                 // RAG retrieval executed before LLM
	PreTemplateNodes   []PreTemplateNode            // Text template rendering executed before LLM
	PreTranslateNodes  []PreTranslateNode           // Translation nodes executed before LLM
	OutputNodes        []OutputNode                 // Output destinations (voice, text, end)
}

// OutputNode represents an output destination in the graph (voice, text, or end marker).
type OutputNode struct {
	NodeID         string // Graph node ID
	OutputType     string // "voice", "text", or "end"
	SourceVariable string // Variable name to output (e.g., "{{llm_response}}")
	Message        string // Static message if no variable
}

// LLMToolDefinition is the OpenAI tool_choice schema for a single LLM-callable tool.
// Used when building LLM completion requests.
type LLMToolDefinition struct {
	Type         string         `json:"type"`            // Always "function"
	Function     LLMFunctionDef `json:"function"`        // Function signature and parameters
	SourceNodeID string         `json:"-"`               // Internal: tracks which graph node defined this tool
}

// LLMFunctionDef is the function signature for an LLM tool.
type LLMFunctionDef struct {
	Name        string      `json:"name"`        // Tool name (e.g., "query_database", "transfer_call")
	Description string      `json:"description"` // Human-readable description for the LLM
	Parameters  interface{} `json:"parameters"`  // JSON Schema describing tool arguments
}

// PreQueryNode executes a saved database query before the LLM turn.
// Results are mapped to session variables for context injection.
type PreQueryNode struct {
	NodeID        string            // Graph node ID
	CredentialID  string            // Database credential ID
	SavedQueryID  string            // Saved query ID
	QueryName     string            // Query name for logging
	Params        map[string]string // Query parameters
	OutputMapping map[string]string // Column name -> session variable mapping
}

// PreRAGNode retrieves context from RAGFlow before the LLM turn.
// Supports three modes: semantic search on a dataset, chat-based retrieval, or fetch all chunks.
type PreRAGNode struct {
	NodeID              string            // Graph node ID
	CredentialID        string            // RAGFlow credential ID
	DatasetID           string            // Dataset ID for retrieval
	ChatID              string            // Chat assistant ID (if using chat mode)
	TopK                int               // Number of chunks to retrieve
	SimilarityThreshold float64           // Minimum similarity score (0-1)
	RerankID            string            // Reranking model ID (empty = no reranking)
	OutputMapping       map[string]string // Chunk field -> session variable mapping
	FetchMode           string            // "fetch_all", "retrieve", or "chat"
}

// PreTemplateNode renders a text template with session variables before the LLM turn.
// Output is stored in a session variable for downstream use.
type PreTemplateNode struct {
	NodeID         string // Graph node ID
	Template       string // Template string with {{variable}} placeholders
	OutputVariable string // Variable name to store rendered output
}

// PreTranslateNode translates text between languages using an LLM before the main LLM turn.
type PreTranslateNode struct {
	NodeID         string
	Provider       string
	Model          string
	SourceLanguage string
	TargetLanguage string
	InputVariable  string
	OutputVariable string
	CredentialID   string
}

// ExecutionSession represents the runtime state of a graph execution for a single user session.
// It maintains streaming providers, conversation history, variables, and channels for real-time I/O.
// A session can span multiple turns and supports both WebSocket (browser) and SIP (phone) interactions.
type ExecutionSession struct {
	SessionID         string                               // Unique session identifier
	AgentID           string                               // Agent that owns this session
	TenantID          string                               // Tenant/organization ID
	UserID            string                               // User ID
	Graph             *CompiledGraph                       // Compiled graph definition
	STTProvider       provider.STTStreamingProvider        // Speech-to-text streaming engine
	STTHandle         provider.STTStreamHandle             // STT stream handle (provider-specific)
	LLMProvider       provider.LLMStreamingProvider        // LLM streaming engine
	TTSProvider       provider.TTSStreamingProvider        // Text-to-speech streaming engine
	MCPClients        map[string]*integration.MCPClient    // MCP tool connections keyed by node ID
	RAGFlowClient     *integration.RAGFlowClient           // RAGFlow vector DB client
	RAGFlowSessionID  string                               // Current RAGFlow session ID
	RAGFlowChatID     string                               // Current RAGFlow chat ID
	DatabaseService   DatabaseService                     // Database query service
	TextOut           chan<- domain.OutLLMToken            // Channel for streaming LLM tokens and tool calls to client
	ConvHistory       []domain.ConversationMessage         // Conversation history (user and assistant messages)
	Variables         domain.SessionVariables              // Session variables (context, extracted data, outputs)
	TurnNumber        int                                  // Current turn number
	CurrentTurn       *domain.ConversationTurn             // Metadata for current turn (timing, text, interruption)
	AudioBuffer       *AudioBuffer                         // Circular buffer for incoming audio
	BargeInCancel     context.CancelFunc                   // Cancel TTS playback on user speech
	TelephonyProvider provider.TelephonyProvider           // SIP call control (transfer, DTMF, hold, etc.)
	CallID            string                               // SIP call ID (for telephony sessions)
	CallMetadata      map[string]string                    // Metadata from incoming call (ANI, DNIS, etc.)
	MaxToolCalls      int                                  // Max tool calls per turn (prevents infinite loops)
	TotalToolCalls    int                                  // Total tool calls in session (prevents resource exhaustion)
	FlowComplete      bool                                 // Set when an end node or final output is reached
	CampaignMode      bool                                 // True if running in batch/campaign mode (no WebSocket output)
	TTSWg             sync.WaitGroup                       // Waits for TTS pipeline to complete
	TTSAudio          []byte                               // Accumulated TTS audio (PCM) when in WAV output mode
	ttsAudioMu        sync.Mutex                           // Protects TTSAudio concurrent access
	DTMFCh            chan string                           // DTMF digits from voice gateway via WebSocket
	ControlCh         chan map[string]string                // Control events sent to voice gateway (transfer, hangup)
}

type graphExecutionEngine struct {
	credSvc            CredentialService
	providerFactory    provider.ProviderFactory
	mcpPool            *integration.MCPConnectionPool
	providerCache      *ProviderCache
	defaultLLMProvider provider.LLMStreamingProvider
	defaultTTSProvider provider.TTSStreamingProvider
	dbSvc              DatabaseService
	feedbackRepo       repository.FeedbackRepo
	llmUsageRepo       repository.LLMUsageRepo
	gatewayURL         string
	audioBaseURL       string
	audioStore         *sync.Map
	logger             *zap.Logger
}

// NewGraphExecutionEngine creates a new GraphExecutionEngine with the given dependencies.
func NewGraphExecutionEngine(
	credSvc CredentialService,
	providerFactory provider.ProviderFactory,
	mcpPool *integration.MCPConnectionPool,
	providerCache *ProviderCache,
	defaultLLM provider.LLMStreamingProvider,
	defaultTTS provider.TTSStreamingProvider,
	dbSvc DatabaseService,
	feedbackRepo repository.FeedbackRepo,
	llmUsageRepo repository.LLMUsageRepo,
) GraphExecutionEngine {
	return &graphExecutionEngine{
		credSvc:            credSvc,
		providerFactory:    providerFactory,
		mcpPool:            mcpPool,
		providerCache:      providerCache,
		defaultLLMProvider: defaultLLM,
		defaultTTSProvider: defaultTTS,
		dbSvc:              dbSvc,
		feedbackRepo:       feedbackRepo,
		llmUsageRepo:       llmUsageRepo,
		logger:             observability.Logger().Named("graph-engine"),
	}
}

// SetGatewayConfig configures the voice gateway endpoint for outbound SIP calling and audio storage.
// gatewayURL is the HTTP endpoint for originating calls, audioBaseURL is the base for streaming audio URIs,
// and audioStore is a concurrent-safe map for caching generated audio.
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
				RerankID:            ragCfg.RerankID,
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
		case domain.NodeTranslate:
			cfg, _ := parseNodeConfig[domain.TranslateConfig](node)
			inputVar := cfg.InputVariable
			if inputVar == "" {
				inputVar = "user_input"
			}
			outputVar := cfg.OutputVariable
			if outputVar == "" {
				outputVar = "translated_text"
			}
			srcLang := cfg.SourceLanguage
			if srcLang == "" {
				srcLang = "auto"
			}
			tgtLang := cfg.TargetLanguage
			if tgtLang == "" {
				tgtLang = "Hindi"
			}
			compiled.PreTranslateNodes = append(compiled.PreTranslateNodes, PreTranslateNode{
				NodeID:         node.ID,
				Provider:       cfg.Provider,
				Model:          cfg.Model,
				SourceLanguage: srcLang,
				TargetLanguage: tgtLang,
				InputVariable:  inputVar,
				OutputVariable: outputVar,
				CredentialID:   cfg.CredentialID,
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
				NodeID:     node.ID,
				OutputType: "end",
				Message:    cfg.Message,
			})
		case domain.NodeOutboundDial:
			compiled.OutboundDialNode = &node
			if cfg, err := parseNodeConfig[domain.OutboundDialConfig](node); err == nil {
				compiled.OutboundDialConfig = &cfg
			}
			compiled.ToolNodes = append(compiled.ToolNodes, node)
		case domain.NodeDTMF, domain.NodeCallTransfer, domain.NodeCallControl,
			domain.NodeConference, domain.NodeDTMFSurvey:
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
			xferCfg, _ := parseNodeConfig[domain.CallTransferConfig](toolNode)
			desc := "Transfer the current call to another number or agent"
			if xferCfg.Target != "" {
				desc = fmt.Sprintf("Transfer the current call to %s. Call this tool when the caller should be transferred.", xferCfg.Target)
			}
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "transfer_call",
					Description: desc,
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"target_number": map[string]interface{}{
								"type":        "string",
								"description": "Phone number or SIP URI to transfer to (optional if pre-configured)",
							},
							"mode": map[string]interface{}{
								"type":        "string",
								"enum":        []string{"blind", "attended"},
								"description": "Transfer mode: blind (immediate) or attended (announce first)",
							},
						},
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
		case domain.NodeDTMFSurvey:
			surveyCfg, _ := parseNodeConfig[domain.DTMFSurveyConfig](toolNode)
			prompt := "Ask the caller to rate their experience on a scale of 1 to 5"
			if surveyCfg.Prompt != "" {
				prompt = surveyCfg.Prompt
			}
			compiled.ToolDefs = append(compiled.ToolDefs, LLMToolDefinition{
				Type: "function",
				Function: LLMFunctionDef{
					Name:        "collect_satisfaction_rating",
					Description: prompt + ". Collects a single DTMF digit as a satisfaction rating.",
					Parameters: map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"prompt": map[string]interface{}{
								"type":        "string",
								"description": "What to say to the caller before collecting the rating",
							},
						},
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
	for i := range compiled.PreTranslateNodes {
		resolve(&compiled.PreTranslateNodes[i].CredentialID, domain.CredTypeLLMProvider)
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
		} else if e.providerCache != nil {
			prov, model, _, err := e.providerCache.Resolve(ctx, session.TenantID, "voice")
			if err == nil {
				session.LLMProvider = prov
				if session.Graph.LLMConfig.Model == "" {
					session.Graph.LLMConfig.Model = model
				}
			} else {
				e.logger.Warn("provider cache miss for voice", zap.Error(err))
			}
		}
		if session.LLMProvider == nil && e.defaultLLMProvider != nil {
			session.LLMProvider = e.defaultLLMProvider
		}
		if session.LLMProvider == nil && !hasOutputNodes {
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

		case string(domain.NodeTranslate):
			for _, pt := range session.Graph.PreTranslateNodes {
				if pt.NodeID == nodeID {
					e.executePreTranslateNode(ctx, session, pt, traceOut)
					if pt.TargetLanguage != "" {
						session.Graph.TTSConfig.Language = targetLanguageToCode(pt.TargetLanguage)
					}
					break
				}
			}

		case string(domain.NodeLLMBrain):
			if session.LLMProvider == nil || userText == "" {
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

			llmTextOut := make(chan string, 100)
			hasTTS := session.Graph.TTSNode.ID != "" && session.TTSProvider != nil

			// Stream TTS from the LLM pipeline when:
			// 1. No output nodes (legacy voice graph), OR
			// 2. A voice output node exists downstream of LLM, OR
			// 3. An outbound dial node exists (needs TTS audio for the call), OR
			// 4. Campaign mode (needs audio collection)
			// Do NOT stream when output nodes exist but none need audio
			// (e.g. text-only output — TTS converts but doesn't play).
			needsAudioPipeline := false
			if !hasOutputNodes {
				needsAudioPipeline = true
			} else if session.CampaignMode {
				needsAudioPipeline = true
			} else if session.Graph.OutboundDialNode != nil {
				needsAudioPipeline = true
			} else if session.Graph.LLMNode.ID != "" {
				for _, out := range session.Graph.OutputNodes {
					if out.OutputType == "voice" && e.isAncestor(session.Graph.Edges, session.Graph.LLMNode.ID, out.NodeID) {
						needsAudioPipeline = true
						break
					}
				}
			}
			shouldStreamTTS := hasTTS && needsAudioPipeline

			if shouldStreamTTS {
				sentenceOut := make(chan string, 10)
				go SentenceSplitter(llmTextOut, sentenceOut)
				session.TTSWg.Add(1)
				go func() {
					defer session.TTSWg.Done()
					e.runTTSPipeline(ctx, session, sentenceOut, audioOut, traceOut)
				}()
			} else {
				go DrainChannel(llmTextOut)
			}

			if err := e.streamLLM(ctx, session, messages, tools, llmConfig, llmTextOut, traceOut, 0, 0); err != nil {
				return err
			}

			if shouldStreamTTS && session.Graph.TTSConfig.OutputMode == "wav" {
				session.TTSWg.Wait()
				if len(session.TTSAudio) > 0 {
					if session.Variables == nil {
						session.Variables = make(domain.SessionVariables)
					}
					session.Variables["tts_audio"] = BuildWAV(session.TTSAudio, 16000, 1, 16)
					e.logger.Info("stored tts_audio WAV", zap.Int("pcm_bytes", len(session.TTSAudio)))
				}
			}

		case string(domain.NodeOutputVoice):
			llmIsUpstream := false
			if session.Graph.LLMNode.ID != "" {
				llmIsUpstream = e.isAncestor(session.Graph.Edges, session.Graph.LLMNode.ID, nodeID)
			}
			if llmIsUpstream {
				continue
			}
			// Non-LLM voice output (e.g. greeting): only play on greeting turn.
			// On subsequent turns the LLM pipeline handles responses.
			if userText != "" && session.Graph.LLMNode.ID != "" {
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
				ttsCtx, ttsCancel := context.WithCancel(ctx)
				session.BargeInCancel = ttsCancel
				e.streamTTSToClient(ttsCtx, session, text, audioOut, traceOut)
				ttsCancel()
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
			llmIsUpstream := false
			if session.Graph.LLMNode.ID != "" {
				llmIsUpstream = e.isAncestor(session.Graph.Edges, session.Graph.LLMNode.ID, nodeID)
			}
			if llmIsUpstream {
				continue
			}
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
			// Skip outputEnd when its upstream LLM didn't run (greeting turn)
			if userText == "" && session.Graph.LLMNode.ID != "" {
				if e.isAncestor(session.Graph.Edges, session.Graph.LLMNode.ID, nodeID) {
					continue
				}
			}
			// Wait for any in-flight TTS to finish before ending the session
			session.TTSWg.Wait()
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

func (e *graphExecutionEngine) ExecuteCampaignTask(ctx context.Context, graph *CompiledGraph, tenantID string, variables domain.SessionVariables, audioOut chan<- []byte) (string, error) {
	vars := make(domain.SessionVariables, len(variables))
	for k, v := range variables {
		vars[k] = v
	}

	traceOut := make(chan domain.OutTraceEvent, 50)
	textOut := make(chan domain.OutLLMToken, 100)

	session := &ExecutionSession{
		SessionID:       fmt.Sprintf("campaign-%d", time.Now().UnixNano()),
		TenantID:        tenantID,
		Graph:           graph,
		DatabaseService: e.dbSvc,
		Variables:       vars,
		TextOut:         textOut,
		MaxToolCalls:    5,
		CampaignMode:    true,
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
		SessionID:       fmt.Sprintf("campaign-%d", time.Now().UnixNano()),
		TenantID:        tenantID,
		Graph:           graph,
		DatabaseService: e.dbSvc,
		Variables:       vars,
		TextOut:         textOut,
		MaxToolCalls:    5,
		CampaignMode:    true,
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
			if pt.NodeID == sourceID {
				varName := pt.OutputVariable
				if varName == "" {
					varName = "template_" + pt.NodeID
				}
				if val, ok := session.Variables[varName].(string); ok && val != "" {
					outputs[varName] = val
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
		for _, pt := range session.Graph.PreTranslateNodes {
			if pt.NodeID == sourceID {
				varName := pt.OutputVariable
				if varName == "" {
					varName = "translated_text"
				}
				if val, ok := session.Variables[varName].(string); ok && val != "" {
					outputs[varName] = val
				}
			}
		}
		if session.Graph.LLMNode.ID != "" && sourceID == session.Graph.LLMNode.ID {
			if val, ok := session.Variables["llm_response"].(string); ok && val != "" {
				outputs["llm_response"] = val
			}
		}
		// TTS/STT are config-only nodes — traverse through them to find data-producing ancestors.
		if session.Graph.TTSNode.ID == sourceID || session.Graph.STTNode.ID == sourceID {
			for k, v := range e.getUpstreamOutputs(session, sourceID) {
				if _, exists := outputs[k]; !exists {
					outputs[k] = v
				}
			}
		}
	}
	return outputs
}

var languageNameToCode = map[string]string{
	"hindi": "hi", "bengali": "bn", "tamil": "ta", "telugu": "te",
	"kannada": "kn", "malayalam": "ml", "marathi": "mr", "gujarati": "gu",
	"punjabi": "pa", "assamese": "as", "odia": "or", "urdu": "ur",
	"nepali": "ne", "sinhala": "si", "sanskrit": "sa", "sindhi": "sd",
	"kashmiri": "ks", "dogri": "doi", "manipuri": "mni", "konkani": "kok",
	"maithili": "mai", "tibetan": "bo",
	"english": "en", "french": "fr", "german": "de", "spanish": "es",
	"portuguese": "pt", "italian": "it", "dutch": "nl", "russian": "ru",
	"japanese": "ja", "korean": "ko", "chinese": "zh", "arabic": "ar",
}

func targetLanguageToCode(lang string) string {
	if code, ok := languageNameToCode[strings.ToLower(lang)]; ok {
		return code
	}
	if len(lang) >= 2 && len(lang) <= 3 {
		return strings.ToLower(lang)
	}
	return lang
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
