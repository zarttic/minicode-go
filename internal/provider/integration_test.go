package provider

import (
	"context"
	"os"
	"testing"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
)

// TestIntegration_Anthropic_LongCat tests the Anthropic adapter against the LongCat API.
// Run manually with: go test ./internal/provider/... -run TestIntegration -v
func TestIntegration_Anthropic_LongCat(t *testing.T) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		t.Skip("ANTHROPIC_API_KEY not set; skipping integration test")
	}

	baseURL := os.Getenv("ANTHROPIC_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.longcat.chat/anthropic"
	}

	model := os.Getenv("TEST_MODEL")
	if model == "" {
		model = "LongCat-Flash-Lite"
	}

	cfg := &config.RuntimeConfig{
		Model:     model,
		BaseURL:   baseURL,
		AuthToken: apiKey,
	}

	adapter := NewAnthropicAdapter(cfg, nil)

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Say hello in one word."},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("Anthropic adapter error: %v", err)
	}

	if step.Type != "assistant" {
		t.Errorf("expected assistant response, got %s", step.Type)
	}
	if step.Content == "" {
		t.Error("expected non-empty content")
	}
	t.Logf("Response: %s", step.Content)
	if step.Usage != nil {
		t.Logf("Tokens: in=%d out=%d total=%d",
			step.Usage.InputTokens, step.Usage.OutputTokens, step.Usage.TotalTokens)
	}
}

// TestIntegration_OpenAI_LongCat tests the OpenAI adapter against the LongCat API.
func TestIntegration_OpenAI_LongCat(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set; skipping integration test")
	}

	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.longcat.chat/openai"
	}

	model := os.Getenv("TEST_MODEL")
	if model == "" {
		model = "LongCat-Flash-Lite"
	}

	cfg := &config.RuntimeConfig{
		Model:     model,
		BaseURL:   baseURL,
		AuthToken: apiKey,
	}

	adapter := NewOpenAIAdapter(cfg, nil)

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Say hello in one word."},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("OpenAI adapter error: %v", err)
	}

	if step.Type != "assistant" {
		t.Errorf("expected assistant response, got %s", step.Type)
	}
	if step.Content == "" {
		t.Error("expected non-empty content")
	}
	t.Logf("Response: %s", step.Content)
	if step.Usage != nil {
		t.Logf("Tokens: in=%d out=%d total=%d",
			step.Usage.InputTokens, step.Usage.OutputTokens, step.Usage.TotalTokens)
	}
}
