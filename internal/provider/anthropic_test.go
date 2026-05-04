package provider

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/tool"
)

// roundTripFunc is a helper for creating HTTP clients with custom handlers.
type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// newTestClient creates an HTTP client with a custom round tripper.
func newTestClient(handler roundTripFunc) *http.Client {
	return &http.Client{Transport: handler}
}

func TestNewAnthropicAdapter(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "claude-sonnet-4-20250514",
		BaseURL: "https://api.anthropic.com",
		APIKey:  "test-key",
	}

	tools := []tool.Definition{
		{
			Name:        "read_file",
			Description: "Read a file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	adapter := NewAnthropicAdapter(cfg, tools)
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if adapter.Name() != "claude-sonnet-4-20250514" {
		t.Errorf("expected name claude-sonnet-4-20250514, got %s", adapter.Name())
	}
}

func TestNewAnthropicAdapter_NilToolDefs(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:   "claude-sonnet-4-20250514",
		BaseURL: "https://api.anthropic.com",
		APIKey:  "test-key",
	}

	adapter := NewAnthropicAdapter(cfg, nil)
	if adapter == nil {
		t.Fatal("expected non-nil adapter")
	}
	if len(adapter.tools) != 0 {
		t.Errorf("expected 0 tools, got %d", len(adapter.tools))
	}
}

func TestAnthropicAdapter_Next_TextResponse(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:           "claude-sonnet-4-20250514",
		BaseURL:         "https://api.anthropic.com",
		APIKey:          "test-key",
		MaxOutputTokens: 4096,
	}

	tools := []tool.Definition{
		{
			Name:        "read_file",
			Description: "Read a file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	responseBody := `{
		"content": [
			{"type": "text", "text": "Hello, I can help you."}
		],
		"stop_reason": "end_turn",
		"usage": {
			"input_tokens": 10,
			"output_tokens": 5
		}
	}`

	adapter := NewAnthropicAdapter(cfg, tools)
	adapter.client = newTestClient(func(req *http.Request) (*http.Response, error) {
		// Verify request fields
		if req.Header.Get("x-api-key") != "test-key" {
			t.Error("expected x-api-key header")
		}
		if req.Header.Get("anthropic-version") != anthropicVersion {
			t.Error("expected anthropic-version header")
		}
		if !strings.Contains(req.URL.Path, "/v1/messages") {
			t.Errorf("expected /v1/messages path, got %s", req.URL.Path)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
			Header:     make(http.Header),
		}, nil
	})

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "assistant" {
		t.Errorf("expected type assistant, got %s", step.Type)
	}
	if step.Content != "Hello, I can help you." {
		t.Errorf("expected content 'Hello, I can help you.', got '%s'", step.Content)
	}
	if step.Diagnostics == nil || step.Diagnostics.StopReason != "end_turn" {
		t.Errorf("expected stop_reason to be end_turn, got %+v", step.Diagnostics)
	}
	if step.Usage == nil {
		t.Fatal("expected usage to be non-nil")
	}
	if step.Usage.InputTokens != 10 {
		t.Errorf("expected 10 input tokens, got %d", step.Usage.InputTokens)
	}
	if step.Usage.OutputTokens != 5 {
		t.Errorf("expected 5 output tokens, got %d", step.Usage.OutputTokens)
	}
	if step.Usage.Source != "anthropic" {
		t.Errorf("expected source 'anthropic', got '%s'", step.Usage.Source)
	}
}

func TestAnthropicAdapter_Next_ToolUseResponse(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:           "claude-sonnet-4-20250514",
		BaseURL:         "https://api.anthropic.com",
		AuthToken:       "test-token",
		MaxOutputTokens: 4096,
	}

	tools := []tool.Definition{
		{
			Name:        "read_file",
			Description: "Read a file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	responseBody := `{
		"content": [
			{"type": "text", "text": "Let me read that file for you."},
			{"type": "tool_use", "id": "toolu_abc123", "name": "read_file", "input": {"path": "/tmp/test.txt"}}
		],
		"stop_reason": "tool_use",
		"usage": {
			"input_tokens": 20,
			"output_tokens": 15
		}
	}`

	adapter := NewAnthropicAdapter(cfg, tools)
	adapter.client = newTestClient(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("expected Authorization header with Bearer token")
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
			Header:     make(http.Header),
		}, nil
	})

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Read /tmp/test.txt"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "tool_calls" {
		t.Errorf("expected type tool_calls, got %s", step.Type)
	}
	if len(step.Calls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(step.Calls))
	}
	if step.Calls[0].ID != "toolu_abc123" {
		t.Errorf("expected call ID toolu_abc123, got %s", step.Calls[0].ID)
	}
	if step.Calls[0].ToolName != "read_file" {
		t.Errorf("expected tool name read_file, got %s", step.Calls[0].ToolName)
	}
	if step.Diagnostics == nil || step.Diagnostics.StopReason != "tool_use" {
		t.Errorf("expected stop_reason to be tool_use, got %+v", step.Diagnostics)
	}
	if step.Content != "Let me read that file for you." {
		t.Errorf("expected content, got '%s'", step.Content)
	}
}

func TestAnthropicAdapter_Next_ThinkingBlock(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:           "claude-sonnet-4-20250514",
		BaseURL:         "https://api.anthropic.com",
		APIKey:          "test-key",
		MaxOutputTokens: 4096,
	}

	responseBody := `{
		"content": [
			{"type": "thinking", "thinking": "Let me analyze this..."},
			{"type": "text", "text": "Here is the answer."}
		],
		"stop_reason": "end_turn",
		"usage": {
			"input_tokens": 5,
			"output_tokens": 3
		}
	}`

	adapter := NewAnthropicAdapter(cfg, nil)
	adapter.client = newTestClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
			Header:     make(http.Header),
		}, nil
	})

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Think about this"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(step.ThinkingBlocks) != 1 {
		t.Fatalf("expected 1 thinking block, got %d", len(step.ThinkingBlocks))
	}
	if step.ThinkingBlocks[0].Type != "thinking" {
		t.Errorf("expected thinking type, got %s", step.ThinkingBlocks[0].Type)
	}
	if step.ThinkingBlocks[0].Content != "Let me analyze this..." {
		t.Errorf("expected thinking content, got %s", step.ThinkingBlocks[0].Content)
	}
}

func TestAnthropicAdapter_Next_HTTPError(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:           "claude-sonnet-4-20250514",
		BaseURL:         "https://api.anthropic.com",
		APIKey:          "test-key",
		MaxOutputTokens: 4096,
	}

	responseBody := `{
		"error": {
			"type": "invalid_request_error",
			"message": "Missing required field"
		}
	}`

	adapter := NewAnthropicAdapter(cfg, nil)
	adapter.client = newTestClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
			Header:     make(http.Header),
		}, nil
	})

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	_, err := adapter.Next(context.Background(), messages)
	if err == nil {
		t.Fatal("expected error for non-200 response")
	}
	if !strings.Contains(err.Error(), "Missing required field") {
		t.Errorf("expected error message, got: %v", err)
	}
}

func TestAnthropicAdapter_Next_MultipleToolCalls(t *testing.T) {
	cfg := &config.RuntimeConfig{
		Model:           "claude-sonnet-4-20250514",
		BaseURL:         "https://api.anthropic.com",
		APIKey:          "test-key",
		MaxOutputTokens: 4096,
	}

	responseBody := `{
		"content": [
			{"type": "tool_use", "id": "toolu_1", "name": "read_file", "input": {"path": "a.txt"}},
			{"type": "tool_use", "id": "toolu_2", "name": "list_files", "input": {"path": "."}}
		],
		"stop_reason": "tool_use",
		"usage": {
			"input_tokens": 50,
			"output_tokens": 30
		}
	}`

	adapter := NewAnthropicAdapter(cfg, nil)
	adapter.client = newTestClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
			Header:     make(http.Header),
		}, nil
	})

	messages := []agent.ChatMessage{
		{Role: "user", Content: "Read and list files"},
	}

	step, err := adapter.Next(context.Background(), messages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if step.Type != "tool_calls" {
		t.Errorf("expected tool_calls, got %s", step.Type)
	}
	if len(step.Calls) != 2 {
		t.Fatalf("expected 2 tool calls, got %d", len(step.Calls))
	}
	if step.Calls[0].ToolName != "read_file" {
		t.Errorf("expected read_file, got %s", step.Calls[0].ToolName)
	}
	if step.Calls[1].ToolName != "list_files" {
		t.Errorf("expected list_files, got %s", step.Calls[1].ToolName)
	}
}

func TestToAnthropicMessages(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
	}

	system, anthMsgs := toAnthropicMessages(messages)
	if system != "You are a helpful assistant." {
		t.Errorf("expected system message, got '%s'", system)
	}
	if len(anthMsgs) != 2 {
		t.Fatalf("expected 2 anthropic messages, got %d", len(anthMsgs))
	}
	if anthMsgs[0].Role != "user" {
		t.Errorf("expected user role, got %s", anthMsgs[0].Role)
	}
	if anthMsgs[1].Role != "assistant" {
		t.Errorf("expected assistant role, got %s", anthMsgs[1].Role)
	}
}

func TestToAnthropicMessages_UserWithToolUseID(t *testing.T) {
	// The toAnthropicMessages function checks for ToolUseID on user messages
	// to create tool_result content blocks (for external tool results).
	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
		{
			Role:      "user",
			ToolUseID: "toolu_123",
			Content:   "file content here",
		},
	}

	_, anthMsgs := toAnthropicMessages(messages)
	if len(anthMsgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(anthMsgs))
	}
	// Second message should have tool_result content block
	toolResultMsg := anthMsgs[1]
	if toolResultMsg.Role != "user" {
		t.Errorf("expected user role, got %s", toolResultMsg.Role)
	}
	foundToolResult := false
	for _, block := range toolResultMsg.Content {
		if block.Type == "tool_result" {
			foundToolResult = true
			if block.ToolUseID != "toolu_123" {
				t.Errorf("expected tool_use_id toolu_123, got %s", block.ToolUseID)
			}
		}
	}
	if !foundToolResult {
		t.Error("expected to find tool_result content block")
	}
}

func TestToAnthropicMessages_AssistantWithToolUse(t *testing.T) {
	messages := []agent.ChatMessage{
		{Role: "user", Content: "Hello"},
		{
			Role:      "assistant",
			ToolName:  "read_file",
			ToolUseID: "toolu_456",
			Input:     []byte(`{"path": "test.txt"}`),
			Content:   "Let me read that",
		},
	}

	_, anthMsgs := toAnthropicMessages(messages)
	if len(anthMsgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(anthMsgs))
	}

	assistMsg := anthMsgs[1]
	if assistMsg.Role != "assistant" {
		t.Errorf("expected assistant role, got %s", assistMsg.Role)
	}
	if len(assistMsg.Content) != 2 {
		t.Fatalf("expected 2 content blocks, got %d", len(assistMsg.Content))
	}
	if assistMsg.Content[0].Type != "text" {
		t.Errorf("expected text block, got %s", assistMsg.Content[0].Type)
	}
	if assistMsg.Content[1].Type != "tool_use" {
		t.Errorf("expected tool_use block, got %s", assistMsg.Content[1].Type)
	}
	if assistMsg.Content[1].Name != "read_file" {
		t.Errorf("expected read_file, got %s", assistMsg.Content[1].Name)
	}
}

func TestNormalizedUsage(t *testing.T) {
	usage := &anthropicUsage{
		InputTokens:  10,
		OutputTokens: 5,
	}
	result := convertUsage(usage)
	if result == nil {
		t.Fatal("expected non-nil usage")
	}
	if result.TotalTokens != 15 {
		t.Errorf("expected total 15, got %d", result.TotalTokens)
	}
	if result.Source != "anthropic" {
		t.Errorf("expected source anthropic, got %s", result.Source)
	}
}

func TestNormalizedUsage_Nil(t *testing.T) {
	result := convertUsage(nil)
	if result != nil {
		t.Errorf("expected nil, got %+v", result)
	}
}

func TestShouldRetry(t *testing.T) {
	tests := []struct {
		status   int
		expected bool
	}{
		{200, false},
		{400, false},
		{429, true},
		{500, true},
		{502, true},
		{503, true},
		{404, false},
	}
	for _, tt := range tests {
		if got := shouldRetry(tt.status); got != tt.expected {
			t.Errorf("shouldRetry(%d): expected %v, got %v", tt.status, tt.expected, got)
		}
	}
}

func TestParseRetryAfterMs(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"", 0},
		{"5", 5000},
		{"10", 10000},
	}
	for _, tt := range tests {
		result := parseRetryAfterMs(tt.input)
		if result != tt.expected {
			t.Errorf("parseRetryAfterMs(%q): expected %d, got %d", tt.input, tt.expected, result)
		}
	}
}
