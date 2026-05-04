package provider

import (
	"testing"

	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/tool"
)

func TestNewAdapter_Anthropic_ModelName(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "claude-sonnet-4-20250514",
		BaseURL: "https://api.anthropic.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if adapter.Name() != "claude-sonnet-4-20250514" {
		t.Errorf("expected name claude-sonnet-4-20250514, got %s", adapter.Name())
	}
}

func TestNewAdapter_Anthropic_BaseURL(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "some-model",
		BaseURL: "https://api.anthropic.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	// Should create an AnthropicAdapter (default)
	if adapter.Name() != "some-model" {
		t.Errorf("expected some-model, got %s", adapter.Name())
	}
}

func TestNewAdapter_OpenAI_ModelName(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "gpt-4o",
		BaseURL: "https://api.openai.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if adapter.Name() != "gpt-4o" {
		t.Errorf("expected gpt-4o, got %s", adapter.Name())
	}
}

func TestNewAdapter_OpenAI_BaseURL(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "my-model",
		BaseURL: "https://api.openai.com/v1",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestNewAdapter_Ollama_BaseURL(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "llama3",
		BaseURL: "http://localhost:11434",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if adapter.Name() != "llama3" {
		t.Errorf("expected llama3, got %s", adapter.Name())
	}
}

func TestNewAdapter_Ollama_ModelName(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "llama-3.1-8b",
		BaseURL: "https://custom-proxy.example.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestNewAdapter_Ollama_MistralModel(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "mistral-7b",
		BaseURL: "http://localhost:11434",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestNewAdapter_DefaultFallback(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "custom-unknown-model",
		BaseURL: "https://custom-api.example.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	// Should default to anthropic-compatible
}

func TestNewAdapter_WithToolRegistry(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "claude-sonnet-4-20250514",
		BaseURL: "https://api.anthropic.com",
	}

	registry := tool.NewRegistry()
	adapter, err := NewAdapter(cfg, registry)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestNewAdapter_CaseInsensitive(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "Claude-Sonnet-4",
		BaseURL: "https://API.ANTHROPIC.COM",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestNewAdapter_NilToolRegistry(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "claude-sonnet-4-20250514",
		BaseURL: "https://api.anthropic.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func TestNewAdapter_GPTModel(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "gpt-4-turbo",
		BaseURL: "https://api.openai.com",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if adapter.Name() != "gpt-4-turbo" {
		t.Errorf("expected gpt-4-turbo, got %s", adapter.Name())
	}
}

func TestNewAdapter_MistralModel(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "mistral-large",
		BaseURL: "https://api.mistral.ai",
	}

	adapter, err := NewAdapter(cfg, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	// mistral would match ollama route due to containing "mistral"
}
