// Package provider implements AI model provider adapters for MiniCode.
// Each provider (Anthropic, OpenAI, Ollama, etc.) implements the agent.ModelAdapter interface.
package provider

import (
	"github.com/minicode/minicode-go/internal/agent"
)

// Adapter is an alias for agent.ModelAdapter for convenience.
type Adapter = agent.ModelAdapter
