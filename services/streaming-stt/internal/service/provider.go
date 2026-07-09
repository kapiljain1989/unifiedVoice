package service

import (
	"context"
	"strings"

	"github.com/unifiedvoice/services/streaming-stt/internal/domain"
)

type StreamingSTTProvider interface {
	ProcessChunk(ctx context.Context, audioData []byte, language string) (*domain.PartialResult, *domain.FinalResult, error)
	Reset()
}

func isSTTHallucination(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	cleaned := strings.NewReplacer(".", "", ",", "", "!", "", "?", "", "'", "").Replace(lower)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return true
	}

	noDots := strings.NewReplacer(".", "", " ", "").Replace(lower)
	if len(noDots) == 0 {
		return true
	}

	exact := []string{
		"thanks for watching", "thanks for listening",
		"thank you for watching", "thank you for listening",
		"bye", "goodbye", "oh", "you",
		"hmm", "uh", "um", "huh",
		"so", "and", "the", "a",
		"झाल", "झाल झाल",
		"हिंदी में बातचीत", "प्रणी में बातचीत",
	}
	for _, h := range exact {
		if cleaned == h {
			return true
		}
	}

	repeats := []string{
		"thank you", "okay", "yeah", "yes", "no",
		"i don't know", "hello", "sorry",
	}
	for _, h := range repeats {
		if strings.Count(lower, h) >= 3 {
			return true
		}
	}

	words := strings.Fields(cleaned)
	if len(words) >= 4 {
		counts := make(map[string]int)
		for _, w := range words {
			counts[w]++
		}
		for _, c := range counts {
			if c >= 4 && float64(c)/float64(len(words)) > 0.4 {
				return true
			}
		}
	}

	return false
}
