package service

import "sync"

type AudioBuffer struct {
	chunks        [][]byte
	totalDuration int64
	maxDurationMs int64
	resumeMs      int64
	paused        bool
	mu            sync.Mutex
}

func NewAudioBuffer() *AudioBuffer {
	return &AudioBuffer{
		maxDurationMs: 2000,
		resumeMs:      1000,
	}
}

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

func (b *AudioBuffer) Flush() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.chunks = nil
	b.totalDuration = 0
	b.paused = false
}

func (b *AudioBuffer) IsEmpty() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.chunks) == 0
}

func (b *AudioBuffer) IsPaused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.paused
}

func (b *AudioBuffer) TotalDurationMs() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.totalDuration
}
