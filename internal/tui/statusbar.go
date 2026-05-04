package tui

import (
	"fmt"
	"strings"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/goal"
)

// StatusBar renders the bottom status bar with model info, token usage, and goal state.
type StatusBar struct {
	ModelName    string
	TokenUsage   *agent.ProviderUsage
	ContextUsage *agent.ContextStats
	GoalState    goal.State
	GoalObjective string
	Spinner      *Spinner
	StatusMsg    string
	Width        int
}

// NewStatusBar creates a new StatusBar.
func NewStatusBar(width int) *StatusBar {
	if width < 40 {
		width = 80
	}
	return &StatusBar{
		Width:   width,
		Spinner: NewSpinner(SpinnerDots, ""),
	}
}

// SetModel sets the model name.
func (sb *StatusBar) SetModel(name string) {
	sb.ModelName = name
}

// SetTokenUsage sets the current token usage.
func (sb *StatusBar) SetTokenUsage(usage *agent.ProviderUsage) {
	sb.TokenUsage = usage
}

// SetContextUsage sets the context window usage stats.
func (sb *StatusBar) SetContextUsage(stats *agent.ContextStats) {
	sb.ContextUsage = stats
}

// SetGoalState sets the current goal state.
func (sb *StatusBar) SetGoalState(state goal.State, objective string) {
	sb.GoalState = state
	sb.GoalObjective = objective
}

// SetStatus sets a temporary status message.
func (sb *StatusBar) SetStatus(msg string) {
	sb.StatusMsg = msg
}

// Render renders the status bar as a single line with ANSI styling.
func (sb *StatusBar) Render() string {
	r := NewRenderer()
	width := sb.Width

	// Separator line
	r.Color(ColorBorder)
	r.Write(strings.Repeat("─", width))
	r.Reset()
	r.Newline()

	// Build segments
	segments := []string{}

	// Spinner (if running)
	if sb.Spinner != nil && sb.Spinner.IsRunning() {
		spinnerText := sb.Spinner.RenderWithColor(ColorThinking)
		segments = append(segments, spinnerText)
	}

	// Model name
	if sb.ModelName != "" {
		segments = append(segments, fmt.Sprintf("\033[1m%s\033[0m", sb.ModelName))
	}

	// Token usage
	if sb.TokenUsage != nil {
		tokenStr := fmt.Sprintf("↑%d ↓%d",
			sb.TokenUsage.InputTokens, sb.TokenUsage.OutputTokens)
		segments = append(segments, tokenStr)
	}

	// Context usage bar
	if sb.ContextUsage != nil && sb.ContextUsage.MaxTokens > 0 {
		progress := float64(sb.ContextUsage.TotalTokens) / float64(sb.ContextUsage.MaxTokens)
		bar := ProgressBar(progress, 10)
		segments = append(segments, bar)
	}

	// Goal state
	if sb.GoalState != "" {
		goalColor := ColorGoal
		goalIcon := "◎"
		switch sb.GoalState {
		case goal.StatePursuing:
			goalColor = ColorThinking
			goalIcon = "◉"
		case goal.StatePaused:
			goalColor = ColorWarning
			goalIcon = "◌"
		case goal.StateAchieved:
			goalColor = ColorSuccess
			goalIcon = "✓"
		case goal.StateBudgetLimited:
			goalColor = ColorError
			goalIcon = "⚠"
		}
		goalStr := fmt.Sprintf("\033[38;5;%dm%s %s\033[0m", goalColor, goalIcon, sb.GoalState)
		if sb.GoalObjective != "" {
			objective := Truncate(sb.GoalObjective, 30)
			goalStr += fmt.Sprintf(" \033[2m%s\033[0m", objective)
		}
		segments = append(segments, goalStr)
	}

	// Status message (right-aligned)
	if sb.StatusMsg != "" {
		segments = append(segments, sb.StatusMsg)
	}

	// Join segments with separators
	line := strings.Join(segments, " \033[38;5;240m│\033[0m ")

	r.Write("  ")
	r.Write(line)

	// Pad to fill width
	visibleLen := VisibleLength(line) + 2
	if visibleLen < width {
		r.Write(strings.Repeat(" ", width-visibleLen))
	}

	r.Reset()
	return r.BufferString()
}

// RenderTwoLine renders the status bar across two lines.
// Line 1: model + tokens + context bar
// Line 2: goal state + status message
func (sb *StatusBar) RenderTwoLine() string {
	r := NewRenderer()
	width := sb.Width

	// Top separator
	r.Color(ColorBorder)
	r.Write(strings.Repeat("─", width))
	r.Reset()
	r.Newline()

	// Line 1: Model + Tokens + Context
	line1 := ""

	if sb.ModelName != "" {
		line1 += fmt.Sprintf("\033[1m%s\033[0m", sb.ModelName)
	}

	if sb.TokenUsage != nil {
		if line1 != "" {
			line1 += " "
		}
		line1 += fmt.Sprintf("↑%d ↓%d",
			sb.TokenUsage.InputTokens, sb.TokenUsage.OutputTokens)
	}

	if sb.ContextUsage != nil && sb.ContextUsage.MaxTokens > 0 {
		progress := float64(sb.ContextUsage.TotalTokens) / float64(sb.ContextUsage.MaxTokens)
		bar := ProgressBar(progress, 12)
		if line1 != "" {
			line1 += " "
		}
		line1 += bar
	}

	if sb.Spinner != nil && sb.Spinner.IsRunning() {
		if line1 != "" {
			line1 += " "
		}
		line1 += sb.Spinner.RenderWithColor(ColorThinking)
	}

	r.Write("  ")
	r.Write(line1)
	r.Newline()

	// Line 2: Goal + Status
	line2 := ""
	if sb.GoalState != "" {
		goalColor := ColorGoal
		goalIcon := "◎"
		switch sb.GoalState {
		case goal.StatePursuing:
			goalColor = ColorThinking
			goalIcon = "◉"
		case goal.StatePaused:
			goalColor = ColorWarning
			goalIcon = "◌"
		case goal.StateAchieved:
			goalColor = ColorSuccess
			goalIcon = "✓"
		case goal.StateBudgetLimited:
			goalColor = ColorError
			goalIcon = "⚠"
		}
		line2 += fmt.Sprintf("\033[38;5;%dm%s %s\033[0m", goalColor, goalIcon, sb.GoalState)
		if sb.GoalObjective != "" {
			objective := Truncate(sb.GoalObjective, 35)
			line2 += fmt.Sprintf(" \033[2m%s\033[0m", objective)
		}
	}

	if sb.StatusMsg != "" {
		if line2 != "" {
			line2 += "  "
		}
		line2 += fmt.Sprintf("\033[38;5;245m%s\033[0m", sb.StatusMsg)
	}

	if line2 != "" {
		r.Write("  ")
		r.Write(line2)
		r.Newline()
	}

	return r.BufferString()
}

// StartSpinner starts the spinner with a label.
func (sb *StatusBar) StartSpinner(label string) {
	if sb.Spinner != nil {
		sb.Spinner.SetLabel(label)
		sb.Spinner.Start()
	}
}

// StopSpinner stops the spinner.
func (sb *StatusBar) StopSpinner() {
	if sb.Spinner != nil {
		sb.Spinner.Stop()
	}
}
