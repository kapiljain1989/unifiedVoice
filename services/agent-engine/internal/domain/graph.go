package domain

type NodeType string

const (
	NodeVoiceTrigger       NodeType = "voiceTrigger"
	NodeSTT                NodeType = "stt"
	NodeLLMBrain           NodeType = "llmBrain"
	NodeTTS                NodeType = "tts"
	NodeRAGFlow            NodeType = "ragflow"
	NodeMCPTool            NodeType = "mcpTool"
	NodeConditional        NodeType = "conditional"
	NodeVariable           NodeType = "variable"
	NodeConversationMemory NodeType = "conversationMemory"
	NodeHumanHandoff       NodeType = "humanHandoff"
	NodeFunction           NodeType = "function"
	NodeDatabase           NodeType = "database"
	NodeWait               NodeType = "wait"
	NodeText               NodeType = "text"
	NodeSIPGateway         NodeType = "sipGateway"
	NodeDTMF               NodeType = "dtmf"
	NodeCallTransfer       NodeType = "callTransfer"
	NodeCallControl        NodeType = "callControl"
	NodeOutboundDial       NodeType = "outboundDial"
	NodeConference         NodeType = "conference"
	NodeTextTemplate       NodeType = "textTemplate"
	NodeOutputText         NodeType = "outputText"
	NodeOutputVoice        NodeType = "outputVoice"
	NodeOutputEnd          NodeType = "outputEnd"
	NodeStartTrigger       NodeType = "startTrigger"
)

type EdgeType string

const (
	EdgeAudio EdgeType = "audio"
	EdgeText  EdgeType = "text"
	EdgeTool  EdgeType = "tool"
)

type GraphDefinition struct {
	Nodes    []GraphNode `json:"nodes"`
	Edges    []GraphEdge `json:"edges"`
	Viewport Viewport    `json:"viewport"`
}

type Viewport struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Zoom float64 `json:"zoom"`
}

type GraphNode struct {
	ID       string        `json:"id"`
	Type     NodeType      `json:"type"`
	Position Position      `json:"position"`
	Data     GraphNodeData `json:"data"`
}

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type GraphNodeData struct {
	Label         string            `json:"label"`
	Config        interface{}       `json:"config"`
	OutputMapping map[string]string `json:"output_mapping,omitempty"`
}

type GraphEdge struct {
	ID           string   `json:"id"`
	Source       string   `json:"source"`
	Target       string   `json:"target"`
	SourceHandle *string  `json:"sourceHandle,omitempty"`
	TargetHandle *string  `json:"targetHandle,omitempty"`
	Type         EdgeType `json:"type"`
}

type VoiceTriggerConfig struct {
	Protocol string `json:"protocol"`
	Auth     string `json:"auth"`
}

type STTConfig struct {
	Provider       string  `json:"provider"`
	Model          string  `json:"model"`
	Language       string  `json:"language"`
	VADSensitivity float64 `json:"vad_sensitivity"`
	CredentialID   string  `json:"credential_id"`
}

type LLMBrainConfig struct {
	Provider           string            `json:"provider"`
	Model              string            `json:"model"`
	SystemPrompt       string            `json:"system_prompt"`
	Temperature        float64           `json:"temperature"`
	MaxTokens          int               `json:"max_tokens"`
	ToolsEnabled       bool              `json:"tools_enabled"`
	CredentialID       string            `json:"credential_id"`
	MCPPromptServer    string            `json:"mcp_prompt_server,omitempty"`
	MCPPromptName      string            `json:"mcp_prompt_name,omitempty"`
	MCPPromptArgs      map[string]string `json:"mcp_prompt_args,omitempty"`
}

type TTSConfig struct {
	Provider     string  `json:"provider"`
	Voice        string  `json:"voice"`
	Speed        float64 `json:"speed"`
	Format       string  `json:"format"`
	CredentialID string  `json:"credential_id"`
	OutputMode   string  `json:"output_mode"`
}

type RAGFlowConfig struct {
	CredentialID        string  `json:"credential_id"`
	DatasetID           string  `json:"dataset_id"`
	ChatID              string  `json:"chat_id,omitempty"`
	TopK                int     `json:"top_k"`
	SimilarityThreshold float64 `json:"similarity_threshold"`
	Reranking           bool    `json:"reranking"`
	FetchMode           string  `json:"fetch_mode,omitempty"`
}

type MCPToolConfig struct {
	CredentialID   string   `json:"credential_id"`
	SelectedTools  []string `json:"selected_tools"`
	TimeoutS       int      `json:"timeout_s"`
	MaxResultBytes int      `json:"max_result_bytes"`
}

type ConditionalConfig struct {
	Conditions []ConditionBranch `json:"conditions"`
}

type ConditionBranch struct {
	ID           string `json:"id"`
	Expression   string `json:"expression"`
	TargetHandle string `json:"target_handle"`
}

type VariableConfig struct {
	Action   string `json:"action"`
	VarName  string `json:"var_name"`
	VarValue string `json:"var_value,omitempty"`
}

type ConversationMemoryConfig struct {
	Strategy  string `json:"strategy"`
	MaxTokens int    `json:"max_tokens"`
}

type HumanHandoffConfig struct {
	TransferProtocol   string `json:"transfer_protocol"`
	AgentQueue         string `json:"agent_queue"`
	ContextPassthrough bool   `json:"context_passthrough"`
}

type FunctionConfig struct {
	FunctionBody string `json:"function_body"`
	TimeoutMs    int    `json:"timeout_ms"`
}

type DatabaseConfig struct {
	CredentialID string            `json:"credential_id"`
	Mode         string            `json:"mode"`
	SavedQueryID string            `json:"saved_query_id,omitempty"`
	Params       map[string]string `json:"params,omitempty"`
}

type WaitConfig struct {
	Duration float64 `json:"duration"`
	Unit     string  `json:"unit"`
}

type TextConfig struct {
	Message string `json:"message"`
}

type TextTemplateConfig struct {
	Template       string `json:"template"`
	OutputVariable string `json:"output_variable"`
}

type OutputTextConfig struct {
	SourceVariable string `json:"source_variable"`
}

type OutputVoiceConfig struct {
	SourceVariable string `json:"source_variable"`
}

type OutputEndConfig struct {
	Message string `json:"message,omitempty"`
}

type SIPGatewayConfig struct {
	CredentialID    string `json:"credential_id"`
	PhoneNumber     string `json:"phone_number"`
	WelcomeMessage  string `json:"welcome_message,omitempty"`
	MaxCallDuration int    `json:"max_call_duration_s,omitempty"`
	RecordCalls     bool   `json:"record_calls"`
	CallerIDMode    string `json:"caller_id_mode,omitempty"`
}

type DTMFConfig struct {
	MaxDigits    int    `json:"max_digits"`
	Timeout      int    `json:"timeout_s"`
	FinishOnKey  string `json:"finish_on_key,omitempty"`
	Prompt       string `json:"prompt,omitempty"`
	VariableName string `json:"variable_name"`
}

type CallTransferConfig struct {
	CredentialID string `json:"credential_id"`
	Mode         string `json:"mode"`
	Target       string `json:"target,omitempty"`
	CallerID     string `json:"caller_id,omitempty"`
	RingTimeout  int    `json:"ring_timeout_s,omitempty"`
	Announcement string `json:"announcement,omitempty"`
}

type CallControlConfig struct {
	Action    string `json:"action"`
	HoldMusic string `json:"hold_music_url,omitempty"`
}

type OutboundDialConfig struct {
	TrunkID             string `json:"trunk_id"`
	CallerID            string `json:"caller_id"`
	PhoneNumber         string `json:"phone_number"`
	PhoneNumberVariable string `json:"phone_number_variable"`
	VoiceSource         string `json:"voice_source,omitempty"`
	DialTimeout         int    `json:"dial_timeout_s,omitempty"`
	RecordDir           string `json:"record_dir,omitempty"`
}

type ConferenceConfig struct {
	CredentialID    string `json:"credential_id"`
	MaxParticipants int    `json:"max_participants,omitempty"`
	MuteOnJoin      bool   `json:"mute_on_join"`
	RecordConf      bool   `json:"record_conference"`
}

type SIPRecConfig struct {
	Enabled       bool   `json:"enabled"`
	StoragePath   string `json:"storage_path,omitempty"`
	MetadataMode  string `json:"metadata_mode,omitempty"`
	RetentionDays int    `json:"retention_days,omitempty"`
}

type ValidationError struct {
	NodeID  string `json:"node_id"`
	Message string `json:"message"`
}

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

	hasSTT, hasLLM, hasTTS, hasOutput := false, false, false, false
	for _, n := range g.Nodes {
		switch n.Type {
		case NodeSTT:
			hasSTT = true
		case NodeLLMBrain:
			hasLLM = true
		case NodeTTS:
			hasTTS = true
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
		if !hasTTS {
			errs = append(errs, ValidationError{NodeID: "", Message: "graph must have at least one TTS node"})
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
