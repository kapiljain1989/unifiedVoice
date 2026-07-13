package service

import "fmt"

func CreateDiarizationProvider(providerName, apiKey, baseURL string) (DiarizationProvider, error) {
	switch providerName {
	case "pyannote":
		url := baseURL
		if url == "" {
			url = "http://localhost:8089"
		}
		return NewPyannoteProvider(url), nil
	case "deepgram":
		if apiKey == "" {
			return nil, fmt.Errorf("deepgram diarization requires an API key")
		}
		return NewDeepgramDiarizationProvider(apiKey, baseURL), nil
	case "google":
		if apiKey == "" {
			return nil, fmt.Errorf("google diarization requires an API key")
		}
		return NewGoogleDiarizationProvider(apiKey, baseURL), nil
	case "azure":
		if apiKey == "" {
			return nil, fmt.Errorf("azure diarization requires an API key")
		}
		region := baseURL
		if region == "" {
			region = "eastus"
		}
		return NewAzureDiarizationProvider(apiKey, region), nil
	case "aws":
		if apiKey == "" {
			return nil, fmt.Errorf("aws transcribe diarization requires credentials")
		}
		region := baseURL
		if region == "" {
			region = "us-east-1"
		}
		return NewAWSDiarizationProvider(apiKey, region), nil
	case "assemblyai":
		if apiKey == "" {
			return nil, fmt.Errorf("assemblyai diarization requires an API key")
		}
		return NewAssemblyAIDiarizationProvider(apiKey), nil
	case "speechmatics":
		if apiKey == "" {
			return nil, fmt.Errorf("speechmatics diarization requires an API key")
		}
		return NewSpeechmaticsDiarizationProvider(apiKey, baseURL), nil
	default:
		return nil, fmt.Errorf("unknown diarization provider: %s", providerName)
	}
}
