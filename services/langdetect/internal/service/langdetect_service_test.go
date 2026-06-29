package service

import (
	"context"
	"errors"
	"testing"
)

// Mock implementations of LangDetectProvider and StorageClient
type mockProvider struct {
	result *LangDetectResult
	err    error
}

func (m *mockProvider) Detect(ctx context.Context, audioData []byte) (*LangDetectResult, error) {
	return m.result, m.err
}

type mockStorage struct {
	data           []byte
	err            error
	capturedBucket string
	capturedPath   string
}

func (m *mockStorage) Download(ctx context.Context, bucket, objectPath string) ([]byte, error) {
	m.capturedBucket = bucket
	m.capturedPath = objectPath
	return m.data, m.err
}

func TestDetectLanguage_Success(t *testing.T) {
	// Arrange
	audioData := []byte{0x00, 0x01, 0x02, 0x03}
	expectedResult := &LangDetectResult{
		PrimaryLanguage: "en",
		Confidence:      0.95,
		DetectedLangs: []DetectedLang{
			{
				Code:       "en",
				Name:       "English",
				Confidence: 0.95,
			},
		},
	}

	provider := &mockProvider{
		result: expectedResult,
		err:    nil,
	}
	storage := &mockStorage{
		data: audioData,
		err:  nil,
	}

	service := NewLangDetectService(provider, storage)

	// Act
	result, err := service.DetectLanguage(context.Background(), "job123", "tenant123", "audio", "file.wav")

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.PrimaryLanguage != "en" {
		t.Errorf("expected PrimaryLanguage 'en', got '%s'", result.PrimaryLanguage)
	}

	if result.Confidence != 0.95 {
		t.Errorf("expected Confidence 0.95, got %f", result.Confidence)
	}

	if len(result.DetectedLangs) != 1 {
		t.Errorf("expected 1 detected language, got %d", len(result.DetectedLangs))
	}

	if result.DetectedLangs[0].Code != "en" {
		t.Errorf("expected detected lang code 'en', got '%s'", result.DetectedLangs[0].Code)
	}
}

func TestDetectLanguage_StorageError(t *testing.T) {
	// Arrange
	storageErr := errors.New("storage connection failed")
	provider := &mockProvider{
		result: nil,
		err:    nil,
	}
	storage := &mockStorage{
		data: nil,
		err:  storageErr,
	}

	service := NewLangDetectService(provider, storage)

	// Act
	result, err := service.DetectLanguage(context.Background(), "job123", "tenant123", "audio", "file.wav")

	// Assert
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if !errors.Is(err, storageErr) {
		t.Errorf("expected error to contain storageErr, got %v", err)
	}
}

func TestDetectLanguage_EmptyAudio(t *testing.T) {
	// Arrange
	provider := &mockProvider{
		result: nil,
		err:    nil,
	}
	storage := &mockStorage{
		data: []byte{},
		err:  nil,
	}

	service := NewLangDetectService(provider, storage)

	// Act
	result, err := service.DetectLanguage(context.Background(), "job123", "tenant123", "audio", "file.wav")

	// Assert
	if err == nil {
		t.Fatal("expected error for empty audio, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if err.Error() != "audio data is empty" {
		t.Errorf("expected 'audio data is empty' error, got '%s'", err.Error())
	}
}

func TestDetectLanguage_ProviderError(t *testing.T) {
	// Arrange
	audioData := []byte{0x00, 0x01, 0x02, 0x03}
	providerErr := errors.New("language detection failed")
	provider := &mockProvider{
		result: nil,
		err:    providerErr,
	}
	storage := &mockStorage{
		data: audioData,
		err:  nil,
	}

	service := NewLangDetectService(provider, storage)

	// Act
	result, err := service.DetectLanguage(context.Background(), "job123", "tenant123", "audio", "file.wav")

	// Assert
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	if !errors.Is(err, providerErr) {
		t.Errorf("expected error to contain providerErr, got %v", err)
	}
}

func TestDetectLanguage_AudioPathParsing(t *testing.T) {
	// Arrange - using a path with bucket/tenant/raw/job/file.wav format
	audioData := []byte{0x00, 0x01, 0x02, 0x03}
	expectedResult := &LangDetectResult{
		PrimaryLanguage: "es",
		Confidence:      0.92,
		DetectedLangs: []DetectedLang{
			{
				Code:       "es",
				Name:       "Spanish",
				Confidence: 0.92,
			},
		},
	}

	storage := &mockStorage{
		data: audioData,
		err:  nil,
	}

	provider := &mockProvider{
		result: expectedResult,
		err:    nil,
	}

	service := NewLangDetectService(provider, storage)

	// Act
	result, err := service.DetectLanguage(context.Background(), "job123", "tenant123", "mybucket", "tenant/raw/job/file.wav")

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if storage.capturedBucket != "mybucket" {
		t.Errorf("expected bucket 'mybucket', got '%s'", storage.capturedBucket)
	}

	if storage.capturedPath != "tenant/raw/job/file.wav" {
		t.Errorf("expected objectPath 'tenant/raw/job/file.wav', got '%s'", storage.capturedPath)
	}

	if result.PrimaryLanguage != "es" {
		t.Errorf("expected PrimaryLanguage 'es', got '%s'", result.PrimaryLanguage)
	}
}

func TestDetectLanguage_SimpleAudioPath(t *testing.T) {
	// Arrange - path without "/" should default to bucket="audio"
	audioData := []byte{0x00, 0x01, 0x02, 0x03}
	expectedResult := &LangDetectResult{
		PrimaryLanguage: "fr",
		Confidence:      0.88,
		DetectedLangs: []DetectedLang{
			{
				Code:       "fr",
				Name:       "French",
				Confidence: 0.88,
			},
		},
	}

	storage := &mockStorage{
		data: audioData,
		err:  nil,
	}

	provider := &mockProvider{
		result: expectedResult,
		err:    nil,
	}

	service := NewLangDetectService(provider, storage)

	// Act
	result, err := service.DetectLanguage(context.Background(), "job123", "tenant123", "audio", "simple_file.wav")

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if storage.capturedBucket != "audio" {
		t.Errorf("expected bucket 'audio', got '%s'", storage.capturedBucket)
	}

	if storage.capturedPath != "simple_file.wav" {
		t.Errorf("expected objectPath 'simple_file.wav', got '%s'", storage.capturedPath)
	}

	if result.PrimaryLanguage != "fr" {
		t.Errorf("expected PrimaryLanguage 'fr', got '%s'", result.PrimaryLanguage)
	}
}
