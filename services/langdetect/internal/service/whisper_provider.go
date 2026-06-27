package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

var langCodeToName = map[string]string{
	"en": "English",
	"es": "Spanish",
	"fr": "French",
	"de": "German",
	"it": "Italian",
	"pt": "Portuguese",
	"nl": "Dutch",
	"ru": "Russian",
	"zh": "Chinese",
	"ja": "Japanese",
	"ko": "Korean",
	"ar": "Arabic",
	"hi": "Hindi",
	"tr": "Turkish",
	"pl": "Polish",
	"sv": "Swedish",
	"da": "Danish",
	"fi": "Finnish",
	"no": "Norwegian",
}

type WhisperResponse struct {
	Text     string `json:"text"`
	Language string `json:"language"`
}

type WhisperProvider struct {
	baseURL       string
	model         string
	httpClient    *http.Client
	storageClient StorageClient
}

func NewWhisperProvider(baseURL, model string, storageClient StorageClient) *WhisperProvider {
	if model == "" {
		model = "Systran/faster-whisper-base"
	}
	return &WhisperProvider{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		storageClient: storageClient,
	}
}

func (w *WhisperProvider) Detect(ctx context.Context, audioData []byte) (*LangDetectResult, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}

	if _, err := part.Write(audioData); err != nil {
		return nil, fmt.Errorf("writing audio data: %w", err)
	}

	if err := writer.WriteField("model", w.model); err != nil {
		return nil, fmt.Errorf("writing model field: %w", err)
	}

	if err := writer.WriteField("response_format", "verbose_json"); err != nil {
		return nil, fmt.Errorf("writing response_format field: %w", err)
	}

	writer.Close()

	url := w.baseURL + "/v1/audio/transcriptions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling whisper API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("whisper API error: status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var whisperResp WhisperResponse
	if err := json.NewDecoder(resp.Body).Decode(&whisperResp); err != nil {
		return nil, fmt.Errorf("decoding whisper response: %w", err)
	}

	langCode := whisperResp.Language
	langName, ok := langCodeToName[langCode]
	if !ok {
		langName = langCode
	}

	result := &LangDetectResult{
		PrimaryLanguage: langCode,
		Confidence:      0.95,
		DetectedLangs: []DetectedLang{
			{
				Code:       langCode,
				Name:       langName,
				Confidence: 0.95,
			},
		},
	}

	return result, nil
}
