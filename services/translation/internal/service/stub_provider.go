package service

import (
	"context"
	"fmt"
	"time"
)

type StubProvider struct{}

func NewStubProvider() *StubProvider {
	return &StubProvider{}
}

func (p *StubProvider) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	// Simulate processing delay
	select {
	case <-time.After(50 * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	// Return stub translation
	return fmt.Sprintf("[%s] %s", targetLang, text), nil
}
