package provider

import (
	"fmt"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

// ProviderFactory creates provider instances (LLM, STT, TTS, Telephony) from credentials.
// It maps credential types and provider names to concrete implementations.
//
// Example usage:
//
//	factory := NewProviderFactory(map[string]string{
//		"stt_base_url": "http://whisper:8000",
//	})
//	sttProvider, err := factory.CreateSTTProvider("openai", credential)
//	llmProvider, err := factory.CreateLLMProvider("openai", credential)
type ProviderFactory interface {
	// CreateSTTProvider creates a speech-to-text provider.
	// providerName can be "openai", "local", "deepgram", or "whisper".
	// Returns an STTStreamingProvider or error.
	CreateSTTProvider(providerName string, cred *domain.DecryptedCredential) (STTStreamingProvider, error)

	// CreateLLMProvider creates a language model provider.
	// providerName can be "openai", "anthropic", or "vertex-claude".
	// Returns an LLMStreamingProvider or error.
	CreateLLMProvider(providerName string, cred *domain.DecryptedCredential) (LLMStreamingProvider, error)

	// CreateTTSProvider creates a text-to-speech provider.
	// providerName can be "openai".
	// Returns a TTSStreamingProvider or error.
	CreateTTSProvider(providerName string, cred *domain.DecryptedCredential) (TTSStreamingProvider, error)

	// CreateTelephonyProvider creates a telephony provider for SIP/calling.
	// providerType can be "twilio" or "asterisk".
	// Returns a TelephonyProvider or error.
	CreateTelephonyProvider(providerType string, cred *domain.DecryptedCredential, config *domain.ConnectionConfig) (TelephonyProvider, error)
}

// providerFactory is the default implementation of ProviderFactory.
type providerFactory struct {
	defaults map[string]string // default configuration values (e.g., stt_base_url)
}

// NewProviderFactory creates a new provider factory with optional default configuration values.
// defaults map can include keys like "stt_base_url" to override provider-specific defaults.
func NewProviderFactory(defaults map[string]string) ProviderFactory {
	return &providerFactory{defaults: defaults}
}

// CreateSTTProvider creates an STT provider based on the provider name and credentials.
// Supports:
//   - "openai": OpenAI's Whisper API using the provided baseURL (defaults to https://api.openai.com)
//   - "local", "deepgram", "whisper": Local Whisper-compatible service (defaults to http://whisper:8000)
func (f *providerFactory) CreateSTTProvider(name string, cred *domain.DecryptedCredential) (STTStreamingProvider, error) {
	switch name {
	case "openai":
		return NewOpenAISTTProvider(cred.APIKey, cred.BaseURL, "whisper-1"), nil
	case "local", "deepgram", "whisper":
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

// CreateLLMProvider creates an LLM provider based on the provider name and credentials.
// Supports:
//   - "openai": OpenAI's API (e.g., gpt-4, gpt-4-turbo)
//   - "anthropic": OpenAI-compatible Anthropic API endpoint
//   - "vertex-claude": Google Vertex AI Claude models
// For "vertex-claude", credential.Extra must contain: project_id, location (optional), model (optional)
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

// CreateTTSProvider creates a TTS provider based on the provider name and credentials.
// Supports:
//   - "openai": OpenAI's TTS API
func (f *providerFactory) CreateTTSProvider(name string, cred *domain.DecryptedCredential) (TTSStreamingProvider, error) {
	switch name {
	case "openai":
		return NewOpenAITTSProvider(cred.APIKey, cred.BaseURL, "tts-1"), nil
	default:
		return nil, fmt.Errorf("unknown TTS provider: %s", name)
	}
}

// CreateTelephonyProvider creates a telephony provider for voice calling.
// Supports:
//   - "twilio": Twilio SIP. Requires credential.Extra["account_sid"].
//   - "asterisk": Asterisk ARI. Requires credential.Extra["username"].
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
