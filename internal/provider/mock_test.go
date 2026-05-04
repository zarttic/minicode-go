package provider

import (
	"context"
	"testing"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/tool"
)

func TestNewMockAdapter(t *testing.T) {
	adapter := NewMockAdapter("test", []agent.AgentStep{
		{Type: "assistant", Content: "response1"},
		{Type: "assistant", Content: "response2"},
	})
	if adapter.Name() != "test" {
		t.Errorf("expected name 'test', got '%s'", adapter.Name())
	}
	if len(adapter.responses) != 2 {
		t.Errorf("expected 2 responses, got %d", len(adapter.responses))
	}
}

func TestMockAdapter_Next(t *testing.T) {
	responses := []agent.AgentStep{
		{Type: "assistant", Content: "Hello!"},
		{Type: "tool_calls", Calls: []agent.ToolCall{
			{ID: "call-1", ToolName: "read_file", Input: []byte(`{"path": "test.txt"}`)},
		}},
		{Type: "assistant", Content: "Done."},
	}

	adapter := NewMockAdapter("test-mock", nil)
	adapter.responses = responses

	// First call
	step, err := adapter.Next(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "assistant" || step.Content != "Hello!" {
		t.Errorf("expected Hello! response, got %+v", step)
	}

	// Second call (tool_calls)
	step, err = adapter.Next(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "tool_calls" {
		t.Errorf("expected tool_calls, got %s", step.Type)
	}
	if len(step.Calls) != 1 || step.Calls[0].ToolName != "read_file" {
		t.Errorf("expected read_file call, got %+v", step.Calls)
	}

	// Third call
	step, err = adapter.Next(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Content != "Done." {
		t.Errorf("expected Done., got %s", step.Content)
	}

	// Fourth call - exhausted
	step, err = adapter.Next(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "assistant" {
		t.Errorf("expected assistant, got %s", step.Type)
	}
}

func TestMockAdapter_Reset(t *testing.T) {
	adapter := NewMockAdapter("test", []agent.AgentStep{
		{Type: "assistant", Content: "r1"},
		{Type: "assistant", Content: "r2"},
	})

	// Consume responses
	adapter.Next(context.Background(), nil)
	adapter.Next(context.Background(), nil)
	if adapter.index != 2 {
		t.Errorf("expected index 2, got %d", adapter.index)
	}

	adapter.Reset()
	if adapter.index != 0 {
		t.Errorf("expected index 0 after reset, got %d", adapter.index)
	}

	// Should get first response again
	step, err := adapter.Next(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Content != "r1" {
		t.Errorf("expected r1 after reset, got %s", step.Content)
	}
}

func TestMockAdapter_AddResponse(t *testing.T) {
	adapter := NewMockAdapter("test", nil)
	adapter.AddResponse("Hello")
	adapter.AddResponse("World")

	if len(adapter.responses) != 2 {
		t.Errorf("expected 2 responses, got %d", len(adapter.responses))
	}

	adapter.AddToolCallResponse("bash", `{"command": "ls"}`)
	if len(adapter.responses) != 3 {
		t.Errorf("expected 3 responses, got %d", len(adapter.responses))
	}
	if adapter.responses[2].Type != "tool_calls" {
		t.Errorf("expected tool_calls, got %s", adapter.responses[2].Type)
	}
}

func TestNewSmartMockAdapter(t *testing.T) {
	adapter := NewSmartMockAdapter("smart-test")
	if adapter.Name() != "smart-test" {
		t.Errorf("expected name 'smart-test', got '%s'", adapter.Name())
	}
}

func TestSmartMockAdapter_Next_ToolsCommand(t *testing.T) {
	adapter := NewSmartMockAdapter("smart")

	messages := []agent.ChatMessage{
		{Role: "user", Content: "/tools"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "assistant" {
		t.Errorf("expected assistant, got %s", step.Type)
	}
	if step.Content == "" {
		t.Error("expected non-empty content")
	}
}

func TestSmartMockAdapter_Next_ReadCommand(t *testing.T) {
	adapter := NewSmartMockAdapter("smart")

	messages := []agent.ChatMessage{
		{Role: "user", Content: "/read test.txt"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "tool_calls" {
		t.Errorf("expected tool_calls, got %s", step.Type)
	}
	if len(step.Calls) != 1 || step.Calls[0].ToolName != "read_file" {
		t.Errorf("expected read_file call, got %+v", step.Calls)
	}
}

func TestSmartMockAdapter_Next_ToolResult(t *testing.T) {
	adapter := NewSmartMockAdapter("smart")

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Read file"},
		{Role: "assistant_tool_call", ToolName: "read_file", ToolUseID: "t1", Input: []byte(`{"path": "x"}`)},
		{Role: "tool_result", ToolUseID: "t1", ToolName: "read_file", Content: "file output"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "assistant" {
		t.Errorf("expected assistant, got %s", step.Type)
	}
	if step.Content != "File content:\n\nfile output" {
		t.Errorf("expected file content response, got '%s'", step.Content)
	}
}

func TestSmartMockAdapter_Next_ToolResultListFiles(t *testing.T) {
	adapter := NewSmartMockAdapter("smart")

	messages := []agent.ChatMessage{
		{Role: "assistant_tool_call", ToolName: "list_files", ToolUseID: "t1", Input: []byte(`{}`)},
		{Role: "tool_result", ToolUseID: "t1", ToolName: "list_files", Content: "file1.go\nfile2.go"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "assistant" {
		t.Errorf("expected assistant, got %s", step.Type)
	}
	if step.Content != "Directory content:\n\nfile1.go\nfile2.go" {
		t.Errorf("expected directory content response, got '%s'", step.Content)
	}
}

func TestLastUserMessage(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "assistant", Content: "Hi"},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "How can I help?"},
	}

	result := LastUserMessage(messages)
	if result != "Hello" {
		t.Errorf("expected Hello, got '%s'", result)
	}
}

func TestLastUserMessage_Empty(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "assistant", Content: "Hi"},
	}

	result := LastUserMessage(messages)
	if result != "" {
		t.Errorf("expected empty string, got '%s'", result)
	}
}

func TestLastToolResult(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
		{Role: "tool_result", ToolUseID: "t1", Content: "result1"},
		{Role: "user", Content: "Again"},
	}

	result := LastToolResult(messages)
	if result == nil || result.Content != "result1" {
		t.Errorf("expected result1, got %+v", result)
	}
}

func TestLastToolResult_None(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	result := LastToolResult(messages)
	if result != nil {
		t.Errorf("expected nil, got %+v", result)
	}
}

func TestExtractLatestAssistantCall(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "assistant_tool_call", ToolName: "read_file", ToolUseID: "t1"},
		{Role: "tool_result", ToolUseID: "t1"},
		{Role: "assistant_tool_call", ToolName: "write_file", ToolUseID: "t2"},
	}

	result := ExtractLatestAssistantCall(messages)
	if result != "write_file" {
		t.Errorf("expected write_file, got '%s'", result)
	}
}

func TestExtractLatestAssistantCall_None(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	result := ExtractLatestAssistantCall(messages)
	if result != "" {
		t.Errorf("expected empty, got '%s'", result)
	}
}

func TestNewMockAdapterWithRegistry(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "test-model",
		BaseURL: "https://example.com",
	}

	registry := tool.NewRegistry()
	adapter, err := NewAdapter(cfg, registry)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if adapter.Name() != "test-model" {
		t.Errorf("expected name test-model, got '%s'", adapter.Name())
	}
}
