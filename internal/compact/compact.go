// Package compact provides context compaction strategies for MiniCode.
// It includes microcompact (lightweight per-step cleanup) and autocompact
// (LLM-based compression when context usage is critical).
package compact

import (
	"encoding/json"
	"strings"

	"github.com/minicode/minicode-go/internal/agent"
)

// maxToolResultChars is the maximum characters to keep per tool result
// before truncating during microcompact.
const maxToolResultChars = 4000

// microcompact performs lightweight tool_result cleanup on every step.
// It truncates oversized tool results to reduce context bloat.
func microcompact(messages []agent.ChatMessage, modelName string) []agent.ChatMessage {
	compacted := make([]agent.ChatMessage, len(messages))
	copy(compacted, messages)

	for i, msg := range compacted {
		if msg.Role == "tool_result" && len(msg.Content) > maxToolResultChars {
			compacted[i].Content = msg.Content[:maxToolResultChars] +
				"\n... [truncated by microcompact]"
		}
	}
	return compacted
}

// autoCompact performs LLM-based compression when context usage is critical.
// It summarizes older conversation history to reduce token usage.
// This is a placeholder implementation that performs simple truncation.
func autoCompact(messages []agent.ChatMessage, modelName string) *agent.CompressionResult {
	if len(messages) <= 2 {
		return nil
	}

	// Keep system prompt (first message) and last few messages
	keepTail := 6
	if len(messages) <= keepTail+1 {
		return nil
	}

	kept := make([]agent.ChatMessage, 0, keepTail+1)
	kept = append(kept, messages[0]) // system prompt

	// Summarize removed messages
	summarizeCount := len(messages) - keepTail - 1
	summary := summarizeMessages(messages[1 : 1+summarizeCount])

	tail := messages[1+summarizeCount:]
	kept = append(kept, tail...)

	return &agent.CompressionResult{
		Messages:     kept,
		Summary:      agent.ChatMessage{Role: "context_summary", Content: summary},
		RemovedCount: summarizeCount,
		TokensBefore: estimateTokens(messages),
		TokensAfter:  estimateTokens(kept),
	}
}

// summarizeMessages creates a brief summary of messages being compacted.
func summarizeMessages(msgs []agent.ChatMessage) string {
	var parts []string
	for _, m := range msgs {
		switch m.Role {
		case "user":
			parts = append(parts, "User: "+truncate(m.Content, 100))
		case "assistant":
			if m.Content != "" {
				parts = append(parts, "Assistant: "+truncate(m.Content, 100))
			}
		case "tool_result":
			parts = append(parts, "Tool result: "+truncate(m.Content, 80))
		}
	}
	return "Earlier conversation summary:\n" + strings.Join(parts, "\n")
}

// estimateTokens provides a rough token count estimate.
func estimateTokens(messages []agent.ChatMessage) int {
	total := 0
	for _, m := range messages {
		// Rough estimate: 1 token per 4 characters
		total += len(m.Content) / 4
		if m.ToolName != "" {
			total += len(m.ToolName) / 4
		}
		if m.Input != nil {
			total += len(m.Input) / 4
		}
	}
	return total
}

// truncate limits a string to maxLen characters.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// EstimateContextTokens estimates the total token count for a message list.
func EstimateContextTokens(messages []agent.ChatMessage) int {
	return estimateTokens(messages)
}

// ContextStats computes context usage statistics.
func ContextStats(messages []agent.ChatMessage, maxTokens int) *agent.ContextStats {
	total := estimateTokens(messages)
	toolResultTokens := 0
	for _, m := range messages {
		if m.Role == "tool_result" {
			toolResultTokens += len(m.Content) / 4
		}
	}

	usagePercent := 0.0
	if maxTokens > 0 {
		usagePercent = float64(total) / float64(maxTokens) * 100
	}

	warningLevel := "ok"
	if usagePercent >= 90 {
		warningLevel = "critical"
	} else if usagePercent >= 70 {
		warningLevel = "warning"
	}

	return &agent.ContextStats{
		TotalTokens:         total,
		MaxTokens:           maxTokens,
		UsagePercent:        usagePercent,
		WarningLevel:        warningLevel,
		ToolResultTokens:    toolResultTokens,
		EstimatedTailTokens: estimateTokens(messages[max(0, len(messages)-6):]),
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// SerializeMessages serializes messages to JSON for debugging.
func SerializeMessages(messages []agent.ChatMessage) string {
	data, _ := json.MarshalIndent(messages, "", "  ")
	return string(data)
}
