package agent

import (
	"encoding/json"
	"testing"
)

func TestProviderUsageJSON(t *testing.T) {
	usage := ProviderUsage{
		InputTokens:  100,
		OutputTokens: 200,
		TotalTokens:  300,
		Source:       "cache",
	}

	data, err := json.Marshal(usage)
	if err != nil {
		t.Fatalf("marshal ProviderUsage: %v", err)
	}

	var decoded ProviderUsage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ProviderUsage: %v", err)
	}

	if decoded.InputTokens != 100 {
		t.Errorf("InputTokens: got %d, want 100", decoded.InputTokens)
	}
	if decoded.OutputTokens != 200 {
		t.Errorf("OutputTokens: got %d, want 200", decoded.OutputTokens)
	}
	if decoded.Source != "cache" {
		t.Errorf("Source: got %s, want cache", decoded.Source)
	}
}

func TestThinkingBlockJSON(t *testing.T) {
	block := ThinkingBlock{
		Type:    "thinking",
		Content: "reasoning...",
	}

	data, err := json.Marshal(block)
	if err != nil {
		t.Fatalf("marshal ThinkingBlock: %v", err)
	}

	var decoded ThinkingBlock
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ThinkingBlock: %v", err)
	}

	if decoded.Type != "thinking" {
		t.Errorf("Type: got %s, want thinking", decoded.Type)
	}
	if decoded.Content != "reasoning..." {
		t.Errorf("Content: got %s, want reasoning...", decoded.Content)
	}
}

func TestChatMessageJSON(t *testing.T) {
	msg := ChatMessage{
		Role:      "user",
		Content:   "hello",
		Timestamp: 12345,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal ChatMessage: %v", err)
	}

	var decoded ChatMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ChatMessage: %v", err)
	}

	if decoded.Role != "user" {
		t.Errorf("Role: got %s, want user", decoded.Role)
	}
	if decoded.Content != "hello" {
		t.Errorf("Content: got %s, want hello", decoded.Content)
	}
	if decoded.Timestamp != 12345 {
		t.Errorf("Timestamp: got %d, want 12345", decoded.Timestamp)
	}
}

func TestChatMessageWithToolCall(t *testing.T) {
	input := json.RawMessage(`{"path": "/tmp/file.txt"}`)
	msg := ChatMessage{
		Role:      "assistant_tool_call",
		ToolUseID: "call_001",
		ToolName:  "read_file",
		Input:     input,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal ChatMessage with tool call: %v", err)
	}

	var decoded ChatMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ChatMessage with tool call: %v", err)
	}

	if decoded.ToolUseID != "call_001" {
		t.Errorf("ToolUseID: got %s, want call_001", decoded.ToolUseID)
	}
	if decoded.ToolName != "read_file" {
		t.Errorf("ToolName: got %s, want read_file", decoded.ToolName)
	}
	// JSON may not preserve exact whitespace; verify by re-parsing
	var gotMap, wantMap map[string]interface{}
	json.Unmarshal(decoded.Input, &gotMap)
	json.Unmarshal(input, &wantMap)
	if gotMap["path"] != wantMap["path"] {
		t.Errorf("Input path: got %v, want %v", gotMap["path"], wantMap["path"])
	}
}

func TestChatMessageWithUsage(t *testing.T) {
	usage := &ProviderUsage{
		InputTokens:  50,
		OutputTokens: 100,
		TotalTokens:  150,
		Source:       "api",
	}
	msg := ChatMessage{
		Role:    "assistant",
		Content: "done",
		Usage:   usage,
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal ChatMessage with usage: %v", err)
	}

	var decoded ChatMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ChatMessage with usage: %v", err)
	}

	if decoded.Usage == nil {
		t.Fatal("Usage is nil after round-trip")
	}
	if decoded.Usage.TotalTokens != 150 {
		t.Errorf("Usage.TotalTokens: got %d, want 150", decoded.Usage.TotalTokens)
	}
}

func TestToolCallJSON(t *testing.T) {
	tc := ToolCall{
		ID:       "tc_001",
		ToolName: "bash",
		Input:    json.RawMessage(`{"command": "ls"}`),
	}

	data, err := json.Marshal(tc)
	if err != nil {
		t.Fatalf("marshal ToolCall: %v", err)
	}

	var decoded ToolCall
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ToolCall: %v", err)
	}

	if decoded.ID != "tc_001" {
		t.Errorf("ID: got %s, want tc_001", decoded.ID)
	}
	if decoded.ToolName != "bash" {
		t.Errorf("ToolName: got %s, want bash", decoded.ToolName)
	}
}

func TestAgentStepJSON(t *testing.T) {
	step := AgentStep{
		Type:    "assistant",
		Content: "Hello!",
	}

	data, err := json.Marshal(step)
	if err != nil {
		t.Fatalf("marshal AgentStep: %v", err)
	}

	var decoded AgentStep
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal AgentStep: %v", err)
	}

	if decoded.Type != "assistant" {
		t.Errorf("Type: got %s, want assistant", decoded.Type)
	}
	if decoded.Content != "Hello!" {
		t.Errorf("Content: got %s, want Hello!", decoded.Content)
	}
}

func TestCompressionResultJSON(t *testing.T) {
	cr := CompressionResult{
		Messages:     []ChatMessage{{Role: "user", Content: "summarized"}},
		Summary:      ChatMessage{Role: "context_summary", Content: "summary"},
		RemovedCount: 5,
		TokensBefore: 1000,
		TokensAfter:  500,
	}

	data, err := json.Marshal(cr)
	if err != nil {
		t.Fatalf("marshal CompressionResult: %v", err)
	}

	var decoded CompressionResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal CompressionResult: %v", err)
	}

	if decoded.RemovedCount != 5 {
		t.Errorf("RemovedCount: got %d, want 5", decoded.RemovedCount)
	}
	if decoded.TokensBefore != 1000 {
		t.Errorf("TokensBefore: got %d, want 1000", decoded.TokensBefore)
	}
}

func TestContextStatsJSON(t *testing.T) {
	stats := ContextStats{
		TotalTokens:         8000,
		MaxTokens:           10000,
		UsagePercent:        80.0,
		WarningLevel:        "warning",
		ToolResultTokens:    500,
		EstimatedTailTokens: 500,
	}

	data, err := json.Marshal(stats)
	if err != nil {
		t.Fatalf("marshal ContextStats: %v", err)
	}

	var decoded ContextStats
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal ContextStats: %v", err)
	}

	if decoded.UsagePercent != 80.0 {
		t.Errorf("UsagePercent: got %f, want 80.0", decoded.UsagePercent)
	}
	if decoded.WarningLevel != "warning" {
		t.Errorf("WarningLevel: got %s, want warning", decoded.WarningLevel)
	}
}
