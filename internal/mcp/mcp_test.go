package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/minicode/minicode-go/internal/tool"
)

// mockClient is a test double for the Client interface.
type mockClient struct {
	connected bool
	tools     []ToolDescriptor
	toolCalls map[string]json.RawMessage
}

func newMockClient() *mockClient {
	return &mockClient{
		tools: []ToolDescriptor{
			{
				Name:        "test_tool",
				Description: "A test tool",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"input": map[string]interface{}{"type": "string"},
					},
				},
			},
		},
		toolCalls: make(map[string]json.RawMessage),
	}
}

func (m *mockClient) Connect(ctx context.Context) error {
	m.connected = true
	return nil
}

func (m *mockClient) Disconnect() error {
	m.connected = false
	return nil
}

func (m *mockClient) ListTools(ctx context.Context) ([]ToolDescriptor, error) {
	return m.tools, nil
}

func (m *mockClient) CallTool(ctx context.Context, name string, arguments json.RawMessage) (*tool.Result, error) {
	m.toolCalls[name] = arguments
	return &tool.Result{Ok: true, Output: "test result"}, nil
}

func (m *mockClient) IsConnected() bool {
	return m.connected
}

func TestMockClient_Connect(t *testing.T) {
	c := newMockClient()
	if c.IsConnected() {
		t.Fatal("expected not connected initially")
	}
	if err := c.Connect(context.Background()); err != nil {
		t.Fatalf("Connect error: %v", err)
	}
	if !c.IsConnected() {
		t.Fatal("expected connected after Connect")
	}
}

func TestMockClient_Disconnect(t *testing.T) {
	c := newMockClient()
	c.Connect(context.Background())
	if err := c.Disconnect(); err != nil {
		t.Fatalf("Disconnect error: %v", err)
	}
	if c.IsConnected() {
		t.Fatal("expected not connected after Disconnect")
	}
}

func TestMockClient_ListTools(t *testing.T) {
	c := newMockClient()
	tools, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools error: %v", err)
	}
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}
	if tools[0].Name != "test_tool" {
		t.Errorf("expected test_tool, got %s", tools[0].Name)
	}
}

func TestMockClient_CallTool(t *testing.T) {
	c := newMockClient()
	input := json.RawMessage(`{"input": "hello"}`)
	result, err := c.CallTool(context.Background(), "test_tool", input)
	if err != nil {
		t.Fatalf("CallTool error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if !result.Ok {
		t.Error("expected Ok=true")
	}
	if result.Output != "test result" {
		t.Errorf("expected 'test result', got %q", result.Output)
	}
}

func TestToolDescriptor_JSON(t *testing.T) {
	td := ToolDescriptor{
		Name:        "my_tool",
		Description: "Does things",
		InputSchema: map[string]interface{}{
			"type": "object",
		},
	}

	data, err := json.Marshal(td)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded ToolDescriptor
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Name != "my_tool" {
		t.Errorf("expected my_tool, got %s", decoded.Name)
	}
	if decoded.Description != "Does things" {
		t.Errorf("expected 'Does things', got %s", decoded.Description)
	}
}
