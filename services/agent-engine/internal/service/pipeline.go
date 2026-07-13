package service

import "time"

const (
	flushTimeout    = 1500 * time.Millisecond
	minFlushLen     = 15
)

// SentenceSplitter splits streamed LLM tokens into chunks suitable for TTS synthesis.
// It emits text at sentence boundaries (.!?\n), clause boundaries (,;:— when buffer >= 20 chars),
// or after a 1.5s timeout (when buffer >= 15 chars) to keep time-to-first-audio low.
func SentenceSplitter(tokenIn <-chan string, sentenceOut chan<- string) {
	defer close(sentenceOut)

	var buffer string
	timer := time.NewTimer(flushTimeout)
	timer.Stop()
	timerRunning := false

	for {
		select {
		case token, ok := <-tokenIn:
			if !ok {
				if len(buffer) > 0 {
					sentenceOut <- buffer
				}
				return
			}
			buffer += token

			if !timerRunning && len(buffer) > 0 {
				timer.Reset(flushTimeout)
				timerRunning = true
			}

			for {
				boundary := findChunkBoundary(buffer)
				if boundary < 0 {
					break
				}
				chunk := buffer[:boundary+1]
				buffer = buffer[boundary+1:]
				if len(chunk) > 0 {
					sentenceOut <- chunk
				}
				if timerRunning {
					timer.Stop()
					timerRunning = false
				}
				if len(buffer) > 0 {
					timer.Reset(flushTimeout)
					timerRunning = true
				}
			}

		case <-timer.C:
			timerRunning = false
			if len(buffer) >= minFlushLen {
				sentenceOut <- buffer
				buffer = ""
			} else if len(buffer) > 0 {
				timer.Reset(flushTimeout)
				timerRunning = true
			}
		}
	}
}

// DrainChannel consumes all values from a channel without processing them.
// Used to prevent goroutine leaks when a channel is not fully consumed.
//
// Example:
//   unusedCh := make(chan string, 100)
//   go DrainChannel(unusedCh)  // prevents goroutine from being blocked if unusedCh is never read
func DrainChannel[T any](ch <-chan T) {
	for range ch {
	}
}
