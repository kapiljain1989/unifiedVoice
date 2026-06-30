package provider

import "context"

// --- STT Streaming Provider ---

type STTStreamHandle interface {
	ID() string
}

type STTPartialResult struct {
	Text       string
	Confidence float64
}

type STTFinalResult struct {
	Text       string
	Confidence float64
	DurationMs int64
}

type STTStreamingProvider interface {
	StartStream(ctx context.Context, language string, sampleRate int) (STTStreamHandle, error)
	SendAudio(ctx context.Context, handle STTStreamHandle, chunk []byte) (*STTPartialResult, *STTFinalResult, error)
	EndStream(ctx context.Context, handle STTStreamHandle) (*STTFinalResult, error)
	Close(handle STTStreamHandle) error
}

// --- LLM Streaming Provider ---

type LLMChunkType int

const (
	LLMChunkTextDelta LLMChunkType = iota
	LLMChunkToolCallDelta
	LLMChunkDone
	LLMChunkError
)

type LLMChunk struct {
	Type                LLMChunkType
	Text                string
	ToolCallID          string
	ToolCallName        string
	ToolCallArgFragment string
	Error               error
	Usage               *LLMUsage
}

type LLMUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type LLMMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []LLMToolCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
}

type LLMToolCall struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Function LLMFunctionCall `json:"function"`
}

type LLMFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type LLMStreamingProvider interface {
	StreamCompletion(ctx context.Context, messages []LLMMessage, tools []LLMToolDefinition, config LLMConfig) (<-chan LLMChunk, error)
}

type LLMConfig struct {
	Model       string
	Temperature float64
	MaxTokens   int
}

type LLMToolDefinition struct {
	Type     string         `json:"type"`
	Function LLMFunctionDef `json:"function"`
}

type LLMFunctionDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

// --- TTS Streaming Provider ---

type TTSStreamingProvider interface {
	Synthesize(ctx context.Context, text string, config TTSConfig) (<-chan []byte, error)
}

type TTSConfig struct {
	Voice      string
	Speed      float64
	Format     string
	SampleRate int
}
