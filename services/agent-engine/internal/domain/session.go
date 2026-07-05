package domain

import "time"

// SessionState represents the current runtime state of an active agent session.
// It's kept in memory/cache and persisted periodically for recovery.
//
// Example JSON:
//
//	{
//	  "session_id": "session_abc123",
//	  "agent_id": "agent_456",
//	  "version": 2,
//	  "tenant_id": "tenant_789",
//	  "user_id": "user_111",
//	  "status": "active",
//	  "started_at": "2026-07-05T10:30:00Z",
//	  "turn_count": 3,
//	  "variables": {
//	    "user_name": "Alice",
//	    "account_balance": 5000
//	  },
//	  "last_turn_at": "2026-07-05T10:31:30Z"
//	}
type SessionState struct {
	// SessionID is the unique identifier for this session.
	SessionID string `json:"session_id"`
	// AgentID is the agent handling this session.
	AgentID string `json:"agent_id"`
	// Version is the agent version being executed.
	Version int `json:"version"`
	// TenantID identifies the tenant that owns this session.
	TenantID string `json:"tenant_id"`
	// UserID is the authenticated user (if applicable).
	UserID string `json:"user_id"`
	// Status is the current session state (active, ended, etc.).
	Status SessionStatus `json:"status"`
	// StartedAt is the timestamp when the session was created.
	StartedAt time.Time `json:"started_at"`
	// TurnCount is the number of completed interactions.
	TurnCount int `json:"turn_count"`
	// Variables stores session-scoped data accessible to the execution graph.
	Variables SessionVariables `json:"variables"`
	// LastTurnAt is the timestamp of the most recent activity (nil if no turns yet).
	LastTurnAt *time.Time `json:"last_turn_at,omitempty"`
}

// SessionVariables is a map of variable names to values during a session.
// Values can be strings, numbers, booleans, or complex objects.
// Variables are accessible to nodes in the execution graph via references.
type SessionVariables map[string]interface{}

// ConversationTurn represents the internal runtime state of a single interaction turn.
// Used during active execution to track timing and intermediate results.
type ConversationTurn struct {
	// TurnNumber is the sequential turn number (1-indexed).
	TurnNumber int
	// UserText is the user's input.
	UserText string
	// AgentText is the agent's response.
	AgentText string
	// WasInterrupted indicates whether the agent was interrupted.
	WasInterrupted bool
	// InterruptedAt is the character position where interruption occurred.
	InterruptedAt int
	// ToolCalls is a list of external tools invoked during this turn.
	ToolCalls []TurnToolCall
	// STTStartedAt is when speech-to-text processing began.
	STTStartedAt time.Time
	// LLMFirstToken is when the LLM produced its first output token.
	LLMFirstToken time.Time
	// TTSFirstByte is when audio output became available.
	TTSFirstByte time.Time
	// CompletedAt is when the turn finished processing.
	CompletedAt time.Time
}

// ConversationMessage represents a message in the LLM conversation context.
// Used to build the chat history sent to the LLM for context.
//
// Example JSON (user message):
//
//	{
//	  "role": "user",
//	  "content": "Can I change my appointment?"
//	}
//
// Example JSON (assistant message with tool calls):
//
//	{
//	  "role": "assistant",
//	  "content": "I'll help you reschedule.",
//	  "tool_calls": [
//	    {
//	      "id": "call_123",
//	      "type": "function",
//	      "function": {
//	        "name": "reschedule_appointment",
//	        "arguments": "{\"date\": \"2026-07-10\"}"
//	      }
//	    }
//	  ]
//	}
type ConversationMessage struct {
	// Role is "user", "assistant", or "tool" depending on the message origin.
	Role string `json:"role"`
	// Content is the text message (empty for tool call results).
	Content string `json:"content"`
	// ToolCallID links tool results to the original tool call (for role="tool").
	ToolCallID string `json:"tool_call_id,omitempty"`
	// ToolCalls is a list of function calls made by the LLM (for role="assistant").
	ToolCalls []LLMToolCall `json:"tool_calls,omitempty"`
}

// LLMToolCall represents a function call made by the LLM.
// Matches the OpenAI API format for tool use.
//
// Example JSON:
//
//	{
//	  "id": "call_123",
//	  "type": "function",
//	  "function": {
//	    "name": "book_appointment",
//	    "arguments": "{\"date\": \"2026-07-10\", \"time\": \"14:00\"}"
//	  }
//	}
type LLMToolCall struct {
	// ID is a unique identifier for this tool call.
	ID string `json:"id"`
	// Type is always "function" (for extensibility in the future).
	Type string `json:"type"`
	// Function contains the function name and arguments.
	Function struct {
		// Name is the function/tool name to invoke.
		Name string `json:"name"`
		// Arguments is a JSON string containing the function parameters.
		Arguments string `json:"arguments"`
	} `json:"function"`
}
