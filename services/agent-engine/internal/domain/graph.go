package domain

// NodeType represents the type of a node in the agent's execution graph.
// It determines the node's behavior and configuration schema.
type NodeType string

const (
	// NodeVoiceTrigger initiates the agent when audio input is detected.
	NodeVoiceTrigger NodeType = "voiceTrigger"
	// NodeSTT converts audio to text using a speech-to-text provider.
	NodeSTT NodeType = "stt"
	// NodeLLMBrain processes conversation using a large language model.
	NodeLLMBrain NodeType = "llmBrain"
	// NodeTTS converts text to audio using a text-to-speech provider.
	NodeTTS NodeType = "tts"
	// NodeRAGFlow retrieves context from a RAGFlow knowledge base.
	NodeRAGFlow NodeType = "ragflow"
	// NodeMCPTool calls external tools via Model Context Protocol.
	NodeMCPTool NodeType = "mcpTool"
	// NodeConditional routes execution based on conditional logic.
	NodeConditional NodeType = "conditional"
	// NodeVariable creates or updates session variables.
	NodeVariable NodeType = "variable"
	// NodeConversationMemory manages conversation history and summarization.
	NodeConversationMemory NodeType = "conversationMemory"
	// NodeHumanHandoff transfers control to a human agent.
	NodeHumanHandoff NodeType = "humanHandoff"
	// NodeFunction executes custom JavaScript or Go functions.
	NodeFunction NodeType = "function"
	// NodeDatabase queries or updates data in a connected database.
	NodeDatabase NodeType = "database"
	// NodeWait pauses execution for a specified duration.
	NodeWait NodeType = "wait"
	// NodeText emits a static text message.
	NodeText NodeType = "text"
	// NodeSIPGateway initiates or receives SIP calls.
	NodeSIPGateway NodeType = "sipGateway"
	// NodeDTMF collects DTMF (touch-tone) input from the caller.
	NodeDTMF NodeType = "dtmf"
	// NodeCallTransfer transfers the call to another destination.
	NodeCallTransfer NodeType = "callTransfer"
	// NodeCallControl performs call control actions (hold, resume, etc.).
	NodeCallControl NodeType = "callControl"
	// NodeOutboundDial initiates an outbound call to a phone number.
	NodeOutboundDial NodeType = "outboundDial"
	// NodeConference joins or creates a conference call.
	NodeConference NodeType = "conference"
	// NodeDTMFSurvey collects a post-call satisfaction rating (1-5) via DTMF.
	NodeDTMFSurvey NodeType = "dtmfSurvey"
	// NodeTranslate translates text between languages using an LLM provider.
	NodeTranslate NodeType = "translate"
	// NodeTextTemplate generates text using a template engine.
	NodeTextTemplate NodeType = "textTemplate"
	// NodeOutputText outputs text to the transcript.
	NodeOutputText NodeType = "outputText"
	// NodeOutputVoice outputs audio generated from text.
	NodeOutputVoice NodeType = "outputVoice"
	// NodeOutputEnd signals the end of the conversation.
	NodeOutputEnd NodeType = "outputEnd"
	// NodeStartTrigger is a start node for manual or HTTP-triggered execution.
	NodeStartTrigger NodeType = "startTrigger"
)

// EdgeType represents the type of connection between nodes in the execution graph.
// It determines how data flows and how the execution order is determined.
type EdgeType string

const (
	// EdgeAudio indicates the edge carries audio data between nodes.
	EdgeAudio EdgeType = "audio"
	// EdgeText indicates the edge carries text data between nodes.
	EdgeText EdgeType = "text"
	// EdgeTool indicates the edge carries tool call results or invocations.
	EdgeTool EdgeType = "tool"
)

// GraphDefinition represents the complete visual definition of an agent's execution flow.
// It contains nodes (operations), edges (connections), and viewport state for rendering.
//
// Example JSON:
//
//	{
//	  "nodes": [
//	    {"id": "start", "type": "startTrigger", "position": {"x": 0, "y": 0}, "data": {...}},
//	    {"id": "stt", "type": "stt", "position": {"x": 100, "y": 100}, "data": {...}}
//	  ],
//	  "edges": [
//	    {"id": "e1", "source": "start", "target": "stt", "type": "audio"}
//	  ],
//	  "viewport": {"x": 0, "y": 0, "zoom": 1.0}
//	}
type GraphDefinition struct {
	// Nodes is the list of nodes in the graph.
	Nodes []GraphNode `json:"nodes"`
	// Edges is the list of connections between nodes.
	Edges []GraphEdge `json:"edges"`
	// Viewport contains the current pan and zoom state for the canvas.
	Viewport Viewport `json:"viewport"`
}

// Viewport represents the visual state of the agent canvas.
// It stores pan (X, Y) and zoom level for rendering the graph in the UI.
//
// Example JSON:
//
//	{"x": 100, "y": 200, "zoom": 1.5}
type Viewport struct {
	// X is the horizontal pan offset in canvas units.
	X float64 `json:"x"`
	// Y is the vertical pan offset in canvas units.
	Y float64 `json:"y"`
	// Zoom is the magnification factor (1.0 = 100%).
	Zoom float64 `json:"zoom"`
}

// GraphNode represents a single node in the agent's execution graph.
// Each node has a unique ID, type, position for rendering, and configuration data.
//
// Example JSON:
//
//	{
//	  "id": "llm_1",
//	  "type": "llmBrain",
//	  "position": {"x": 200, "y": 100},
//	  "data": {
//	    "label": "Claude LLM",
//	    "config": {"provider": "anthropic", "model": "claude-opus"}
//	  }
//	}
type GraphNode struct {
	// ID is the unique identifier for this node within the graph.
	ID string `json:"id"`
	// Type specifies the node's behavior and configuration schema.
	Type NodeType `json:"type"`
	// Position defines where the node is rendered on the canvas.
	Position Position `json:"position"`
	// Data contains the node's configuration and label.
	Data GraphNodeData `json:"data"`
}

// Position represents a coordinate in canvas space (in pixels or logical units).
//
// Example JSON:
//
//	{"x": 150, "y": 250}
type Position struct {
	// X is the horizontal coordinate.
	X float64 `json:"x"`
	// Y is the vertical coordinate.
	Y float64 `json:"y"`
}

// GraphNodeData contains the configuration and metadata for a node.
// The Config field is an interface{} that deserializes to a type-specific struct
// (e.g., STTConfig, LLMBrainConfig) based on the node's Type.
//
// Example JSON:
//
//	{
//	  "label": "Claude 3.5 Sonnet",
//	  "config": {
//	    "provider": "anthropic",
//	    "model": "claude-3-5-sonnet",
//	    "temperature": 0.7,
//	    "system_prompt": "You are helpful"
//	  },
//	  "output_mapping": {"text": "user_query"}
//	}
type GraphNodeData struct {
	// Label is a human-readable name for the node displayed in the UI.
	Label string `json:"label"`
	// Config contains the node-type-specific configuration (deserialized based on node type).
	Config interface{} `json:"config"`
	// OutputMapping maps node outputs to session variable names.
	OutputMapping map[string]string `json:"output_mapping,omitempty"`
}

// GraphEdge represents a connection between two nodes in the execution graph.
// Handles define specific output/input ports on nodes for multi-output scenarios.
//
// Example JSON:
//
//	{
//	  "id": "e1",
//	  "source": "conditional_1",
//	  "target": "tts_1",
//	  "sourceHandle": "approved",
//	  "targetHandle": "input",
//	  "type": "text"
//	}
type GraphEdge struct {
	// ID is the unique identifier for this edge.
	ID string `json:"id"`
	// Source is the ID of the source node.
	Source string `json:"source"`
	// Target is the ID of the target node.
	Target string `json:"target"`
	// SourceHandle identifies a specific output port on the source node (optional).
	SourceHandle *string `json:"sourceHandle,omitempty"`
	// TargetHandle identifies a specific input port on the target node (optional).
	TargetHandle *string `json:"targetHandle,omitempty"`
	// Type indicates the kind of data flowing through this edge.
	Type EdgeType `json:"type"`
}

// VoiceTriggerConfig configures the voice trigger node.
// It specifies the protocol and authentication method for accepting voice input.
type VoiceTriggerConfig struct {
	// Protocol is the communication protocol (e.g., "sip", "websocket").
	Protocol string `json:"protocol"`
	// Auth specifies the authentication method (e.g., "jwt", "none").
	Auth string `json:"auth"`
}

// STTConfig configures the speech-to-text node.
// It specifies the STT provider, model, and VAD parameters.
type STTConfig struct {
	// Provider is the STT service provider (e.g., "openai", "google", "deepgram").
	Provider string `json:"provider"`
	// Model is the specific model to use (e.g., "whisper-1").
	Model string `json:"model"`
	// Language is the language code (e.g., "en", "es") for the input audio.
	Language string `json:"language"`
	// VADSensitivity controls voice activity detection sensitivity (0.0 to 1.0).
	VADSensitivity float64 `json:"vad_sensitivity"`
	// CredentialID references the stored credentials for the STT provider.
	CredentialID string `json:"credential_id"`
	EnableCorrection bool `json:"enable_correction,omitempty"`
}

// LLMBrainConfig configures the LLM brain node.
// It defines the LLM provider, model, prompting strategy, and tool integration.
type LLMBrainConfig struct {
	// Provider is the LLM provider (e.g., "anthropic", "openai", "together").
	Provider string `json:"provider"`
	// Model is the specific model to use (e.g., "claude-3-5-sonnet-20241022").
	Model string `json:"model"`
	// SystemPrompt is the system message that guides the LLM's behavior.
	SystemPrompt string `json:"system_prompt"`
	// Temperature controls response randomness (0.0 = deterministic, 1.0 = creative).
	Temperature float64 `json:"temperature"`
	// MaxTokens limits the maximum output length.
	MaxTokens int `json:"max_tokens"`
	// ToolsEnabled indicates whether the LLM can call external tools.
	ToolsEnabled bool `json:"tools_enabled"`
	// CredentialID references the stored credentials for the LLM provider.
	CredentialID string `json:"credential_id"`
	// MCPPromptServer is the MCP server URL for dynamic prompts (optional).
	MCPPromptServer string `json:"mcp_prompt_server,omitempty"`
	// MCPPromptName is the name of the MCP prompt resource (optional).
	MCPPromptName string `json:"mcp_prompt_name,omitempty"`
	// MCPPromptArgs are arguments passed to the MCP prompt (optional).
	MCPPromptArgs map[string]string `json:"mcp_prompt_args,omitempty"`
	// EnablePrefetch enables speculative LLM prefetching on partial STT results.
	EnablePrefetch bool `json:"enable_prefetch,omitempty"`
}

// TTSConfig configures the text-to-speech node.
// It specifies the TTS provider, voice, and audio output parameters.
type TTSConfig struct {
	// Provider is the TTS service provider (e.g., "openai", "google", "elevenlabs").
	Provider string `json:"provider"`
	// Voice is the voice identifier or name (e.g., "nova", "alloy").
	Voice string `json:"voice"`
	// Speed controls the playback speed (e.g., 1.0 = normal, 0.8 = slower).
	Speed float64 `json:"speed"`
	// Format is the audio output format (e.g., "mp3", "wav", "pcm").
	Format string `json:"format"`
	// CredentialID references the stored credentials for the TTS provider.
	CredentialID string `json:"credential_id"`
	// OutputMode specifies how audio is delivered (e.g., "streaming", "buffered").
	OutputMode string `json:"output_mode"`
	// Language is the language code for TTS provider routing (e.g., "hi", "en").
	Language string `json:"language"`
}

// RAGFlowConfig configures the RAGFlow retrieval node.
// It specifies the knowledge base dataset and retrieval parameters.
type RAGFlowConfig struct {
	// CredentialID references the stored RAGFlow API credentials.
	CredentialID string `json:"credential_id"`
	// DatasetID is the ID of the RAGFlow knowledge base dataset.
	DatasetID string `json:"dataset_id"`
	// ChatID is the conversation ID for multi-turn interactions (optional).
	ChatID string `json:"chat_id,omitempty"`
	// TopK is the number of top results to retrieve.
	TopK int `json:"top_k"`
	// SimilarityThreshold filters results by minimum similarity score.
	SimilarityThreshold float64 `json:"similarity_threshold"`
	// RerankID is the reranking model ID (empty = no reranking).
	RerankID string `json:"rerank_id,omitempty"`
	// FetchMode specifies the retrieval strategy (e.g., "dense", "hybrid").
	FetchMode string `json:"fetch_mode,omitempty"`
}

// MCPToolConfig configures the MCP tool node.
// It specifies which tools are available and execution constraints.
type MCPToolConfig struct {
	// CredentialID references the stored MCP server credentials.
	CredentialID string `json:"credential_id"`
	// SelectedTools is a list of tool names available to the agent.
	SelectedTools []string `json:"selected_tools"`
	// TimeoutS is the execution timeout in seconds for tool calls.
	TimeoutS int `json:"timeout_s"`
	// MaxResultBytes limits the maximum size of tool output results.
	MaxResultBytes int `json:"max_result_bytes"`
}

// ConditionalConfig configures the conditional branching node.
// It defines multiple branches with conditions and target handles.
type ConditionalConfig struct {
	// Conditions is a list of condition branches to evaluate.
	Conditions []ConditionBranch `json:"conditions"`
}

// ConditionBranch represents a single conditional branch in a conditional node.
type ConditionBranch struct {
	// ID is the unique identifier for this branch.
	ID string `json:"id"`
	// Expression is the condition expression to evaluate (e.g., "user_input == 'yes'").
	Expression string `json:"expression"`
	// TargetHandle identifies the output port to use when this condition is true.
	TargetHandle string `json:"target_handle"`
}

// VariableConfig configures the variable manipulation node.
// It specifies the action (set, increment, etc.) and the variable to modify.
type VariableConfig struct {
	// Action specifies the operation (e.g., "set", "increment", "append").
	Action string `json:"action"`
	// VarName is the name of the variable to modify.
	VarName string `json:"var_name"`
	// VarValue is the value to set (used for "set" action).
	VarValue string `json:"var_value,omitempty"`
}

// ConversationMemoryConfig configures the conversation memory node.
// It manages conversation history and summarization for context management.
type ConversationMemoryConfig struct {
	// Strategy determines how history is managed (e.g., "sliding_window", "summarize").
	Strategy string `json:"strategy"`
	// MaxTokens limits the maximum tokens to keep in conversation history.
	MaxTokens int `json:"max_tokens"`
}

// HumanHandoffConfig configures the human handoff node.
// It specifies how the conversation is transferred to a human agent.
type HumanHandoffConfig struct {
	// TransferProtocol specifies the handoff mechanism (e.g., "sip", "webhook", "queue").
	TransferProtocol string `json:"transfer_protocol"`
	// AgentQueue is the queue or destination for the handoff.
	AgentQueue string `json:"agent_queue"`
	// ContextPassthrough indicates whether conversation context is sent to the human agent.
	ContextPassthrough bool `json:"context_passthrough"`
}

// FunctionConfig configures the function execution node.
// It allows custom logic through JavaScript or Go functions.
type FunctionConfig struct {
	// FunctionBody contains the function code to execute.
	FunctionBody string `json:"function_body"`
	// TimeoutMs is the maximum execution time in milliseconds.
	TimeoutMs int `json:"timeout_ms"`
}

// DatabaseConfig configures the database query node.
// It specifies the database connection and query to execute.
type DatabaseConfig struct {
	// CredentialID references the stored database credentials.
	CredentialID string `json:"credential_id"`
	// Mode indicates the operation type (e.g., "select", "insert", "update").
	Mode string `json:"mode"`
	// SavedQueryID references a pre-saved query template (optional).
	SavedQueryID string `json:"saved_query_id,omitempty"`
	// Params contains query parameter substitutions.
	Params map[string]string `json:"params,omitempty"`
}

// WaitConfig configures the wait/delay node.
// It pauses execution for a specified duration.
type WaitConfig struct {
	// Duration is the length of the wait period.
	Duration float64 `json:"duration"`
	// Unit is the time unit (e.g., "seconds", "minutes", "hours").
	Unit string `json:"unit"`
}

// TextConfig configures the text emission node.
// It outputs a static message.
type TextConfig struct {
	// Message is the static text to emit.
	Message string `json:"message"`
}

// TextTemplateConfig configures the text template node.
// It generates text by substituting variables into a template.
type TextTemplateConfig struct {
	// Template is the template string with variable placeholders (e.g., "Hello {{name}}").
	Template string `json:"template"`
	// OutputVariable is the session variable where the generated text is stored.
	OutputVariable string `json:"output_variable"`
}

// TranslateConfig configures the translate node.
// It translates text from one language to another using an LLM provider.
type TranslateConfig struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	SourceLanguage string `json:"source_language"`
	TargetLanguage string `json:"target_language"`
	InputVariable  string `json:"input_variable"`
	OutputVariable string `json:"output_variable"`
	CredentialID   string `json:"credential_id"`
}

// OutputTextConfig configures the text output node.
// It outputs text to the transcript from a session variable.
type OutputTextConfig struct {
	// SourceVariable is the session variable containing the text to output.
	SourceVariable string `json:"source_variable"`
}

// OutputVoiceConfig configures the voice output node.
// It converts text to speech and outputs the audio from a session variable.
type OutputVoiceConfig struct {
	// SourceVariable is the session variable containing the text to convert to speech.
	SourceVariable string `json:"source_variable"`
}

// OutputEndConfig configures the session end node.
// It terminates the conversation with an optional closing message.
type OutputEndConfig struct {
	// Message is an optional closing message to send before ending.
	Message string `json:"message,omitempty"`
}

// SIPGatewayConfig configures the SIP gateway node.
// It enables the agent to handle inbound and outbound SIP calls.
type SIPGatewayConfig struct {
	// CredentialID references the stored SIP server credentials.
	CredentialID string `json:"credential_id"`
	// PhoneNumber is the SIP phone number or URI for incoming calls.
	PhoneNumber string `json:"phone_number"`
	// WelcomeMessage is an optional greeting to play when a call connects.
	WelcomeMessage string `json:"welcome_message,omitempty"`
	// MaxCallDuration limits the maximum call duration in seconds.
	MaxCallDuration int `json:"max_call_duration_s,omitempty"`
	// RecordCalls indicates whether to record calls.
	RecordCalls bool `json:"record_calls"`
	// CallerIDMode specifies caller ID handling (e.g., "preserve", "replace").
	CallerIDMode string `json:"caller_id_mode,omitempty"`
}

// DTMFConfig configures the DTMF input collection node.
// It collects phone keypad input from the caller.
type DTMFConfig struct {
	// MaxDigits is the maximum number of digits to collect.
	MaxDigits int `json:"max_digits"`
	// Timeout is the maximum wait time in seconds for input.
	Timeout int `json:"timeout_s"`
	// FinishOnKey is an optional key that ends input collection (e.g., "#").
	FinishOnKey string `json:"finish_on_key,omitempty"`
	// Prompt is an optional prompt to play before collecting input.
	Prompt string `json:"prompt,omitempty"`
	// VariableName is the session variable where collected digits are stored.
	VariableName string `json:"variable_name"`
}

// DTMFSurveyConfig configures the post-call satisfaction survey node.
// It collects a single-digit rating (1-5) via DTMF and stores it as session feedback.
type DTMFSurveyConfig struct {
	// Prompt is the message played to the caller before collecting the rating.
	Prompt string `json:"prompt"`
	// TimeoutS is the maximum wait time in seconds for the caller to respond.
	TimeoutS int `json:"timeout_s"`
	// MinRating is the minimum accepted rating value (default 1).
	MinRating int `json:"min_rating"`
	// MaxRating is the maximum accepted rating value (default 5).
	MaxRating int `json:"max_rating"`
}

// CallTransferConfig configures the call transfer node.
// It transfers the current call to another SIP destination.
type CallTransferConfig struct {
	// CredentialID references the stored SIP credentials for the transfer.
	CredentialID string `json:"credential_id"`
	// Mode specifies the transfer method (e.g., "blind", "attended").
	Mode string `json:"mode"`
	// Target is the SIP URI or phone number to transfer to.
	Target string `json:"target,omitempty"`
	// CallerID is the caller ID to present during the transfer.
	CallerID string `json:"caller_id,omitempty"`
	// RingTimeout is the maximum ring time before giving up.
	RingTimeout int `json:"ring_timeout_s,omitempty"`
	// Announcement is an optional message to play before transferring.
	Announcement string `json:"announcement,omitempty"`
}

// CallControlConfig configures the call control node.
// It performs call management actions like hold, resume, or disconnect.
type CallControlConfig struct {
	// Action is the call control operation (e.g., "hold", "resume", "mute", "hangup").
	Action string `json:"action"`
	// HoldMusic is a URL to audio to play while the call is on hold.
	HoldMusic string `json:"hold_music_url,omitempty"`
}

// OutboundDialConfig configures the outbound dial node.
// It initiates outbound calls to phone numbers via a SIP trunk.
type OutboundDialConfig struct {
	// TrunkID references the SIP trunk to use for dialing.
	TrunkID string `json:"trunk_id"`
	// CallerID is the caller ID to present on the outbound call.
	CallerID string `json:"caller_id"`
	// PhoneNumber is a static phone number to dial (used if PhoneNumberVariable is empty).
	PhoneNumber string `json:"phone_number"`
	// PhoneNumberVariable is a session variable containing the number to dial.
	PhoneNumberVariable string `json:"phone_number_variable"`
	// VoiceSource specifies the voice for the outbound agent (e.g., "agent", "system").
	VoiceSource string `json:"voice_source,omitempty"`
	// DialTimeout is the maximum time to wait for call answer in seconds.
	DialTimeout int `json:"dial_timeout_s,omitempty"`
	// RecordDir specifies a directory to save call recordings.
	RecordDir string `json:"record_dir,omitempty"`
}

// ConferenceConfig configures the conference node.
// It creates or joins a conference call with multiple participants.
type ConferenceConfig struct {
	// CredentialID references the stored conference service credentials.
	CredentialID string `json:"credential_id"`
	// MaxParticipants limits the number of simultaneous participants.
	MaxParticipants int `json:"max_participants,omitempty"`
	// MuteOnJoin indicates whether participants are muted when joining.
	MuteOnJoin bool `json:"mute_on_join"`
	// RecordConf indicates whether the conference is recorded.
	RecordConf bool `json:"record_conference"`
}

// SIPRecConfig configures SIP call recording parameters.
// It specifies how calls are recorded and retained.
type SIPRecConfig struct {
	// Enabled indicates whether recording is active.
	Enabled bool `json:"enabled"`
	// StoragePath is the path where recordings are stored.
	StoragePath string `json:"storage_path,omitempty"`
	// MetadataMode specifies how metadata is recorded (e.g., "full", "minimal").
	MetadataMode string `json:"metadata_mode,omitempty"`
	// RetentionDays is the number of days to retain recordings.
	RetentionDays int `json:"retention_days,omitempty"`
}

// ValidationError represents a validation failure in the graph definition.
type ValidationError struct {
	// NodeID is the ID of the node with the error (empty string for graph-level errors).
	NodeID string `json:"node_id"`
	// Message is a human-readable description of the validation error.
	Message string `json:"message"`
}

// Validate checks the GraphDefinition for structural and logical errors.
// It validates:
//   - Exactly one trigger node (Voice Trigger, SIP Gateway, Text, or Start Trigger)
//   - At least one STT and one LLM Brain node (unless output nodes are present)
//   - All edges reference existing nodes
//   - Graph does not exceed 50 nodes
//
// Returns a slice of ValidationError entries. An empty slice indicates a valid graph.
//
// Example:
//
//	graphDef := &GraphDefinition{Nodes: [...], Edges: [...]}
//	errors := graphDef.Validate()
//	if len(errors) > 0 {
//		for _, err := range errors {
//			log.Printf("Node %s: %s", err.NodeID, err.Message)
//		}
//	}
func (g *GraphDefinition) Validate() []ValidationError {
	var errs []ValidationError

	triggerCount := 0
	for _, n := range g.Nodes {
		if n.Type == NodeVoiceTrigger || n.Type == NodeSIPGateway || n.Type == NodeText || n.Type == NodeStartTrigger {
			triggerCount++
		}
	}
	if triggerCount == 0 {
		errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one trigger node (Start, Voice Trigger, SIP Gateway, or Text)"})
	}
	if triggerCount > 1 {
		errs = append(errs, ValidationError{NodeID: "", Message: "graph must have exactly one trigger node"})
	}

	hasSTT, hasLLM, hasOutput := false, false, false
	for _, n := range g.Nodes {
		switch n.Type {
		case NodeSTT:
			hasSTT = true
		case NodeLLMBrain:
			hasLLM = true
		case NodeOutputText, NodeOutputVoice, NodeOutputEnd:
			hasOutput = true
		}
	}
	if !hasOutput {
		if !hasSTT {
			errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one STT node"})
		}
		if !hasLLM {
			errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one LLM Brain node"})
		}
	}

	nodeSet := make(map[string]bool, len(g.Nodes))
	for _, n := range g.Nodes {
		nodeSet[n.ID] = true
	}
	for _, e := range g.Edges {
		if !nodeSet[e.Source] {
			errs = append(errs, ValidationError{NodeID: e.Source, Message: "edge references nonexistent source node"})
		}
		if !nodeSet[e.Target] {
			errs = append(errs, ValidationError{NodeID: e.Target, Message: "edge references nonexistent target node"})
		}
	}

	if len(g.Nodes) > 50 {
		errs = append(errs, ValidationError{NodeID: "", Message: "graph exceeds maximum of 50 nodes"})
	}

	return errs
}
