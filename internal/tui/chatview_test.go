package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/minicode/minicode-go/internal/agent"
)

func TestChatViewNewChatView(t *testing.T) {
	cv := NewChatView(80)
	if cv == nil {
		t.Fatal("NewChatView returned nil")
	}
	if cv.maxWidth != 80 {
		t.Errorf("maxWidth should be 80, got %d", cv.maxWidth)
	}
	if len(cv.entries) != 0 {
		t.Error("new ChatView should have no entries")
	}
}

func TestChatViewNewChatViewMinWidth(t *testing.T) {
	cv := NewChatView(10)
	if cv.maxWidth != 80 {
		t.Errorf("width < 40 should default to 80, got %d", cv.maxWidth)
	}
}

func TestChatViewAddEntry(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	if len(cv.entries) != 1 {
		t.Errorf("should have 1 entry, got %d", len(cv.entries))
	}
	if cv.entries[0].Timestamp.IsZero() {
		t.Error("AddEntry should set timestamp if zero")
	}
}

func TestChatViewAddEntryPreservesTimestamp(t *testing.T) {
	cv := NewChatView(80)
	now := time.Now().Add(-time.Hour)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello", Timestamp: now})
	if !cv.entries[0].Timestamp.Equal(now) {
		t.Error("AddEntry should preserve non-zero timestamp")
	}
}

func TestChatViewClear(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	cv.Clear()
	if len(cv.entries) != 0 {
		t.Error("Clear should remove all entries")
	}
}

func TestChatViewEntries(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	entries := cv.Entries()
	if len(entries) != 1 {
		t.Errorf("Entries should return 1 entry, got %d", len(entries))
	}
}

func TestChatViewSetMaxWidth(t *testing.T) {
	cv := NewChatView(80)
	cv.SetMaxWidth(120)
	if cv.maxWidth != 120 {
		t.Errorf("SetMaxWidth should update, got %d", cv.maxWidth)
	}
}

func TestChatViewSetMaxWidthMin(t *testing.T) {
	cv := NewChatView(80)
	cv.SetMaxWidth(10)
	if cv.maxWidth != 80 {
		t.Error("SetMaxWidth < 40 should default to 80")
	}
}

func TestChatViewSetShowTimestamps(t *testing.T) {
	cv := NewChatView(80)
	cv.SetShowTimestamps(true)
	if !cv.showTimestamps {
		t.Error("SetShowTimestamps should enable timestamps")
	}
}

func TestChatViewRender(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	result := cv.Render()
	if !strings.Contains(result, "hello") {
		t.Errorf("Render should contain entry content, got %q", result)
	}
}

func TestChatViewRenderEmpty(t *testing.T) {
	cv := NewChatView(80)
	result := cv.Render()
	if result != "" {
		t.Errorf("Render of empty ChatView should be empty, got %q", result)
	}
}

func TestChatViewRenderLast(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "first"})
	cv.AddEntry(ChatEntry{Role: "assistant", Content: "second"})
	result := cv.RenderLast(1)
	if strings.Contains(result, "first") {
		t.Error("RenderLast(1) should not include first entry")
	}
	if !strings.Contains(result, "second") {
		t.Error("RenderLast(1) should include last entry")
	}
}

func TestChatViewRenderLastZero(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	result := cv.RenderLast(0)
	if !strings.Contains(result, "hello") {
		t.Error("RenderLast(0) should render all")
	}
}

func TestChatViewRenderLastNegative(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	result := cv.RenderLast(-1)
	if !strings.Contains(result, "hello") {
		t.Error("RenderLast(-1) should render all")
	}
}

func TestChatViewRenderLastExceedsEntries(t *testing.T) {
	cv := NewChatView(80)
	cv.AddEntry(ChatEntry{Role: "user", Content: "hello"})
	result := cv.RenderLast(100)
	if !strings.Contains(result, "hello") {
		t.Error("RenderLast(100) with 1 entry should render that entry")
	}
}

func TestChatViewRenderUserMessage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderUserMessage(r, ChatEntry{Role: "user", Content: "hello"})
	s := r.BufferString()
	if !strings.Contains(s, "You") {
		t.Error("User message should contain 'You'")
	}
	if !strings.Contains(s, "hello") {
		t.Error("User message should contain content")
	}
}

func TestChatViewRenderAssistantMessage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderAssistantMessage(r, ChatEntry{Role: "assistant", Content: "I can help"})
	s := r.BufferString()
	if !strings.Contains(s, "Assistant") {
		t.Error("Assistant message should contain 'Assistant'")
	}
	if !strings.Contains(s, "I can help") {
		t.Error("Assistant message should contain content")
	}
}

func TestChatViewRenderAssistantMessageWithUsage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderAssistantMessage(r, ChatEntry{
		Role:    "assistant",
		Content: "helping",
		Usage:   &agent.ProviderUsage{InputTokens: 10, OutputTokens: 20, TotalTokens: 30},
	})
	s := r.BufferString()
	if !strings.Contains(s, "10") {
		t.Error("Should contain input tokens")
	}
	if !strings.Contains(s, "20") {
		t.Error("Should contain output tokens")
	}
}

func TestChatViewRenderToolMessage(t *testing.T) {
	for _, status := range []string{"running", "success", "error"} {
		cv := NewChatView(80)
		r := NewRenderer()
		cv.renderToolMessage(r, ChatEntry{
			Role:     "tool",
			Content:  "output",
			ToolName: "bash",
			Status:   status,
		})
		s := r.BufferString()
		if !strings.Contains(s, "bash") {
			t.Errorf("Tool message (%s) should contain tool name", status)
		}
	}
}

func TestChatViewRenderSystemMessage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderSystemMessage(r, ChatEntry{Role: "system", Content: "system msg"})
	s := r.BufferString()
	if !strings.Contains(s, "system msg") {
		t.Error("System message should contain content")
	}
}

func TestChatViewRenderProgressMessage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderProgressMessage(r, ChatEntry{Role: "progress", Content: "working..."})
	s := r.BufferString()
	if !strings.Contains(s, "working...") {
		t.Error("Progress message should contain content")
	}
}

func TestChatViewRenderThinkingMessage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderThinkingMessage(r, ChatEntry{Role: "thinking", Content: "analyzing"})
	s := r.BufferString()
	if !strings.Contains(s, "Thinking") {
		t.Error("Thinking message should contain 'Thinking'")
	}
}

func TestChatViewRenderDefaultMessage(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()
	cv.renderDefaultMessage(r, ChatEntry{Role: "unknown", Content: "fallback"})
	s := r.BufferString()
	if !strings.Contains(s, "fallback") {
		t.Error("Default message should contain content")
	}
}

func TestChatViewRenderEntryAllRoles(t *testing.T) {
	cv := NewChatView(80)
	r := NewRenderer()

	roles := []string{"user", "assistant", "tool", "system", "progress", "thinking", "unknown"}
	for _, role := range roles {
		cv.RenderEntry(r, ChatEntry{Role: role, Content: "test", ToolName: "t", Status: "running"})
		s := r.BufferString()
		if s == "" {
			t.Errorf("RenderEntry for role %q should produce output", role)
		}
		r.ResetBuffer()
	}
}

func TestChatViewRenderToolCall(t *testing.T) {
	cv := NewChatView(80)
	result := cv.RenderToolCall("bash", "echo hello", "hello\nworld", false)
	if !strings.Contains(result, "bash") {
		t.Error("Tool call card should contain tool name")
	}
	if !strings.Contains(result, "success") {
		t.Error("Tool call card should contain status")
	}
	if !strings.Contains(result, "hello") {
		t.Error("Tool call card should contain output")
	}
}

func TestChatViewRenderToolCallError(t *testing.T) {
	cv := NewChatView(80)
	result := cv.RenderToolCall("bash", "bad", "error occurred", true)
	if !strings.Contains(result, "error") {
		t.Error("Error tool call card should show error status")
	}
}

func TestChatViewRenderToolCallLongOutput(t *testing.T) {
	cv := NewChatView(80)
	// Generate enough lines that WrapText produces more than 5 lines
	longOutput := ""
	for i := 0; i < 20; i++ {
		longOutput += fmt.Sprintf("this is output line number %d with some padding text\n", i)
	}
	result := cv.RenderToolCall("bash", "cmd", longOutput, false)
	if !strings.Contains(result, "more lines") {
		t.Error("Long output should be truncated with 'more lines' indicator")
	}
}

func TestChatViewRenderTypingEffect(t *testing.T) {
	cv := NewChatView(80)
	cv.RenderTypingEffect("hi", time.Millisecond)
}

func TestChatViewTimestampAutoSet(t *testing.T) {
	cv := NewChatView(80)
	before := time.Now()
	cv.AddEntry(ChatEntry{Role: "user", Content: "test"})
	after := time.Now()

	if cv.entries[0].Timestamp.Before(before) || cv.entries[0].Timestamp.After(after) {
		t.Error("Timestamp should be set to approximately now")
	}
}
