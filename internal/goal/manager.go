package goal

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Manager coordinates goal state transitions, persistence, and prompt injection.
type Manager struct {
	store *Store
	goal  *Goal
}

// NewManager creates a goal manager for the given working directory.
// If a goal is persisted, it is loaded (resuming a paused goal is still possible).
func NewManager(cwd string) (*Manager, error) {
	s := NewStore(cwd)
	g, err := s.Read()
	if err != nil {
		return nil, err
	}
	return &Manager{store: s, goal: g}, nil
}

// ActiveGoal returns the current goal (may be nil if none set).
func (m *Manager) ActiveGoal() *Goal {
	return m.goal
}

// State returns the current goal state (or empty State if no goal).
func (m *Manager) State() State {
	if m.goal == nil {
		return ""
	}
	return m.goal.State
}

// HandleCommand processes a parsed Command and returns a user-facing result string.
func (m *Manager) HandleCommand(ctx context.Context, cmd Command) (string, error) {
	switch cmd.Action {
	case "set":
		return m.setGoal(cmd.Objective)
	case "pause":
		return m.pauseGoal()
	case "resume":
		return m.resumeGoal()
	case "clear":
		return m.clearGoal()
	case "status":
		return m.statusString(), nil
	default:
		return "", fmt.Errorf("unknown goal action: %s", cmd.Action)
	}
}

// ProgressInput is the expected input for recording goal progress.
type ProgressInput struct {
	Text  string `json:"text"`
	Done  bool   `json:"done,omitempty"`
	Pause bool   `json:"pause,omitempty"`
}

// RecordProgress is called when the goal_progress tool is invoked.
func (m *Manager) RecordProgress(ctx context.Context, input ProgressInput) (string, error) {
	if m.goal == nil || !m.goal.IsActive() {
		return "No active goal. Ignoring progress update.", nil
	}
	timestamp := time.Now().UTC().Format("15:04:05")
	note := fmt.Sprintf("[%s] %s", timestamp, input.Text)
	m.goal.ProgressNotes = append(m.goal.ProgressNotes, note)
	m.goal.StepCount++

	if input.Done {
		now := time.Now().UTC()
		m.goal.State = StateAchieved
		m.goal.AchievedAt = &now
		if err := m.store.Write(m.goal); err != nil {
			return "", err
		}
		return "Goal marked as achieved. Well done!", nil
	}
	if input.Pause {
		m.goal.State = StatePaused
		if err := m.store.Write(m.goal); err != nil {
			return "", err
		}
		return "Goal paused. Use /goal resume to continue.", nil
	}
	if err := m.store.Write(m.goal); err != nil {
		return "", err
	}
	return fmt.Sprintf("Progress recorded. Total notes: %d", len(m.goal.ProgressNotes)), nil
}

// BuildContinuationPrompt constructs the continuation prompt injected after each
// turn when a goal is active. Returns ("", false) when no goal is active.
func (m *Manager) BuildContinuationPrompt() (string, bool) {
	if m.goal == nil || !m.goal.IsActive() {
		return "", false
	}
	var b strings.Builder
	b.WriteString("<<<GOAL_ACTIVE>>>\n")
	b.WriteString(fmt.Sprintf("Your current goal: %s\n", m.goal.Objective))
	b.WriteString(fmt.Sprintf("Steps taken so far: %d\n", m.goal.StepCount))
	if m.goal.TokenBudget > 0 {
		b.WriteString(fmt.Sprintf("Token budget: %d used / %d total\n", m.goal.TokensUsed, m.goal.TokenBudget))
	}
	if len(m.goal.ProgressNotes) > 0 {
		b.WriteString("Progress history:\n")
		for _, note := range m.goal.ProgressNotes {
			b.WriteString(fmt.Sprintf("  - %s\n", note))
		}
	}
	b.WriteString("\nContinue working toward this goal. ")
	b.WriteString("If the goal is now fully achieved, use goal_progress with done=true. ")
	b.WriteString("If you cannot progress further, use goal_progress with pause=true and explain why. ")
	b.WriteString("Otherwise, continue with concrete tool calls.")
	b.WriteString("\n<<<END_GOAL>>>\n")
	return b.String(), true
}

// OnTurnEnd is called after each agent turn completes when a goal is active.
// It updates token counts and checks budget.
func (m *Manager) OnTurnEnd(turnTokens int) error {
	if m.goal == nil || !m.goal.IsActive() {
		return nil
	}
	m.goal.TurnCount++
	m.goal.TokensUsed += turnTokens
	if m.goal.TokenBudget > 0 && m.goal.TokensUsed >= m.goal.TokenBudget {
		m.goal.State = StateBudgetLimited
		return m.store.Write(m.goal)
	}
	return m.store.Write(m.goal)
}

// --- private helpers ---

func (m *Manager) setGoal(objective string) (string, error) {
	now := time.Now().UTC()
	m.goal = &Goal{
		Objective: objective,
		State:     StatePursuing,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := m.store.Write(m.goal); err != nil {
		return "", err
	}
	return fmt.Sprintf("Goal set: %s\nUse /goal pause, /goal resume, /goal clear, or /goal status to manage.", objective), nil
}

func (m *Manager) pauseGoal() (string, error) {
	if m.goal == nil {
		return "No active goal to pause.", nil
	}
	if m.goal.State == StatePaused {
		return "Goal is already paused. Use /goal resume to continue.", nil
	}
	if m.goal.State != StatePursuing {
		return fmt.Sprintf("Cannot pause goal in state: %s", m.goal.State), nil
	}
	m.goal.State = StatePaused
	if err := m.store.Write(m.goal); err != nil {
		return "", err
	}
	return fmt.Sprintf("Goal paused. %d progress notes recorded. Use /goal resume to continue.", len(m.goal.ProgressNotes)), nil
}

func (m *Manager) resumeGoal() (string, error) {
	if m.goal == nil {
		return "No goal to resume. Use /goal <objective> to set one first.", nil
	}
	if m.goal.State == StatePursuing {
		return "Goal is already active.", nil
	}
	if m.goal.State == StateAchieved {
		return "Goal is already achieved. Use /goal <new objective> to set a new one.", nil
	}
	if m.goal.State == StateBudgetLimited {
		return "Goal hit its token budget. Use /goal <new objective> to start fresh or /goal clear to remove.", nil
	}
	m.goal.State = StatePursuing
	if err := m.store.Write(m.goal); err != nil {
		return "", err
	}
	return fmt.Sprintf("Goal resumed: %s", m.goal.Objective), nil
}

func (m *Manager) clearGoal() (string, error) {
	if m.goal == nil {
		return "No active goal to clear.", nil
	}
	prev := m.goal.Summary()
	if err := m.store.Clear(); err != nil {
		return "", err
	}
	m.goal = nil
	return fmt.Sprintf("Goal cleared. Was: %s", strings.TrimSpace(prev)), nil
}

func (m *Manager) statusString() string {
	if m.goal == nil {
		return "No active goal. Use /goal <objective> to set one."
	}
	return strings.TrimSpace(m.goal.Summary())
}
