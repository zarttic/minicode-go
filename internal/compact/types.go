package compact

import "github.com/minicode/minicode-go/internal/agent"

// Compactor defines the interface for context compaction strategies.
type Compactor interface {
	// Microcompact performs lightweight per-step cleanup.
	Microcompact(messages []agent.ChatMessage) []agent.ChatMessage
	// AutoCompact performs LLM-based compression when context is critical.
	AutoCompact(messages []agent.ChatMessage) *agent.CompressionResult
}

// DefaultCompactor implements Compactor using built-in strategies.
type DefaultCompactor struct {
	modelName string
}

// NewDefaultCompactor creates a new compactor for the given model.
func NewDefaultCompactor(modelName string) *DefaultCompactor {
	return &DefaultCompactor{modelName: modelName}
}

// Microcompact truncates oversized tool results.
func (c *DefaultCompactor) Microcompact(messages []agent.ChatMessage) []agent.ChatMessage {
	return microcompact(messages, c.modelName)
}

// AutoCompact compresses conversation history when context is critical.
func (c *DefaultCompactor) AutoCompact(messages []agent.ChatMessage) *agent.CompressionResult {
	return autoCompact(messages, c.modelName)
}
