package provider

import (
	"fmt"
	"os"
	"strings"

	"github.com/unifiedvoice/services/agent-engine/internal/domain"
)

// ProviderFactory creates provider instances (LLM, STT, TTS, Telephony) from credentials.
type ProviderFactory interface {
	// CreateSTTProvider creates a streaming speech-to-text provider.
	CreateSTTProvider(providerName string, cred *domain.DecryptedCredential) (STTStreamingProvider, error)

	// CreateSTTBatchProvider creates a batch speech-to-text provider for single-shot transcription.
	CreateSTTBatchProvider(providerName string, cred *domain.DecryptedCredential) (STTBatchProvider, error)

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
		model := "whisper-1"
		if cred.Extra != nil && cred.Extra["model"] != "" {
			model = cred.Extra["model"]
		} else if f.defaults != nil && f.defaults["stt_model"] != "" {
			model = f.defaults["stt_model"]
		}
		return NewOpenAISTTProvider("", baseURL, model), nil
	default:
		return nil, fmt.Errorf("unknown STT provider: %s", name)
	}
}

func (f *providerFactory) CreateSTTBatchProvider(name string, cred *domain.DecryptedCredential) (STTBatchProvider, error) {
	switch name {
	case "google", "google-cloud", "gcp":
		projectID := ""
		if cred != nil && cred.Extra != nil {
			projectID = cred.Extra["project_id"]
		}
		if projectID == "" {
			projectID = os.Getenv("GOOGLE_CLOUD_PROJECT")
		}
		location := "global"
		if cred != nil && cred.Extra != nil && cred.Extra["location"] != "" {
			location = cred.Extra["location"]
		}
		languages := []string{"hi-IN", "en-IN"}
		if cred != nil && cred.Extra != nil && cred.Extra["languages"] != "" {
			languages = strings.Split(cred.Extra["languages"], ",")
		}
		return NewGoogleSTTProvider(projectID, location, languages), nil
	default:
		p, err := f.CreateSTTProvider(name, cred)
		if err != nil {
			return nil, err
		}
		batch, ok := p.(STTBatchProvider)
		if !ok {
			return nil, fmt.Errorf("STT provider %q does not support batch transcription", name)
		}
		return batch, nil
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
