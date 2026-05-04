package agent

import "encoding/json"

// Usage token tracking
type ProviderUsage struct {
	InputTokens  int    `json:"inputTokens"`
	OutputTokens int    `json:"outputTokens"`
	TotalTokens  int    `json:"totalTokens"`
	Source       string `json:"source"`
}

// ThinkingBlock represents a provider thinking block
type ThinkingBlock struct {
	Type    string `json:"type"`
	Content string `json:"content,omitempty"`
}

// ChatMessage represents a message in the conversation
type ChatMessage struct {
	Role            string          `json:"role"`
	Content         string          `json:"content,omitempty"`
	ToolUseID       string          `json:"toolUseId,omitempty"`
	ToolName        string          `json:"toolName,omitempty"`
	Input           json.RawMessage `json:"input,omitempty"`
	IsError         bool            `json:"isError,omitempty"`
	Thinking        []ThinkingBlock `json:"thinking,omitempty"`
	Usage           *ProviderUsage  `json:"usage,omitempty"`
	CompressedCount int             `json:"compressedCount,omitempty"`
	Timestamp       int64           `json:"timestamp,omitempty"`
}

// ToolCall represents a tool invocation
type ToolCall struct {
	ID       string          `json:"id"`
	ToolName string          `json:"toolName"`
	Input    json.RawMessage `json:"input"`
}

// StepDiagnostics contains diagnostic info for a model step
type StepDiagnostics struct {
	StopReason        string   `json:"stopReason,omitempty"`
	BlockTypes        []string `json:"blockTypes,omitempty"`
	IgnoredBlockTypes []string `json:"ignoredBlockTypes,omitempty"`
}

// AgentStep is the model's response in one step
type AgentStep struct {
	Type           string          `json:"type"`
	Content        string          `json:"content,omitempty"`
	Kind           string          `json:"kind,omitempty"` // "final" | "progress"
	Calls          []ToolCall      `json:"calls,omitempty"`
	ThinkingBlocks []ThinkingBlock `json:"thinkingBlocks,omitempty"`
	Diagnostics    *StepDiagnostics `json:"diagnostics,omitempty"`
	Usage          *ProviderUsage  `json:"usage,omitempty"`
}

// CompressionResult from context compaction
type CompressionResult struct {
	Messages     []ChatMessage `json:"messages"`
	Summary      ChatMessage   `json:"summary"`
	RemovedCount int           `json:"removedCount"`
	TokensBefore int           `json:"tokensBefore"`
	TokensAfter  int           `json:"tokensAfter"`
}

// ContextStats for monitoring context window usage
type ContextStats struct {
	TotalTokens         int     `json:"totalTokens"`
	MaxTokens           int     `json:"maxTokens"`
	UsagePercent        float64 `json:"usagePercent"`
	WarningLevel        string  `json:"warningLevel"` // "ok" | "warning" | "critical" | "blocked"
	ToolResultTokens    int     `json:"toolResultTokens"`
	EstimatedTailTokens int     `json:"estimatedTailTokens"`
}
