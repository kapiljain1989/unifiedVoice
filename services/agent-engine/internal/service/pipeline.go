package service

// SentenceSplitter splits streamed tokens from an LLM into complete sentences based on punctuation boundaries.
// It reads tokens from tokenIn, buffers them, and emits complete sentences to sentenceOut when a boundary (. ! ? \n) is found.
// The final buffer is emitted even if it has no boundary. The sentenceOut channel is closed when tokenIn is exhausted.
//
// This is part of the TTS pipeline: LLM tokens -> sentences -> TTS synthesis -> audio.
//
// Example:
//   tokenIn := make(chan string, 100)
//   sentenceOut := make(chan string, 10)
//   go SentenceSplitter(tokenIn, sentenceOut)
//   tokenIn <- "Hello "
//   tokenIn <- "world. "
//   tokenIn <- "How are you?"
//   close(tokenIn)
//   // sentenceOut receives: "Hello world.", "How are you?"
func SentenceSplitter(tokenIn <-chan string, sentenceOut chan<- string) {
	defer close(sentenceOut)

	var buffer string
	for token := range tokenIn {
		buffer += token

		for {
			boundary := findSentenceBoundary(buffer)
			if boundary < 0 {
				break
			}
			sentence := buffer[:boundary+1]
			buffer = buffer[boundary+1:]
			if len(sentence) > 0 {
				sentenceOut <- sentence
			}
		}
	}

	if len(buffer) > 0 {
		sentenceOut <- buffer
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
