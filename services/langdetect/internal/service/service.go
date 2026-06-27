package service

import "context"

type DetectedLang struct {
	Code       string
	Name       string
	Confidence float64
}

type LangDetectResult struct {
	PrimaryLanguage string
	Confidence      float64
	DetectedLangs   []DetectedLang
}

type LangDetectService interface {
	DetectLanguage(ctx context.Context, jobID, tenantID, bucket, audioPath string) (*LangDetectResult, error)
}

type LangDetectProvider interface {
	Detect(ctx context.Context, audioData []byte) (*LangDetectResult, error)
}

type StorageClient interface {
	Download(ctx context.Context, bucket, objectPath string) ([]byte, error)
}
