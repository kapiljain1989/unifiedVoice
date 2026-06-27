package domain

type AudioChunk struct {
	Index      int    `json:"index"`
	Path       string `json:"path"`
	DurationMs int64  `json:"duration_ms"`
	StartMs    int64  `json:"start_ms"`
	EndMs      int64  `json:"end_ms"`
}

type ProcessingResult struct {
	ProcessedPath string       `json:"processed_path"`
	Chunks        []AudioChunk `json:"chunks"`
	TotalDuration int64        `json:"total_duration_ms"`
	SampleRate    int32        `json:"sample_rate"`
	Channels      int32        `json:"channels"`
	Codec         string       `json:"codec"`
}
