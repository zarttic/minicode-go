package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/minicode/minicode-go/internal/goal"
	"github.com/minicode/minicode-go/internal/permission"
	"github.com/minicode/minicode-go/internal/tool"
)

// mockProvider is a ModelAdapter for testing the agent loop
type mockProvider struct {
	steps   []*AgentStep
	callIdx int
}

func (m *mockProvider) Next(ctx context.Context, messages []ChatMessage) (*AgentStep, error) {
	if m.callIdx >= len(m.steps) {
		return nil, nil
	}
	step := m.steps[m.callIdx]
	m.callIdx++
	return step, nil
}

func (m *mockProvider) Name() string {
	return "mock-model"
}

// newMockTool creates a simple tool that returns a fixed output
func newMockTool(name string, output string, ok bool) tool.Definition {
	return tool.Definition{
		Name:        name,
		Description: "a mock tool",
		InputSchema: map[string]interface{}{},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx tool.Context) (*tool.Result, error) {
			return &tool.Result{Ok: ok, Output: output}, nil
		},
	}
}

func TestRunAgentTurn_SingleAssistant(t *testing.T) {
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type:    "assistant",
				Content: "Hello, I can help you.",
			},
		},
	}

	reg := tool.NewRegistry()
	var gotContent string
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "Hi"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		ModelName: "test-model",
		OnAssistantMessage: func(content string) {
			gotContent = content
		},
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	if gotContent != "Hello, I can help you." {
		t.Errorf("OnAssistantMessage content: got %q, want %q", gotContent, "Hello, I can help you.")
	}

	if len(result) < 2 {
		t.Fatalf("expected at least 2 messages (user + assistant), got %d", len(result))
	}

	// Find the last assistant message
	var lastAssistant *ChatMessage
	for i := len(result) - 1; i >= 0; i-- {
		if result[i].Role == "assistant" {
			lastAssistant = &result[i]
			break
		}
	}
	if lastAssistant == nil {
		t.Fatal("no assistant message in result")
	}
	if lastAssistant.Content != "Hello, I can help you." {
		t.Errorf("assistant content: got %q, want %q", lastAssistant.Content, "Hello, I can help you.")
	}
}

func TestRunAgentTurn_ToolCallThenAssistant(t *testing.T) {
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "call_1", ToolName: "bash", Input: json.RawMessage(`{"command":"echo hello"}`)},
				},
				Content: "Running command...",
				Kind:    "progress",
			},
			{
				Type:    "assistant",
				Content: "Done! The output was hello.",
			},
		},
	}

	reg := tool.NewRegistry()
	reg.Register(newMockTool("bash", "hello", true))

	var toolStartCalled bool
	var toolResultCalled bool
	var progressContent string
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "run a command"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		OnToolStart: func(toolName string, input json.RawMessage) {
			toolStartCalled = true
			if toolName != "bash" {
				t.Errorf("OnToolStart toolName: got %s, want bash", toolName)
			}
		},
		OnToolResult: func(toolName string, output string, isError bool) {
			toolResultCalled = true
			if output != "hello" {
				t.Errorf("OnToolResult output: got %s, want hello", output)
			}
		},
		OnProgressMessage: func(content string) {
			progressContent = content
		},
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	if !toolStartCalled {
		t.Error("OnToolStart was not called")
	}
	if !toolResultCalled {
		t.Error("OnToolResult was not called")
	}
	if progressContent != "Running command..." {
		t.Errorf("progress content: got %q, want %q", progressContent, "Running command...")
	}

	// Check that tool_call and tool_result messages are in the result
	hasToolCall := false
	hasToolResult := false
	for _, msg := range result {
		if msg.Role == "assistant_tool_call" {
			hasToolCall = true
		}
		if msg.Role == "tool_result" {
			hasToolResult = true
			if msg.ToolUseID != "call_1" {
				t.Errorf("tool_result ToolUseID: got %s, want call_1", msg.ToolUseID)
			}
		}
	}
	if !hasToolCall {
		t.Error("missing assistant_tool_call message in result")
	}
	if !hasToolResult {
		t.Error("missing tool_result message in result")
	}
}

func TestRunAgentTurn_ProgressContinuation(t *testing.T) {
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type:    "assistant",
				Content: "Let me check...",
				Kind:    "progress",
			},
			{
				Type:    "assistant",
				Content: "Here is the answer.",
			},
		},
	}

	reg := tool.NewRegistry()
	var progressCalled int
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "question"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		OnProgressMessage: func(content string) {
			progressCalled++
		},
	}

	_, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	if progressCalled != 1 {
		t.Errorf("OnProgressMessage called %d times, want 1", progressCalled)
	}
}

func TestRunAgentTurn_ToolWithError(t *testing.T) {
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "call_err", ToolName: "bad_tool", Input: json.RawMessage(`{}`)},
				},
			},
			{
				Type:    "assistant",
				Content: "The tool failed.",
			},
		},
	}

	reg := tool.NewRegistry()
	reg.Register(newMockTool("bad_tool", "error output", false))

	var gotIsError bool
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "do it"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		OnToolResult: func(toolName, output string, isError bool) {
			gotIsError = isError
		},
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	if !gotIsError {
		t.Error("expected OnToolResult isError=true")
	}

	// Check that the tool_result message shows the error
	found := false
	for _, msg := range result {
		if msg.Role == "tool_result" && msg.ToolName == "bad_tool" {
			found = true
			if !msg.IsError {
				t.Error("expected tool_result IsError=true")
			}
		}
	}
	if !found {
		t.Error("tool_result message not found in result")
	}
}

func TestRunAgentTurn_ContentWithNoCalls(t *testing.T) {
	// When tool_calls type includes content but no actual calls, return immediately
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type:    "tool_calls",
				Content: "Something happened",
				// No Calls
			},
		},
	}

	reg := tool.NewRegistry()
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 10,
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	// Should contain the user message, the assistant content, and nothing else
	found := false
	for _, msg := range result {
		if msg.Role == "assistant" && msg.Content == "Something happened" {
			found = true
		}
	}
	if !found {
		t.Error("expected assistant content message in result")
	}
}

func TestRunAgentTurn_MaxStepsReached(t *testing.T) {
	// Provider always returns tool_calls to exhaust max steps
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "c1", ToolName: "bash", Input: json.RawMessage(`{}`)},
				},
			},
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "c2", ToolName: "bash", Input: json.RawMessage(`{}`)},
				},
			},
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "c3", ToolName: "bash", Input: json.RawMessage(`{}`)},
				},
			},
		},
	}

	reg := tool.NewRegistry()
	reg.Register(newMockTool("bash", "ok", true))

	var assistantMessages []string
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "keep going"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 2,
		OnAssistantMessage: func(content string) {
			assistantMessages = append(assistantMessages, content)
		},
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	// Should have a max-steps-reached message
	if len(assistantMessages) == 0 {
		t.Fatal("expected OnAssistantMessage to be called with max steps message")
	}

	lastMsg := assistantMessages[len(assistantMessages)-1]
	if lastMsg == "" {
		t.Error("max steps message should not be empty")
	}

	// The last message in result should be the max-steps assistant message
	lastAssistant := result[len(result)-1]
	if lastAssistant.Role != "assistant" {
		t.Errorf("last message role: got %s, want assistant", lastAssistant.Role)
	}
}

func TestRunAgentTurn_GoalContinuation(t *testing.T) {
	// Provider returns an assistant response, then after continuation prompt
	// calls goal_progress(done=true) to end the goal, then returns final answer.
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type:    "assistant",
				Content: "Working on it...",
				Usage:   &ProviderUsage{TotalTokens: 100},
			},
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "gp1", ToolName: "goal_progress", Input: json.RawMessage(`{"text":"all done","done":true}`)},
				},
			},
			{
				Type:    "assistant",
				Content: "Goal achieved!",
				Usage:   &ProviderUsage{TotalTokens: 200},
			},
		},
	}

	reg := tool.NewRegistry()
	origDir := t.TempDir()
	os.Setenv("MINI_CODE_HOME", origDir)
	os.Setenv("HOME", origDir)
	os.Setenv("USERPROFILE", origDir)

	mgr, err := goal.NewManager(filepath.Join(origDir, "test"))
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	mgr.HandleCommand(context.Background(), goal.Command{Action: "set", Objective: "test goal"})
	reg.Register(goal.ProgressTool(mgr))

	var assistantMessages []string
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "work on goal"}},
		Cwd:      origDir,
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		GoalManager: mgr,
		OnAssistantMessage: func(content string) {
			assistantMessages = append(assistantMessages, content)
		},
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	// The first assistant message ("Working on it...") should have triggered
	// a continuation prompt, and the model should have been called again.
	if len(assistantMessages) < 2 {
		t.Fatalf("expected at least 2 assistant messages (continuation), got %d: %v", len(assistantMessages), assistantMessages)
	}
	if assistantMessages[0] != "Working on it..." {
		t.Errorf("first message = %q, want %q", assistantMessages[0], "Working on it...")
	}
	if assistantMessages[1] != "Goal achieved!" {
		t.Errorf("second message = %q, want %q", assistantMessages[1], "Goal achieved!")
	}

	// The result should contain the continuation prompt and both assistant messages
	hasContinuation := false
	for _, msg := range result {
		if msg.Role == "user" && strings.Contains(msg.Content, "<<<GOAL_ACTIVE>>>") {
			hasContinuation = true
		}
	}
	if !hasContinuation {
		t.Error("expected continuation prompt in messages")
	}
}

func TestRunAgentTurn_NoGoalManager(t *testing.T) {
	// Without GoalManager, the loop should behave as before (single response)
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type:    "assistant",
				Content: "Final answer.",
			},
		},
	}

	reg := tool.NewRegistry()
	var assistantCalled int
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "hello"}},
		Cwd:      "/tmp",
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		// GoalManager is nil
		OnAssistantMessage: func(content string) {
			assistantCalled++
		},
	}

	_, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	if assistantCalled != 1 {
		t.Errorf("OnAssistantMessage called %d times, want 1", assistantCalled)
	}
}

func TestRunAgentTurn_GoalProgressTool(t *testing.T) {
	// Provider calls goal_progress tool, then returns final answer
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "gp1", ToolName: "goal_progress", Input: json.RawMessage(`{"text":"step done"}`)},
				},
			},
			{
				Type:    "assistant",
				Content: "Done with goal!",
			},
		},
	}

	reg := tool.NewRegistry()
	origDir := t.TempDir()
	os.Setenv("MINI_CODE_HOME", origDir)
	os.Setenv("HOME", origDir)
	os.Setenv("USERPROFILE", origDir)

	mgr, err := goal.NewManager(filepath.Join(origDir, "test"))
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	mgr.HandleCommand(context.Background(), goal.Command{Action: "set", Objective: "test goal"})
	reg.Register(goal.ProgressTool(mgr))

	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "do something"}},
		Cwd:      origDir,
		Permissions: &permission.Manager{},
		MaxSteps: 10,
		GoalManager: mgr,
	}

	result, err := RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	// Verify goal_progress was called
	g := mgr.ActiveGoal()
	if g.StepCount != 1 {
		t.Errorf("StepCount = %d, want 1", g.StepCount)
	}

	// Verify the tool result message is in the result
	hasToolResult := false
	for _, msg := range result {
		if msg.Role == "tool_result" && msg.ToolName == "goal_progress" {
			hasToolResult = true
			if !strings.Contains(msg.Content, "Progress recorded") {
				t.Errorf("tool result content = %q, want to contain 'Progress recorded'", msg.Content)
			}
		}
	}
	if !hasToolResult {
		t.Error("expected goal_progress tool_result in messages")
	}
}

func TestRunAgentTurn_GoalMaxStepsExceeded(t *testing.T) {
	// Provider always returns tool_calls to exhaust max steps
	provider := &mockProvider{
		steps: []*AgentStep{
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "c1", ToolName: "goal_progress", Input: json.RawMessage(`{"text":"step 1"}`)},
				},
			},
			{
				Type: "tool_calls",
				Calls: []ToolCall{
					{ID: "c2", ToolName: "goal_progress", Input: json.RawMessage(`{"text":"step 2"}`)},
				},
			},
		},
	}

	reg := tool.NewRegistry()
	origDir := t.TempDir()
	os.Setenv("MINI_CODE_HOME", origDir)
	os.Setenv("HOME", origDir)
	os.Setenv("USERPROFILE", origDir)

	mgr, err := goal.NewManager(filepath.Join(origDir, "test"))
	if err != nil {
		t.Fatalf("NewManager error: %v", err)
	}
	mgr.HandleCommand(context.Background(), goal.Command{Action: "set", Objective: "test goal"})
	reg.Register(goal.ProgressTool(mgr))

	var lastAssistant string
	opts := AgentTurnOptions{
		Model:    provider,
		Tools:    reg,
		Messages: []ChatMessage{{Role: "user", Content: "keep going"}},
		Cwd:      origDir,
		Permissions: &permission.Manager{},
		MaxSteps: 1,
		GoalManager: mgr,
		OnAssistantMessage: func(content string) {
			lastAssistant = content
		},
	}

	_, err = RunAgentTurn(context.Background(), opts)
	if err != nil {
		t.Fatalf("RunAgentTurn error: %v", err)
	}

	// Should have a max-steps message mentioning the goal
	if !strings.Contains(lastAssistant, "maximum tool step") {
		t.Errorf("expected max steps message, got: %s", lastAssistant)
	}
	if !strings.Contains(lastAssistant, "goal is still active") {
		t.Errorf("expected goal active message, got: %s", lastAssistant)
	}
}
