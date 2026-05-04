// Package goal provides the /goal feature for MiniCode Go.
// It implements a persistent objective mechanism where the user sets a goal
// and the agent works across multiple turns until the goal is achieved,
// paused, or the token budget is exhausted.
package goal

import (
	"fmt"
	"strings"
	"time"
)

// State represents the current lifecycle state of a goal.
type State string

const (
	StatePursuing      State = "pursuing"
	StatePaused        State = "paused"
	StateAchieved      State = "achieved"
	StateUnmet         State = "unmet"
	StateBudgetLimited State = "budget-limited"
)

// IsValid returns true if s is a recognized State.
func (s State) IsValid() bool {
	switch s {
	case StatePursuing, StatePaused, StateAchieved, StateUnmet, StateBudgetLimited:
		return true
	}
	return false
}

// Goal represents the user's active objective and its tracking metadata.
type Goal struct {
	Objective     string     `json:"objective"`
	State         State      `json:"state"`
	ProgressNotes []string   `json:"progressNotes,omitempty"`
	StepCount     int        `json:"stepCount"`
	TurnCount     int        `json:"turnCount"`
	TokenBudget   int        `json:"tokenBudget,omitempty"`
	TokensUsed    int        `json:"tokensUsed"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	AchievedAt    *time.Time `json:"achievedAt,omitempty"`
}

// IsActive returns true if the goal is in the pursuing state.
func (g *Goal) IsActive() bool {
	return g != nil && g.State == StatePursuing
}

// Clone returns a deep copy of the Goal.
func (g *Goal) Clone() *Goal {
	if g == nil {
		return nil
	}
	clone := &Goal{
		Objective:   g.Objective,
		State:       g.State,
		StepCount:   g.StepCount,
		TurnCount:   g.TurnCount,
		TokenBudget: g.TokenBudget,
		TokensUsed:  g.TokensUsed,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
	if g.AchievedAt != nil {
		t := *g.AchievedAt
		clone.AchievedAt = &t
	}
	if len(g.ProgressNotes) > 0 {
		clone.ProgressNotes = make([]string, len(g.ProgressNotes))
		copy(clone.ProgressNotes, g.ProgressNotes)
	}
	return clone
}

// Summary returns a human-readable one-line summary of the goal.
func (g *Goal) Summary() string {
	if g == nil {
		return "No active goal."
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Goal: %s\n", g.Objective))
	b.WriteString(fmt.Sprintf("State: %s | Steps: %d | Turns: %d\n", g.State, g.StepCount, g.TurnCount))
	if g.TokenBudget > 0 {
		b.WriteString(fmt.Sprintf("Tokens: %d / %d\n", g.TokensUsed, g.TokenBudget))
	}
	if len(g.ProgressNotes) > 0 {
		b.WriteString(fmt.Sprintf("Progress notes: %d\n", len(g.ProgressNotes)))
	}
	if g.AchievedAt != nil {
		b.WriteString(fmt.Sprintf("Achieved at: %s\n", g.AchievedAt.Format(time.RFC3339)))
	}
	return b.String()
}
