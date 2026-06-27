package domain

type TranscriptSegment struct {
	Index      int             `json:"index"`
	Text       string          `json:"text"`
	StartMs    int64           `json:"start_ms"`
	EndMs      int64           `json:"end_ms"`
	Confidence float64         `json:"confidence"`
	Speaker    string          `json:"speaker,omitempty"`
	Language   string          `json:"language,omitempty"`
	Words      []WordTimestamp `json:"words,omitempty"`
}

type WordTimestamp struct {
	Word       string  `json:"word"`
	StartMs    int64   `json:"start_ms"`
	EndMs      int64   `json:"end_ms"`
	Confidence float64 `json:"confidence"`
}

type TranscriptionResult struct {
	Segments             []TranscriptSegment `json:"segments"`
	Language             string              `json:"language"`
	Provider             string              `json:"provider"`
	Model                string              `json:"model"`
	AudioDurationMs      int64               `json:"audio_duration_ms"`
	ProcessingDurationMs int64               `json:"processing_duration_ms"`
}
