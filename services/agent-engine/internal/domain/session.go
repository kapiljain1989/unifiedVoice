package domain

import "time"

type SessionState struct {
	SessionID  string           `json:"session_id"`
	AgentID    string           `json:"agent_id"`
	Version    int              `json:"version"`
	TenantID   string           `json:"tenant_id"`
	UserID     string           `json:"user_id"`
	Status     SessionStatus    `json:"status"`
	StartedAt  time.Time        `json:"started_at"`
	TurnCount  int              `json:"turn_count"`
	Variables  SessionVariables `json:"variables"`
	LastTurnAt *time.Time       `json:"last_turn_at,omitempty"`
}

type SessionVariables map[string]interface{}

type ConversationTurn struct {
	TurnNumber     int
	UserText       string
	AgentText      string
	WasInterrupted bool
	InterruptedAt  int
	ToolCalls      []TurnToolCall
	STTStartedAt   time.Time
	LLMFirstToken  time.Time
	TTSFirstByte   time.Time
	CompletedAt    time.Time
}

type ConversationMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
	ToolCalls  []LLMToolCall `json:"tool_calls,omitempty"`
}

type LLMToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}
