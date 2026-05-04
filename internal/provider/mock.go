package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/minicode/minicode-go/internal/agent"
)

// MockAdapter is a test double that returns canned responses.
// It implements agent.ModelAdapter for testing purposes.
type MockAdapter struct {
	name      string
	responses []agent.AgentStep
	index     int
}

// NewMockAdapter creates a mock adapter with predefined responses.
func NewMockAdapter(name string, responses []agent.AgentStep) *MockAdapter {
	return &MockAdapter{
		name:      name,
		responses: responses,
	}
}

// AddResponse adds a text response to the mock adapter.
func (m *MockAdapter) AddResponse(content string) {
	m.responses = append(m.responses, agent.AgentStep{
		Type:    "assistant",
		Content: content,
	})
}

// AddToolCallResponse adds a tool call response to the mock adapter.
func (m *MockAdapter) AddToolCallResponse(toolName string, inputJSON string) {
	m.responses = append(m.responses, agent.AgentStep{
		Type: "tool_calls",
		Calls: []agent.ToolCall{
			{
				ID:       fmt.Sprintf("mock-%d", len(m.responses)),
				ToolName: toolName,
				Input:    []byte(inputJSON),
			},
		},
	})
}

// Name returns the mock adapter name.
func (m *MockAdapter) Name() string {
	return m.name
}

// Next returns the next canned response.
func (m *MockAdapter) Next(ctx context.Context, messages []agent.ChatMessage) (*agent.AgentStep, error) {
	if m.index >= len(m.responses) {
		return &agent.AgentStep{
			Type:    "assistant",
			Content: fmt.Sprintf("[MockAdapter %s] no more canned responses (total: %d)", m.name, len(m.responses)),
		}, nil
	}
	step := m.responses[m.index]
	m.index++
	return &step, nil
}

// Reset resets the response index back to 0.
func (m *MockAdapter) Reset() {
	m.index = 0
}

// LastUserMessage extracts the last user message from the message list.
func LastUserMessage(messages []agent.ChatMessage) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return messages[i].Content
		}
	}
	return ""
}

// LastToolResult extracts the last tool_result message from the message list.
func LastToolResult(messages []agent.ChatMessage) *agent.ChatMessage {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "tool_result" {
			return &messages[i]
		}
	}
	return nil
}

// ExtractLatestAssistantCall extracts the tool name of the most recent assistant tool call.
func ExtractLatestAssistantCall(messages []agent.ChatMessage) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "assistant_tool_call" {
			return messages[i].ToolName
		}
	}
	return ""
}

// SmartMockAdapter is a mock adapter that responds based on message content.
// It provides basic command handling similar to the TypeScript MockModelAdapter.
type SmartMockAdapter struct {
	name string
}

// NewSmartMockAdapter creates a smart mock that reacts to commands.
func NewSmartMockAdapter(name string) *SmartMockAdapter {
	return &SmartMockAdapter{name: name}
}

// Name returns the adapter name.
func (s *SmartMockAdapter) Name() string {
	return s.name
}

// Next generates a response based on the current message history.
func (s *SmartMockAdapter) Next(ctx context.Context, messages []agent.ChatMessage) (*agent.AgentStep, error) {
	toolMsg := LastToolResult(messages)
	if toolMsg != nil {
		lastCall := ExtractLatestAssistantCall(messages)
		switch lastCall {
		case "list_files":
			return &agent.AgentStep{
				Type:    "assistant",
				Content: "Directory content:\n\n" + toolMsg.Content,
			}, nil
		case "read_file":
			return &agent.AgentStep{
				Type:    "assistant",
				Content: "File content:\n\n" + toolMsg.Content,
			}, nil
		case "write_file", "edit_file":
			return &agent.AgentStep{
				Type:    "assistant",
				Content: toolMsg.Content,
			}, nil
		default:
			return &agent.AgentStep{
				Type:    "assistant",
				Content: "I got the tool result:\n\n" + toolMsg.Content,
			}, nil
		}
	}

	userText := strings.TrimSpace(LastUserMessage(messages))

	switch {
	case userText == "/tools":
		return &agent.AgentStep{
			Type:    "assistant",
			Content: "Available tools: ask_user, list_files, grep_files, read_file, write_file, edit_file, run_command",
		}, nil

	case strings.HasPrefix(userText, "/ls"):
		dir := strings.TrimSpace(strings.TrimPrefix(userText, "/ls"))
		input := "{}"
		if dir != "" {
			input = fmt.Sprintf(`{"path": "%s"}`, dir)
		}
		return &agent.AgentStep{
			Type: "tool_calls",
			Calls: []agent.ToolCall{{
				ID:       "mock-list",
				ToolName: "list_files",
				Input:    json.RawMessage(input),
			}},
		}, nil

	case strings.HasPrefix(userText, "/read "):
		path := strings.TrimSpace(strings.TrimPrefix(userText, "/read "))
		return &agent.AgentStep{
			Type: "tool_calls",
			Calls: []agent.ToolCall{{
				ID:       "mock-read",
				ToolName: "read_file",
				Input:    json.RawMessage(fmt.Sprintf(`{"path": "%s"}`, path)),
			}},
		}, nil

	default:
		return &agent.AgentStep{
			Type: "assistant",
			Content: strings.Join([]string{
				"This is a minimal skeleton version.",
				"Try:",
				"/tools, /ls, /read <file>",
			}, "\n"),
		}, nil
	}
}
