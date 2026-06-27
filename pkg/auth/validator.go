package auth

// TokenValidator validates access tokens and API keys.
// Defined here (consumer side) per Interface Segregation —
// implementations live in the auth service or as LocalJWTValidator.
type TokenValidator interface {
	ValidateJWT(token string) (*UserContext, error)
}

// APIKeyValidator is a separate interface for API key validation.
// Not all consumers need this — only the gateway does.
type APIKeyValidator interface {
	ValidateAPIKey(key string) (*UserContext, error)
}
