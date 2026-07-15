// Package provider defines interfaces and implementations for LLM, STT, TTS, and telephony providers.
// It supports streaming-first architecture for real-time voice agent interactions.
//
// Providers:
//   - LLMStreamingProvider: OpenAI-compatible and Google Vertex AI Claude
//   - STTStreamingProvider: OpenAI Whisper (local or cloud)
//   - TTSStreamingProvider: OpenAI TTS and Piper local TTS
//   - TelephonyProvider: Asterisk ARI and Twilio SIP
package provider

import "context"

// --- STT Streaming Provider ---

// STTStreamHandle represents an active speech-to-text streaming session.
// Implementations provide unique IDs for stream identification.
type STTStreamHandle interface {
	// ID returns the unique identifier for this STT stream.
	ID() string
}

// STTPartialResult represents a partial speech-to-text result streamed during active speech detection.
// This is sent to the caller as speech is being recognized but before final confirmation.
type STTPartialResult struct {
	Text       string  // Recognized text fragment
	Confidence float64 // Confidence score (0.0-1.0)
}

// STTFinalResult represents a finalized speech-to-text result after silence is detected or stream ends.
// This includes the complete transcribed text and duration of the audio processed.
type STTFinalResult struct {
	Text       string // Final transcribed text
	Confidence float64 // Confidence score (0.0-1.0)
	DurationMs int64  // Duration of audio in milliseconds
}

// STTBatchProvider is the simple interface for single-shot transcription.
// Used by the internal /stt/transcribe endpoint where audio is already
// pre-chunked by the caller. Accepts WAV audio data and returns text.
type STTBatchProvider interface {
	Transcribe(ctx context.Context, wavData []byte, language string) (*STTBatchResult, error)
}

// STTBatchResult contains the result of a batch transcription request.
type STTBatchResult struct {
	Text       string              `json:"text"`
	Language   string              `json:"language"`
	Confidence float64             `json:"confidence"`
	DurationMs int64               `json:"duration_ms"`
	Segments   []STTSegment        `json:"segments,omitempty"`
}

// STTSegment represents a transcription segment with timing information.
type STTSegment struct {
	Text       string     `json:"text"`
	StartMs    int64      `json:"start_ms"`
	EndMs      int64      `json:"end_ms"`
	Confidence float64    `json:"confidence"`
	Language   string     `json:"language,omitempty"`
	Words      []STTWord  `json:"words,omitempty"`
}

// STTWord represents a word with timing information.
type STTWord struct {
	Word    string  `json:"word"`
	StartMs int64   `json:"start_ms"`
	EndMs   int64   `json:"end_ms"`
}

// STTStreamingProvider defines the interface for streaming speech-to-text recognition.
type STTStreamingProvider interface {
	// StartStream initializes a new streaming session for the given language and sample rate.
	// Returns a handle to be used with SendAudio and EndStream.
	StartStream(ctx context.Context, language string, sampleRate int) (STTStreamHandle, error)

	// SendAudio processes an audio chunk and returns partial/final results.
	// Sends audio data to the provider for transcription.
	// partial is non-nil when speech is detected but not finalized.
	// final is non-nil when a complete utterance is transcribed or a final result is available.
	SendAudio(ctx context.Context, handle STTStreamHandle, chunk []byte) (*STTPartialResult, *STTFinalResult, error)

	// EndStream finalizes the stream and returns any remaining transcribed text.
	// Call this after all audio has been sent to ensure final results are returned.
	EndStream(ctx context.Context, handle STTStreamHandle) (*STTFinalResult, error)

	// Close releases all resources associated with the stream handle.
	Close(handle STTStreamHandle) error
}

// --- LLM Streaming Provider ---

// LLMChunkType indicates the type of data in an LLMChunk during streaming.
type LLMChunkType int

const (
	LLMChunkTextDelta     LLMChunkType = iota // Text content delta (partial response)
	LLMChunkToolCallDelta                      // Tool call fragment (progressive tool arguments)
	LLMChunkDone                               // Stream completed, final chunk
	LLMChunkError                              // Stream error, check Error field in chunk
)

// LLMChunk represents a single message in the LLM streaming response.
// The Type field determines which other fields are populated.
type LLMChunk struct {
	Type                LLMChunkType // Type of chunk (text, tool call, done, or error)
	Text                string       // Text content (populated for LLMChunkTextDelta)
	ToolCallID          string       // Tool call ID (populated for LLMChunkToolCallDelta)
	ToolCallName        string       // Tool function name (populated for LLMChunkToolCallDelta)
	ToolCallArgFragment string       // Partial JSON arguments for the tool call
	Error               error        // Error description (populated for LLMChunkError)
	Usage               *LLMUsage    // Token usage (populated for LLMChunkDone)
}

// LLMUsage provides token consumption metrics for an LLM completion.
type LLMUsage struct {
	PromptTokens     int `json:"prompt_tokens"`     // Tokens in the prompt
	CompletionTokens int `json:"completion_tokens"` // Tokens in the completion
	TotalTokens      int `json:"total_tokens"`      // Sum of prompt and completion tokens
}

// LLMMessage represents a single message in an LLM conversation.
// Role can be "user", "assistant", "system", or "tool".
type LLMMessage struct {
	Role       string        `json:"role"`                    // Message role: "user", "assistant", "system", or "tool"
	Content    string        `json:"content,omitempty"`       // Message text content
	ToolCalls  []LLMToolCall `json:"tool_calls,omitempty"`    // Tool calls made by assistant (when role="assistant")
	ToolCallID string        `json:"tool_call_id,omitempty"`  // Reference to tool call ID when role="tool"
}

// LLMToolCall represents a single tool invocation made by the LLM.
type LLMToolCall struct {
	ID       string          `json:"id"`       // Unique ID for this tool call
	Type     string          `json:"type"`     // Usually "function"
	Function LLMFunctionCall `json:"function"` // Function definition and arguments
}

// LLMFunctionCall contains the function name and arguments for a tool call.
type LLMFunctionCall struct {
	Name      string `json:"name"`      // Function name
	Arguments string `json:"arguments"` // JSON string of function arguments
}

// LLMStreamingProvider defines the interface for streaming language model completions with tool support.
// Implementations handle OpenAI-compatible APIs and Google Vertex AI Claude.
//
// Example usage:
//
//	provider := NewOpenAILLMProvider(apiKey, "https://api.openai.com")
//	messages := []LLMMessage{{Role: "user", Content: "What is 2+2?"}}
//	config := LLMConfig{Model: "gpt-4", Temperature: 0.7, MaxTokens: 1000}
//	chunks, err := provider.StreamCompletion(ctx, messages, nil, config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for chunk := range chunks {
//		if chunk.Type == LLMChunkTextDelta {
//			fmt.Print(chunk.Text)
//		}
//	}
//
// Implementations: OpenAILLMProvider, VertexClaudeLLMProvider
type LLMStreamingProvider interface {
	// StreamCompletion initiates a streaming completion with the given messages, tools, and config.
	// Returns a channel that yields LLMChunk objects as the model streams its response.
	// The channel is closed after the final chunk (LLMChunkDone) or an error.
	StreamCompletion(ctx context.Context, messages []LLMMessage, tools []LLMToolDefinition, config LLMConfig) (<-chan LLMChunk, error)
}

// LLMConfig specifies parameters for an LLM completion request.
type LLMConfig struct {
	Model       string  // Model identifier (e.g., "gpt-4", "claude-sonnet-4-5")
	Temperature float64 // Sampling temperature (0.0-2.0)
	MaxTokens   int     // Maximum tokens to generate (0 = provider default)
}

// LLMToolDefinition describes a tool available to the LLM.
type LLMToolDefinition struct {
	Type     string         `json:"type"`     // Usually "function"
	Function LLMFunctionDef `json:"function"` // Function specification
}

// LLMFunctionDef contains metadata for a tool function available to the LLM.
type LLMFunctionDef struct {
	Name        string      `json:"name"`        // Function name (used in tool calls)
	Description string      `json:"description"` // Description of what the function does
	Parameters  interface{} `json:"parameters"`  // JSON Schema for parameters
}

// --- TTS Streaming Provider ---

// TTSStreamingProvider defines the interface for streaming text-to-speech synthesis.
// Implementations stream audio as PCM bytes in a channel.
//
// Example usage:
//
//	provider := NewOpenAITTSProvider(apiKey, "https://api.openai.com", "tts-1")
//	config := TTSConfig{Voice: "alloy", Speed: 1.0}
//	chunks, err := provider.Synthesize(ctx, "Hello, world!", config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for chunk := range chunks {
//		audioBuffer.Write(chunk) // accumulate PCM audio
//	}
//
// Implementations: OpenAITTSProvider, PiperTTSProvider
type TTSStreamingProvider interface {
	// Synthesize converts text to speech and streams the audio data as PCM bytes.
	// The returned channel yields PCM audio chunks. The channel is closed after all data.
	Synthesize(ctx context.Context, text string, config TTSConfig) (<-chan []byte, error)
}

// TTSConfig specifies parameters for text-to-speech synthesis.
type TTSConfig struct {
	Voice      string  // Voice name (e.g., "alloy", "nova", "en_US-lessac-medium")
	Speed      float64 // Playback speed (0.5-4.0, default 1.0)
	Format     string  // Audio format (e.g., "pcm", "mp3", "wav")
	SampleRate int     // Sample rate in Hz (e.g., 16000)
	Language   string  // Language code for provider routing (e.g., "hi", "en")
}
