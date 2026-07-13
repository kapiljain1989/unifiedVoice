package service

import "fmt"

func CreateStreamingProvider(providerName, apiKey, baseURL, model, language, sessionID, diarizationURL string) (StreamingSTTProvider, error) {
	switch providerName {
	case "whisper":
		url := baseURL
		if url == "" {
			url = "http://localhost:8000"
		}
		return NewWhisperProvider(url, model), nil
	case "whispercpp":
		url := baseURL
		if url == "" {
			url = "http://localhost:8000"
		}
		return NewWhisperCppProvider(url, language, "", diarizationURL, sessionID), nil
	case "deepgram":
		if apiKey == "" {
			return nil, fmt.Errorf("deepgram requires an API key")
		}
		return NewDeepgramProvider(apiKey, model, language), nil
	case "google":
		if apiKey == "" {
			return nil, fmt.Errorf("google speech requires an API key")
		}
		return NewGoogleSpeechProvider(apiKey, model, language), nil
	case "azure":
		if apiKey == "" {
			return nil, fmt.Errorf("azure cognitive requires an API key")
		}
		region := "eastus"
		if baseURL != "" {
			region = baseURL
		}
		return NewAzureProvider(apiKey, region, language), nil
	case "aws":
		if apiKey == "" {
			return nil, fmt.Errorf("aws transcribe requires credentials")
		}
		region := "us-east-1"
		if baseURL != "" {
			region = baseURL
		}
		return NewAWSTranscribeProvider(apiKey, region, language, model), nil
	case "assemblyai":
		if apiKey == "" {
			return nil, fmt.Errorf("assemblyai requires an API key")
		}
		return NewAssemblyAIProvider(apiKey, language), nil
	case "sarvam":
		if apiKey == "" {
			return nil, fmt.Errorf("sarvam requires an API key")
		}
		url := baseURL
		if url == "" {
			url = "https://api.sarvam.ai"
		}
		return NewSarvamProvider(apiKey, url, model, language), nil
	case "speechmatics":
		if apiKey == "" {
			return nil, fmt.Errorf("speechmatics requires an API key")
		}
		url := baseURL
		if url == "" {
			url = "wss://eu2.rt.speechmatics.com/v2"
		}
		return NewSpeechmaticsProvider(apiKey, url, language), nil
	case "indic-conformer":
		url := baseURL
		if url == "" {
			url = "http://indic-stt:8200"
		}
		return NewIndicConformerProvider(url, language, diarizationURL, sessionID), nil
	default:
		return nil, fmt.Errorf("unknown STT provider: %s", providerName)
	}
}
