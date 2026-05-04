package provider

import (
	"strings"

	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/tool"
)

// NewAdapter creates a ModelAdapter based on the runtime configuration.
// It inspects the model name and base URL to determine which provider to use.
func NewAdapter(cfg *config.RuntimeConfig, toolRegistry *tool.Registry) (Adapter, error) {
	model := strings.ToLower(cfg.Model)
	baseURL := strings.ToLower(cfg.BaseURL)

	var toolDefs []tool.Definition
	if toolRegistry != nil {
		toolDefs = toolRegistry.List()
	}

	switch {
	case strings.Contains(model, "claude"),
		strings.Contains(baseURL, "anthropic"):
		return NewAnthropicAdapter(cfg, toolDefs), nil
	case strings.Contains(model, "gpt"),
		isOpenAIBaseURL(baseURL):
		return NewOpenAIAdapter(cfg, toolDefs), nil
	case strings.Contains(baseURL, "ollama"),
		strings.Contains(model, "llama"),
		strings.Contains(model, "mistral"):
		return NewOllamaAdapter(cfg, toolDefs), nil
	default:
		return NewAnthropicAdapter(cfg, toolDefs), nil
	}
}

func isOpenAIBaseURL(url string) bool {
	return strings.Contains(url, "openai")
}
