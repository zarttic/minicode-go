package compact

import (
	"strings"
	"testing"

	"github.com/minicode/minicode-go/internal/agent"
)

func TestMicrocompact_NoTruncation(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "hi"},
	}

	result := microcompact(messages, "test-model")
	if len(result) != len(messages) {
		t.Fatalf("expected %d messages, got %d", len(messages), len(result))
	}
	for i, m := range result {
		if m.Content != messages[i].Content {
			t.Errorf("message %d content mismatch", i)
		}
	}
}

func TestMicrocompact_TruncatesLongToolResult(t *testing.T) {
	longContent := strings.Repeat("x", 5000)
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "tool_result", Content: longContent},
	}

	result := microcompact(messages, "test-model")
	if len(result[1].Content) >= len(longContent) {
		t.Error("expected tool result to be truncated")
	}
	if !strings.Contains(result[1].Content, "truncated") {
		t.Error("expected truncation marker")
	}
}

func TestMicrocompact_PreservesShortToolResult(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "tool_result", Content: "short result"},
	}

	result := microcompact(messages, "test-model")
	if result[0].Content != "short result" {
		t.Errorf("expected preserved content, got %q", result[0].Content)
	}
}

func TestAutoCompact_TooFewMessages(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hello"},
	}

	result := autoCompact(messages, "test-model")
	if result != nil {
		t.Error("expected nil for too few messages")
	}
}

func TestAutoCompact_CompressesManyMessages(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "msg1"},
		{Role: "assistant", Content: "resp1"},
		{Role: "user", Content: "msg2"},
		{Role: "assistant", Content: "resp2"},
		{Role: "user", Content: "msg3"},
		{Role: "assistant", Content: "resp3"},
		{Role: "user", Content: "msg4"},
		{Role: "assistant", Content: "resp4"},
		{Role: "user", Content: "msg5"},
		{Role: "assistant", Content: "resp5"},
		{Role: "user", Content: "msg6"},
		{Role: "assistant", Content: "resp6"},
		{Role: "user", Content: "msg7"},
		{Role: "assistant", Content: "resp7"},
	}

	result := autoCompact(messages, "test-model")
	if result == nil {
		t.Fatal("expected compression result for many messages")
	}
	if result.RemovedCount <= 0 {
		t.Error("expected some removed messages")
	}
	if result.TokensBefore <= 0 {
		t.Error("expected positive tokens before")
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello world", 5, "hello..."},
		{"", 5, ""},
	}

	for _, tt := range tests {
		got := truncate(tt.input, tt.maxLen)
		if got != tt.expected {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.expected)
		}
	}
}

func TestEstimateTokens(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "user", Content: "hello world"}, // 11 chars -> ~2 tokens
	}
	tokens := estimateTokens(messages)
	if tokens <= 0 {
		t.Error("expected positive token estimate")
	}
}

func TestContextStats(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "system", Content: "system prompt"},
		{Role: "user", Content: "hello"},
	}

	stats := ContextStats(messages, 1000)
	if stats.TotalTokens <= 0 {
		t.Error("expected positive total tokens")
	}
	if stats.MaxTokens != 1000 {
		t.Errorf("expected max 1000, got %d", stats.MaxTokens)
	}
	if stats.UsagePercent <= 0 {
		t.Error("expected positive usage percent")
	}
	if stats.WarningLevel != "ok" {
		t.Errorf("expected 'ok' warning level, got %s", stats.WarningLevel)
	}
}

func TestContextStats_WarningLevels(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "user", Content: strings.Repeat("x", 8000)}, // ~2000 tokens
	}

	stats := ContextStats(messages, 10000)
	if stats.UsagePercent != 20.0 {
		t.Errorf("expected 20%% usage, got %f", stats.UsagePercent)
	}

	// At 75% usage, should be warning
	messages2 := []agent.ChatMessage{
		{Role: "user", Content: strings.Repeat("x", 30000)}, // ~7500 tokens
	}
	stats2 := ContextStats(messages2, 10000)
	if stats2.WarningLevel != "warning" {
		t.Errorf("expected 'warning', got %s", stats2.WarningLevel)
	}

	// At 95% usage, should be critical
	messages3 := []agent.ChatMessage{
		{Role: "user", Content: strings.Repeat("x", 38000)}, // ~9500 tokens
	}
	stats3 := ContextStats(messages3, 10000)
	if stats3.WarningLevel != "critical" {
		t.Errorf("expected 'critical', got %s", stats3.WarningLevel)
	}
}

func TestDefaultCompactor(t *testing.T) {
	c := NewDefaultCompactor("test-model")

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hello"},
	}

	// Microcompact should return same messages (no long tool results)
	result := c.Microcompact(messages)
	if len(result) != len(messages) {
		t.Errorf("expected %d messages, got %d", len(messages), len(result))
	}

	// AutoCompact should return nil for few messages
	compressed := c.AutoCompact(messages)
	if compressed != nil {
		t.Error("expected nil compression for few messages")
	}
}
