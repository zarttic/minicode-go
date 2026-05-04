package tui

import (
	"strings"
	"testing"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/goal"
)

func TestStatusBarNewStatusBar(t *testing.T) {
	sb := NewStatusBar(80)
	if sb == nil {
		t.Fatal("NewStatusBar returned nil")
	}
	if sb.Width != 80 {
		t.Errorf("Width should be 80, got %d", sb.Width)
	}
}

func TestStatusBarNewStatusBarMinWidth(t *testing.T) {
	sb := NewStatusBar(10)
	if sb.Width != 80 {
		t.Error("Width < 40 should default to 80")
	}
}

func TestStatusBarSetModel(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetModel("claude-3.5")
	if sb.ModelName != "claude-3.5" {
		t.Errorf("ModelName should be 'claude-3.5', got %q", sb.ModelName)
	}
}

func TestStatusBarSetTokenUsage(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetTokenUsage(&agent.ProviderUsage{InputTokens: 100, OutputTokens: 50})
	if sb.TokenUsage == nil {
		t.Fatal("TokenUsage should be set")
	}
	if sb.TokenUsage.InputTokens != 100 {
		t.Error("InputTokens should be 100")
	}
}

func TestStatusBarSetContextUsage(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetContextUsage(&agent.ContextStats{TotalTokens: 500, MaxTokens: 1000})
	if sb.ContextUsage == nil {
		t.Fatal("ContextUsage should be set")
	}
}

func TestStatusBarSetGoalState(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetGoalState(goal.StatePursuing, "write tests")
	if sb.GoalState != goal.StatePursuing {
		t.Error("GoalState should be pursuing")
	}
	if sb.GoalObjective != "write tests" {
		t.Error("GoalObjective should be set")
	}
}

func TestStatusBarSetStatus(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetStatus("Connecting...")
	if sb.StatusMsg != "Connecting..." {
		t.Error("StatusMsg should be set")
	}
}

func TestStatusBarRender(t *testing.T) {
	sb := NewStatusBar(80)
	result := sb.Render()
	if !strings.Contains(result, "─") {
		t.Error("Render should contain separator line")
	}
}

func TestStatusBarRenderWithModel(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetModel("claude-3.5")
	result := sb.Render()
	if !strings.Contains(result, "claude-3.5") {
		t.Error("Render should contain model name")
	}
}

func TestStatusBarRenderWithTokens(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetTokenUsage(&agent.ProviderUsage{InputTokens: 100, OutputTokens: 50})
	result := sb.Render()
	if !strings.Contains(result, "100") {
		t.Error("Render should contain input tokens")
	}
	if !strings.Contains(result, "50") {
		t.Error("Render should contain output tokens")
	}
}

func TestStatusBarRenderWithContext(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetContextUsage(&agent.ContextStats{TotalTokens: 500, MaxTokens: 1000})
	result := sb.Render()
	if !strings.Contains(result, "50%") {
		t.Error("Render should contain context percentage")
	}
}

func TestStatusBarRenderWithGoalStates(t *testing.T) {
	states := []goal.State{
		goal.StatePursuing,
		goal.StatePaused,
		goal.StateAchieved,
		goal.StateBudgetLimited,
	}

	for _, state := range states {
		sb := NewStatusBar(80)
		sb.SetGoalState(state, "test goal")
		result := sb.Render()
		if !strings.Contains(result, string(state)) {
			t.Errorf("Render should contain goal state %q", state)
		}
	}
}

func TestStatusBarRenderWithStatus(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetStatus("Connected")
	result := sb.Render()
	if !strings.Contains(result, "Connected") {
		t.Error("Render should contain status message")
	}
}

func TestStatusBarRenderTwoLine(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetModel("claude-3.5")
	sb.SetTokenUsage(&agent.ProviderUsage{InputTokens: 100, OutputTokens: 50})
	result := sb.RenderTwoLine()
	if !strings.Contains(result, "claude-3.5") {
		t.Error("RenderTwoLine should contain model name")
	}
	if !strings.Contains(result, "─") {
		t.Error("RenderTwoLine should contain separator")
	}
}

func TestStatusBarRenderTwoLineWithGoal(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetGoalState(goal.StatePursuing, "test")
	result := sb.RenderTwoLine()
	if !strings.Contains(result, "pursuing") {
		t.Error("RenderTwoLine should contain goal state")
	}
}

func TestStatusBarRenderTwoLineWithStatus(t *testing.T) {
	sb := NewStatusBar(80)
	sb.SetStatus("Ready")
	result := sb.RenderTwoLine()
	if !strings.Contains(result, "Ready") {
		t.Error("RenderTwoLine should contain status message")
	}
}

func TestStatusBarStartStopSpinner(t *testing.T) {
	sb := NewStatusBar(80)
	sb.StartSpinner("Thinking")
	if !sb.Spinner.IsRunning() {
		t.Error("Spinner should be running after StartSpinner")
	}
	if sb.Spinner.Label() != "Thinking" {
		t.Error("Spinner label should be set")
	}
	sb.StopSpinner()
	if sb.Spinner.IsRunning() {
		t.Error("Spinner should not be running after StopSpinner")
	}
}

func TestStatusBarRenderWithSpinnerRunning(t *testing.T) {
	sb := NewStatusBar(80)
	sb.StartSpinner("Thinking")
	result := sb.Render()
	if !strings.Contains(result, sb.Spinner.Label()) {
		t.Error("Render should contain spinner label when running")
	}
	sb.StopSpinner()
}

func TestStatusBarRenderEmptyStatusBar(t *testing.T) {
	sb := NewStatusBar(80)
	result := sb.Render()
	if !strings.Contains(result, "─") {
		t.Error("Even empty status bar should have separator")
	}
}
