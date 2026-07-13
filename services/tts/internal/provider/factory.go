package provider

import (
	"fmt"

	"github.com/unifiedvoice/services/tts/internal/service"
)

func CreateTTSProvider(providerName, apiKey, baseURL, model string) (service.TTSProvider, error) {
	switch providerName {
	case "openai":
		return NewOpenAIProvider(OpenAIConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		}), nil
	case "piper":
		return NewPiperProvider(PiperConfig{
			BaseURL: baseURL,
			Model:   model,
		}), nil
	case "elevenlabs":
		if apiKey == "" {
			return nil, fmt.Errorf("elevenlabs requires an API key")
		}
		return NewElevenLabsProvider(ElevenLabsConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		}), nil
	case "deepgram":
		if apiKey == "" {
			return nil, fmt.Errorf("deepgram TTS requires an API key")
		}
		return NewDeepgramTTSProvider(DeepgramTTSConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		}), nil
	case "google":
		if apiKey == "" {
			return nil, fmt.Errorf("google TTS requires an API key")
		}
		return NewGoogleTTSProvider(GoogleTTSConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		}), nil
	case "aws-polly":
		if apiKey == "" {
			return nil, fmt.Errorf("aws polly requires an API key")
		}
		region := "us-east-1"
		if baseURL != "" {
			region = baseURL
		}
		return NewAWSPollyProvider(AWSPollyConfig{
			APIKey: apiKey,
			Region: region,
			Model:  model,
		}), nil
	case "huggingface":
		if apiKey == "" {
			return nil, fmt.Errorf("huggingface requires an API key")
		}
		return NewHuggingFaceProvider(HuggingFaceConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		}), nil
	case "indic-tts":
		return NewIndicTTSProvider(IndicTTSConfig{
			BaseURL: baseURL,
			Model:   model,
		}), nil
	default:
		return nil, fmt.Errorf("unknown TTS provider: %s", providerName)
	}
}
