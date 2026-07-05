package service

import "sync"

// AudioBuffer implements backpressure for TTS audio streaming. It tracks how
// much audio (in milliseconds) has been buffered but not yet played by the client,
// and pauses TTS generation when the buffer exceeds a threshold.
//
// This prevents the TTS provider from generating audio faster than the client
// can consume it, which would waste resources and increase memory usage.
//
// The buffer uses a hysteresis pattern with two thresholds:
//   - maxDurationMs (2000ms): pause TTS when buffered audio reaches this level
//   - resumeMs (1000ms): resume TTS when buffered audio drains below this level
//
// The gap between pause and resume thresholds prevents rapid pause/resume cycling.
//
// Usage in the graph engine:
//
//	buf := service.NewAudioBuffer()
//	session := &ExecutionSession{AudioBuffer: buf}
//
//	// TTS producer adds chunks as they're generated:
//	canContinue := buf.Add(audioChunk, 100) // 100ms of audio
//	if !canContinue {
//	    // Buffer full — wait for client to consume audio
//	}
//
//	// Client consumption callback drains the buffer:
//	resumed := buf.Drain(100) // client played 100ms
//	if resumed {
//	    // Buffer drained below resumeMs — restart TTS generation
//	}
//
//	// On barge-in (user interrupts), flush all buffered audio:
//	buf.Flush()
//
// Concurrency: all methods are safe for concurrent use via internal mutex.
type AudioBuffer struct {
	chunks        [][]byte // buffered audio chunks not yet sent to client
	totalDuration int64    // total buffered audio duration in milliseconds
	maxDurationMs int64    // pause threshold (default: 2000ms)
	resumeMs      int64    // resume threshold (default: 1000ms)
	paused        bool     // true when buffer exceeded maxDurationMs
	mu            sync.Mutex
}

// NewAudioBuffer creates a buffer with default thresholds: pause at 2000ms,
// resume at 1000ms. These defaults provide ~2 seconds of buffered audio before
// backpressure kicks in, and resume once the buffer drains to ~1 second.
func NewAudioBuffer() *AudioBuffer {
	return &AudioBuffer{
		maxDurationMs: 2000,
		resumeMs:      1000,
	}
}

// Add appends an audio chunk and its duration to the buffer. Returns true if
// TTS can continue generating, or false if the buffer is full (backpressure).
//
// Example:
//
//	chunk := ttsProvider.GenerateChunk(text)
//	durationMs := int64(len(chunk)) / 32  // 16kHz 16-bit = 32 bytes/ms
//	if !buf.Add(chunk, durationMs) {
//	    // Pause TTS generation until Drain() signals resume
//	}
func (b *AudioBuffer) Add(chunk []byte, durationMs int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.chunks = append(b.chunks, chunk)
	b.totalDuration += durationMs

	if b.totalDuration >= b.maxDurationMs {
		b.paused = true
		return false
	}
	return true
}

// Drain subtracts consumed duration from the buffer (called as the client plays
// audio). Returns true if TTS should resume — i.e. the buffer was paused and
// has now drained below the resume threshold.
//
// Example:
//
//	// After sending a chunk to the client:
//	if buf.Drain(chunkDurationMs) {
//	    // Signal the TTS goroutine to resume generating audio
//	}
func (b *AudioBuffer) Drain(durationMs int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.totalDuration -= durationMs
	if b.totalDuration < 0 {
		b.totalDuration = 0
	}

	if b.paused && b.totalDuration < b.resumeMs {
		b.paused = false
		return true
	}
	return false
}

// Flush clears all buffered audio and resets the paused state. Called on
// barge-in (user speaks while agent is talking) to discard unsent audio.
//
// Example (from ws_handler.go barge-in handling):
//
//	if partial != nil && !buf.IsEmpty() {
//	    graphEngine.HandleBargeIn(ctx, session)  // calls buf.Flush() internally
//	    jsonOut <- domain.OutTTSStop{Type: "tts_stop"}
//	}
func (b *AudioBuffer) Flush() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.chunks = nil
	b.totalDuration = 0
	b.paused = false
}

// IsEmpty returns true if no audio chunks are buffered. Used by the WebSocket
// handler to detect barge-in: if audio is buffered and the user starts speaking,
// it means the user is interrupting the agent.
func (b *AudioBuffer) IsEmpty() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.chunks) == 0
}

// IsPaused returns true if the buffer has exceeded maxDurationMs and TTS
// generation should be paused.
func (b *AudioBuffer) IsPaused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.paused
}

// TotalDurationMs returns the total duration of buffered audio in milliseconds.
func (b *AudioBuffer) TotalDurationMs() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.totalDuration
}
