package provider

import (
	"fmt"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

type ProviderFactory interface {
	CreateSTTProvider(providerName string, cred *domain.DecryptedCredential) (STTStreamingProvider, error)
	CreateLLMProvider(providerName string, cred *domain.DecryptedCredential) (LLMStreamingProvider, error)
	CreateTTSProvider(providerName string, cred *domain.DecryptedCredential) (TTSStreamingProvider, error)
	CreateTelephonyProvider(providerType string, cred *domain.DecryptedCredential, config *domain.ConnectionConfig) (TelephonyProvider, error)
}

type providerFactory struct {
	defaults map[string]string
}

func NewProviderFactory(defaults map[string]string) ProviderFactory {
	return &providerFactory{defaults: defaults}
}

func (f *providerFactory) CreateSTTProvider(name string, cred *domain.DecryptedCredential) (STTStreamingProvider, error) {
	switch name {
	case "openai":
		return NewOpenAISTTProvider(cred.APIKey, cred.BaseURL, "whisper-1"), nil
	case "local", "deepgram":
		baseURL := cred.BaseURL
		if baseURL == "" {
			if f.defaults != nil && f.defaults["stt_base_url"] != "" {
				baseURL = f.defaults["stt_base_url"]
			} else {
				baseURL = "http://whisper:8000"
			}
		}
		return NewOpenAISTTProvider("", baseURL, "whisper-1"), nil
	default:
		return nil, fmt.Errorf("unknown STT provider: %s", name)
	}
}

func (f *providerFactory) CreateLLMProvider(name string, cred *domain.DecryptedCredential) (LLMStreamingProvider, error) {
	switch name {
	case "openai":
		return NewOpenAILLMProvider(cred.APIKey, cred.BaseURL), nil
	case "anthropic":
		return NewOpenAILLMProvider(cred.APIKey, cred.BaseURL), nil
	case "vertex-claude":
		return NewVertexClaudeLLMProvider(VertexClaudeConfig{
			ProjectID: cred.Extra["project_id"],
			Location:  cred.Extra["location"],
			Model:     cred.Extra["model"],
		})
	default:
		return nil, fmt.Errorf("unknown LLM provider: %s", name)
	}
}

func (f *providerFactory) CreateTTSProvider(name string, cred *domain.DecryptedCredential) (TTSStreamingProvider, error) {
	switch name {
	case "openai":
		return NewOpenAITTSProvider(cred.APIKey, cred.BaseURL, "tts-1"), nil
	default:
		return nil, fmt.Errorf("unknown TTS provider: %s", name)
	}
}

func (f *providerFactory) CreateTelephonyProvider(providerType string, cred *domain.DecryptedCredential, config *domain.ConnectionConfig) (TelephonyProvider, error) {
	switch providerType {
	case "twilio":
		accountSID := cred.Extra["account_sid"]
		if accountSID == "" {
			return nil, fmt.Errorf("twilio provider requires account_sid in credential extra")
		}
		return NewTwilioProvider(accountSID, cred.APIKey, cred.BaseURL), nil
	case "asterisk":
		return NewAsteriskProvider(cred.BaseURL, cred.Extra["username"], cred.APIKey), nil
	default:
		return nil, fmt.Errorf("unknown telephony provider: %s", providerType)
	}
}
