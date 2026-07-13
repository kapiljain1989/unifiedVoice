package service

import (
	"math"
	"sync"
	"time"

	"go.uber.org/zap"
)

// ProviderRouter selects the best STT provider based on real-time latency
// and error-rate statistics. Used when a tenant setting has provider: "auto".
type ProviderRouter struct {
	mu    sync.RWMutex
	stats map[string]*ProviderStats
	prefs map[string]string // language → preferred provider
	logger *zap.Logger
}

// ProviderStats tracks rolling performance metrics for a single provider.
type ProviderStats struct {
	P50LatencyMs  float64
	ErrorRate     float64
	SampleCount   int
	LastUpdated   time.Time
	consecutiveFails int
}

func NewProviderRouter(logger *zap.Logger) *ProviderRouter {
	return &ProviderRouter{
		stats: make(map[string]*ProviderStats),
		prefs: map[string]string{
			"hi":    "sarvam",
			"hi-IN": "sarvam",
			"en":    "deepgram",
			"en-US": "deepgram",
			"en-IN": "deepgram",
		},
		logger: logger.Named("provider-router"),
	}
}

// BestProvider picks the optimal provider for the given language.
// Priority: language preference → lowest p50 latency among healthy providers.
// Falls back to "whisper" if no stats are available.
func (r *ProviderRouter) BestProvider(language string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if pref, ok := r.prefs[language]; ok {
		if s, exists := r.stats[pref]; exists && s.isHealthy() {
			return pref
		}
	}

	var bestProvider string
	bestLatency := math.MaxFloat64

	for name, s := range r.stats {
		if !s.isHealthy() {
			continue
		}
		if s.P50LatencyMs < bestLatency {
			bestLatency = s.P50LatencyMs
			bestProvider = name
		}
	}

	if bestProvider != "" {
		return bestProvider
	}

	return "whisper"
}

// RecordSuccess updates stats for a provider after a successful transcription.
func (r *ProviderRouter) RecordSuccess(provider string, latencyMs float64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	s := r.getOrCreate(provider)
	s.consecutiveFails = 0
	s.SampleCount++
	s.LastUpdated = time.Now()

	// Exponential moving average (alpha=0.1)
	alpha := 0.1
	if s.SampleCount == 1 {
		s.P50LatencyMs = latencyMs
		s.ErrorRate = 0
	} else {
		s.P50LatencyMs = alpha*latencyMs + (1-alpha)*s.P50LatencyMs
		s.ErrorRate = (1 - alpha) * s.ErrorRate
	}
}

// RecordError updates stats for a provider after a failed transcription.
func (r *ProviderRouter) RecordError(provider string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	s := r.getOrCreate(provider)
	s.consecutiveFails++
	s.SampleCount++
	s.LastUpdated = time.Now()

	alpha := 0.1
	s.ErrorRate = alpha*1.0 + (1-alpha)*s.ErrorRate
}

// FallbackChain returns an ordered list of providers to try if the primary
// provider fails, sorted by latency among healthy alternatives.
func (r *ProviderRouter) FallbackChain(excludeProvider string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	type entry struct {
		name    string
		latency float64
	}
	var candidates []entry

	for name, s := range r.stats {
		if name == excludeProvider || !s.isHealthy() {
			continue
		}
		candidates = append(candidates, entry{name, s.P50LatencyMs})
	}

	// Simple insertion sort (typically <10 providers)
	for i := 1; i < len(candidates); i++ {
		j := i
		for j > 0 && candidates[j].latency < candidates[j-1].latency {
			candidates[j], candidates[j-1] = candidates[j-1], candidates[j]
			j--
		}
	}

	result := make([]string, len(candidates))
	for i, c := range candidates {
		result[i] = c.name
	}

	if len(result) == 0 {
		result = append(result, "whisper")
	}

	return result
}

func (r *ProviderRouter) getOrCreate(name string) *ProviderStats {
	s, ok := r.stats[name]
	if !ok {
		s = &ProviderStats{}
		r.stats[name] = s
	}
	return s
}

func (s *ProviderStats) isHealthy() bool {
	if s.consecutiveFails >= 5 {
		return false
	}
	if s.ErrorRate > 0.5 {
		return false
	}
	if time.Since(s.LastUpdated) > 30*time.Minute {
		return false
	}
	return true
}
