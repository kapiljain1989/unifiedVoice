package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestVertexClaudeLive(t *testing.T) {
	projectID := os.Getenv("VERTEX_PROJECT_ID")
	if projectID == "" {
		projectID = os.Getenv("ANTHROPIC_VERTEX_PROJECT_ID")
	}
	if projectID == "" {
		t.Skip("no VERTEX_PROJECT_ID or ANTHROPIC_VERTEX_PROJECT_ID set")
	}

	location := os.Getenv("VERTEX_LOCATION")
	if location == "" {
		location = "us-east5"
	}
	model := os.Getenv("VERTEX_MODEL")
	if model == "" {
		model = "claude-sonnet-4@20250514"
	}

	fmt.Printf("Project: %s, Location: %s, Model: %s\n", projectID, location, model)

	p, err := NewVertexClaudeLLMProvider(VertexClaudeConfig{
		ProjectID: projectID,
		Location:  location,
		Model:     model,
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	ctx := context.Background()
	ch, err := p.StreamCompletion(ctx, []LLMMessage{
		{Role: "user", Content: "Say hello in one word"},
	}, nil, LLMConfig{
		Model:       model,
		Temperature: 0,
		MaxTokens:   10,
	})
	if err != nil {
		t.Fatalf("stream completion: %v", err)
	}

	var sb strings.Builder
	for chunk := range ch {
		switch chunk.Type {
		case LLMChunkTextDelta:
			sb.WriteString(chunk.Text)
		case LLMChunkError:
			t.Fatalf("stream error: %v", chunk.Error)
		case LLMChunkDone:
			fmt.Printf("Usage: %+v\n", chunk.Usage)
		}
	}
	fmt.Printf("Response: %s\n", sb.String())
	if sb.Len() == 0 {
		t.Fatal("empty response")
	}
}
