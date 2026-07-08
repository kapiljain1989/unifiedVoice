package provider

import (
	"context"
	"fmt"

	speech "cloud.google.com/go/speech/apiv2"
	speechpb "cloud.google.com/go/speech/apiv2/speechpb"
	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

type GoogleSTTProvider struct {
	projectID string
	location  string
	languages []string
	logger    *zap.Logger
}

func NewGoogleSTTProvider(projectID, location string, languages []string) *GoogleSTTProvider {
	if location == "" {
		location = "global"
	}
	if len(languages) == 0 {
		languages = []string{"hi-IN", "en-IN"}
	}
	return &GoogleSTTProvider{
		projectID: projectID,
		location:  location,
		languages: languages,
		logger:    observability.Logger().Named("stt-google"),
	}
}

func (p *GoogleSTTProvider) Transcribe(ctx context.Context, wavData []byte, language string) (*STTBatchResult, error) {
	client, err := speech.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating speech client: %w", err)
	}
	defer client.Close()

	languages := p.languages
	if language != "" && language != "auto" {
		languages = []string{language}
	}

	recognizer := fmt.Sprintf("projects/%s/locations/%s/recognizers/_", p.projectID, p.location)

	req := &speechpb.RecognizeRequest{
		Recognizer: recognizer,
		Config: &speechpb.RecognitionConfig{
			DecodingConfig: &speechpb.RecognitionConfig_AutoDecodingConfig{
				AutoDecodingConfig: &speechpb.AutoDetectDecodingConfig{},
			},
			LanguageCodes:               languages,
			Model:                       "latest_long",
			Features: &speechpb.RecognitionFeatures{
				EnableWordTimeOffsets:   true,
				EnableWordConfidence:    true,
				EnableAutomaticPunctuation: true,
			},
		},
		AudioSource: &speechpb.RecognizeRequest_Content{
			Content: wavData,
		},
	}

	resp, err := client.Recognize(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("google STT recognize: %w", err)
	}

	result := &STTBatchResult{
		Confidence: 0.0,
	}

	for _, r := range resp.Results {
		if len(r.Alternatives) == 0 {
			continue
		}
		alt := r.Alternatives[0]
		if result.Text != "" {
			result.Text += " "
		}
		result.Text += alt.Transcript
		if alt.Confidence > float32(result.Confidence) {
			result.Confidence = float64(alt.Confidence)
		}

		seg := STTSegment{
			Text:       alt.Transcript,
			Confidence: float64(alt.Confidence),
			Language:   r.LanguageCode,
		}

		for _, w := range alt.Words {
			startMs := w.StartOffset.AsDuration().Milliseconds()
			endMs := w.EndOffset.AsDuration().Milliseconds()
			seg.Words = append(seg.Words, STTWord{
				Word:    w.Word,
				StartMs: startMs,
				EndMs:   endMs,
			})
			if seg.StartMs == 0 || startMs < seg.StartMs {
				seg.StartMs = startMs
			}
			if endMs > seg.EndMs {
				seg.EndMs = endMs
			}
		}

		result.Segments = append(result.Segments, seg)
		if result.Language == "" {
			result.Language = r.LanguageCode
		}
		if seg.EndMs > result.DurationMs {
			result.DurationMs = seg.EndMs
		}
	}

	p.logger.Info("google STT complete",
		zap.String("language", result.Language),
		zap.Int("segments", len(result.Segments)),
		zap.Int64("duration_ms", result.DurationMs),
	)

	return result, nil
}
