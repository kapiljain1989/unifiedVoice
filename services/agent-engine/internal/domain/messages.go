package domain

type InboundMessage struct {
	Type string `json:"type"`
}

type ControlEndSession struct {
	Type string `json:"type"`
}

type ControlPauseAudio struct {
	Type string `json:"type"`
}

type ControlResumeAudio struct {
	Type string `json:"type"`
}

type ControlUpdateVars struct {
	Type      string                 `json:"type"`
	Variables map[string]interface{} `json:"variables"`
}

type OutSessionStarted struct {
	Type      string `json:"type"`
	SessionID string `json:"session_id"`
	AgentName string `json:"agent_name"`
	Version   int    `json:"version"`
}

type OutSessionRecovered struct {
	Type     string `json:"type"`
	LastTurn int    `json:"last_turn"`
}

type OutSessionExpired struct {
	Type string `json:"type"`
}

type OutPartialSTT struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type OutFinalSTT struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type OutLLMToken struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

type OutToolCallStart struct {
	Type     string `json:"type"`
	ToolName string `json:"tool_name"`
	CallID   string `json:"call_id"`
}

type OutToolCallEnd struct {
	Type       string `json:"type"`
	CallID     string `json:"call_id"`
	DurationMs int    `json:"duration_ms"`
	Status     string `json:"status"`
}

type OutTTSStart struct {
	Type string `json:"type"`
}

type OutTTSEnd struct {
	Type string `json:"type"`
}

type OutTTSStop struct {
	Type string `json:"type"`
}

type OutTraceEvent struct {
	Type       string `json:"type"`
	NodeID     string `json:"node_id"`
	NodeType   string `json:"node_type"`
	Event      string `json:"event"`
	DurationMs *int   `json:"duration_ms,omitempty"`
	Timestamp  int64  `json:"timestamp"`
}

type OutSessionEnd struct {
	Type       string `json:"type"`
	TurnCount  int    `json:"turn_count"`
	DurationMs int64  `json:"duration_ms"`
	EndReason  string `json:"end_reason"`
}

type OutError struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}
