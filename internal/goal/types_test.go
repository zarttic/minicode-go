package goal

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/minicode/minicode-go/internal/tool"
)

// --- State tests ---

func TestState_IsValid(t *testing.T) {
	valid := []State{StatePursuing, StatePaused, StateAchieved, StateUnmet, StateBudgetLimited}
	for _, s := range valid {
		if !s.IsValid() {
			t.Errorf("expected state %q to be valid", s)
		}
	}
	if State("invalid").IsValid() {
		t.Error("expected invalid state to return false")
	}
}

// --- Goal method tests ---

func TestGoal_IsActive(t *testing.T) {
	tests := []struct {
		name string
		goal *Goal
		want bool
	}{
		{"nil goal", nil, false},
		{"pursuing", &Goal{State: StatePursuing}, true},
		{"paused", &Goal{State: StatePaused}, false},
		{"achieved", &Goal{State: StateAchieved}, false},
		{"budget limited", &Goal{State: StateBudgetLimited}, false},
		{"unmet", &Goal{State: StateUnmet}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.goal.IsActive(); got != tt.want {
				t.Errorf("IsActive() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGoal_Clone(t *testing.T) {
	now := ts("2025-01-01T00:00:00Z")
	g := &Goal{
		Objective:     "test goal",
		State:         StatePursuing,
		ProgressNotes: []string{"note1", "note2"},
		StepCount:     5,
		TurnCount:     3,
		TokenBudget:   10000,
		TokensUsed:    5000,
		CreatedAt:     now,
		UpdatedAt:     now,
		AchievedAt:    &now,
	}

	c := g.Clone()
	if c.Objective != g.Objective || c.State != g.State || c.StepCount != g.StepCount {
		t.Errorf("Clone() fields mismatch")
	}

	// Mutate original and verify clone is independent
	g.ProgressNotes[0] = "mutated"
	g.StepCount = 99
	if c.ProgressNotes[0] == "mutated" {
		t.Error("Clone() ProgressNotes is not a deep copy")
	}
	if c.StepCount != 5 {
		t.Error("Clone() StepCount was affected by mutation")
	}
}

func TestGoal_Clone_Nil(t *testing.T) {
	var g *Goal
	if c := g.Clone(); c != nil {
		t.Errorf("Clone() of nil = %v, want nil", c)
	}
}

func TestGoal_Summary(t *testing.T) {
	g := &Goal{
		Objective: "write tests",
		State:     StatePursuing,
		StepCount: 3,
		TurnCount: 2,
	}
	s := g.Summary()
	if !strings.Contains(s, "write tests") {
		t.Errorf("Summary() missing objective: %s", s)
	}
	if !strings.Contains(s, "pursuing") {
		t.Errorf("Summary() missing state: %s", s)
	}
}

func TestGoal_Summary_Nil(t *testing.T) {
	s := (*Goal)(nil).Summary()
	if !strings.Contains(s, "No active goal") {
		t.Errorf("Summary() of nil should say no active goal, got: %s", s)
	}
}

// --- Parse tests ---

func TestParse_NonGoalInput(t *testing.T) {
	if Parse("hello world") != nil {
		t.Error("expected nil for non-goal input")
	}
	if Parse("/help") != nil {
		t.Error("expected nil for /help")
	}
	if Parse("") != nil {
		t.Error("expected nil for empty input")
	}
}

func TestParse_Set(t *testing.T) {
	cmd := Parse("/goal write a REST API")
	if cmd == nil {
		t.Fatal("expected non-nil command")
	}
	if cmd.Action != "set" {
		t.Errorf("Action = %q, want %q", cmd.Action, "set")
	}
	if cmd.Objective != "write a REST API" {
		t.Errorf("Objective = %q, want %q", cmd.Objective, "write a REST API")
	}
}

func TestParse_Pause(t *testing.T) {
	cmd := Parse("/goal pause")
	if cmd == nil || cmd.Action != "pause" {
		t.Errorf("expected pause action, got %v", cmd)
	}
}

func TestParse_Resume(t *testing.T) {
	cmd := Parse("/goal resume")
	if cmd == nil || cmd.Action != "resume" {
		t.Errorf("expected resume action, got %v", cmd)
	}
}

func TestParse_Clear(t *testing.T) {
	cmd := Parse("/goal clear")
	if cmd == nil || cmd.Action != "clear" {
		t.Errorf("expected clear action, got %v", cmd)
	}
}

func TestParse_Status(t *testing.T) {
	for _, input := range []string{"/goal status", "/goal"} {
		cmd := Parse(input)
		if cmd == nil || cmd.Action != "status" {
			t.Errorf("expected status action for %q, got %v", input, cmd)
		}
	}
}

func TestParse_ExtraWhitespace(t *testing.T) {
	cmd := Parse("  /goal   pause  ")
	if cmd == nil || cmd.Action != "pause" {
		t.Errorf("expected pause with whitespace, got %v", cmd)
	}
}

// --- Manager tests ---

func withTempDir(t *testing.T) (string, func()) {
	t.Helper()
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	origUserProfile := os.Getenv("USERPROFILE")
	origMiniCodeHome := os.Getenv("MINI_CODE_HOME")
	os.Setenv("MINI_CODE_HOME", dir)
	os.Setenv("HOME", dir)
	os.Setenv("USERPROFILE", dir)
	cleanup := func() {
		os.Setenv("HOME", origHome)
		os.Setenv("USERPROFILE", origUserProfile)
		os.Setenv("MINI_CODE_HOME", origMiniCodeHome)
	}
	return dir, cleanup
}

func newTestManager(t *testing.T) (*Manager, func()) {
	t.Helper()
	_, cleanup := withTempDir(t)
	mgr, err := NewManager("/tmp/testproject")
	if err != nil {
		cleanup()
		t.Fatalf("NewManager error: %v", err)
	}
	return mgr, cleanup
}

func TestManager_SetGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	result, err := mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "write tests"})
	if err != nil {
		t.Fatalf("setGoal error: %v", err)
	}
	if !strings.Contains(result, "write tests") {
		t.Errorf("result missing objective: %s", result)
	}

	g := mgr.ActiveGoal()
	if g == nil {
		t.Fatal("expected active goal")
	}
	if g.State != StatePursuing {
		t.Errorf("state = %q, want %q", g.State, StatePursuing)
	}
}

func TestManager_PauseActiveGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	result, err := mgr.HandleCommand(context.Background(), Command{Action: "pause"})
	if err != nil {
		t.Fatalf("pauseGoal error: %v", err)
	}
	if !strings.Contains(result, "paused") {
		t.Errorf("result should mention paused: %s", result)
	}

	g := mgr.ActiveGoal()
	if g.State != StatePaused {
		t.Errorf("state = %q, want %q", g.State, StatePaused)
	}
}

func TestManager_PauseNonPursuing(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	// No goal set
	result, err := mgr.HandleCommand(context.Background(), Command{Action: "pause"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result, "No active goal") {
		t.Errorf("expected no active goal message, got: %s", result)
	}

	// Set and pause, then try to pause again
	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	mgr.HandleCommand(context.Background(), Command{Action: "pause"})
	result, _ = mgr.HandleCommand(context.Background(), Command{Action: "pause"})
	if !strings.Contains(result, "already paused") {
		t.Errorf("expected already paused message, got: %s", result)
	}
}

func TestManager_ResumePausedGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	mgr.HandleCommand(context.Background(), Command{Action: "pause"})
	result, err := mgr.HandleCommand(context.Background(), Command{Action: "resume"})
	if err != nil {
		t.Fatalf("resumeGoal error: %v", err)
	}
	if !strings.Contains(result, "resumed") {
		t.Errorf("expected resumed message, got: %s", result)
	}

	g := mgr.ActiveGoal()
	if g.State != StatePursuing {
		t.Errorf("state = %q, want %q", g.State, StatePursuing)
	}
}

func TestManager_ResumeAchievedGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	mgr.RecordProgress(context.Background(), ProgressInput{Text: "done", Done: true})
	result, _ := mgr.HandleCommand(context.Background(), Command{Action: "resume"})
	if !strings.Contains(result, "already achieved") {
		t.Errorf("expected already achieved message, got: %s", result)
	}
}

func TestManager_ClearGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	result, err := mgr.HandleCommand(context.Background(), Command{Action: "clear"})
	if err != nil {
		t.Fatalf("clearGoal error: %v", err)
	}
	if !strings.Contains(result, "cleared") {
		t.Errorf("expected cleared message, got: %s", result)
	}
	if mgr.ActiveGoal() != nil {
		t.Error("expected nil goal after clear")
	}
}

func TestManager_ClearNoGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	result, err := mgr.HandleCommand(context.Background(), Command{Action: "clear"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result, "No active goal") {
		t.Errorf("expected no active goal message, got: %s", result)
	}
}

func TestManager_RecordProgress_Active(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	result, err := mgr.RecordProgress(context.Background(), ProgressInput{Text: "step 1 done"})
	if err != nil {
		t.Fatalf("RecordProgress error: %v", err)
	}
	if !strings.Contains(result, "Progress recorded") {
		t.Errorf("expected progress recorded message, got: %s", result)
	}

	g := mgr.ActiveGoal()
	if g.StepCount != 1 {
		t.Errorf("StepCount = %d, want 1", g.StepCount)
	}
	if len(g.ProgressNotes) != 1 {
		t.Errorf("ProgressNotes length = %d, want 1", len(g.ProgressNotes))
	}
	if !strings.Contains(g.ProgressNotes[0], "step 1 done") {
		t.Errorf("ProgressNotes[0] = %q, want to contain 'step 1 done'", g.ProgressNotes[0])
	}
}

func TestManager_RecordProgress_Done(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	result, err := mgr.RecordProgress(context.Background(), ProgressInput{Text: "finished", Done: true})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result, "achieved") {
		t.Errorf("expected achieved message, got: %s", result)
	}

	g := mgr.ActiveGoal()
	if g.State != StateAchieved {
		t.Errorf("state = %q, want %q", g.State, StateAchieved)
	}
	if g.AchievedAt == nil {
		t.Error("AchievedAt should be set")
	}
}

func TestManager_RecordProgress_Pause(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	result, err := mgr.RecordProgress(context.Background(), ProgressInput{Text: "need a break", Pause: true})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result, "paused") {
		t.Errorf("expected paused message, got: %s", result)
	}

	g := mgr.ActiveGoal()
	if g.State != StatePaused {
		t.Errorf("state = %q, want %q", g.State, StatePaused)
	}
}

func TestManager_RecordProgress_NoGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	result, err := mgr.RecordProgress(context.Background(), ProgressInput{Text: "random note"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result, "No active goal") {
		t.Errorf("expected no active goal message, got: %s", result)
	}
}

func TestManager_BuildContinuationPrompt_Active(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "implement auth"})
	mgr.RecordProgress(context.Background(), ProgressInput{Text: "created user model"})

	prompt, ok := mgr.BuildContinuationPrompt()
	if !ok {
		t.Fatal("expected continuation prompt to be active")
	}
	if !strings.Contains(prompt, "implement auth") {
		t.Errorf("prompt missing objective: %s", prompt)
	}
	if !strings.Contains(prompt, "<<<GOAL_ACTIVE>>>") {
		t.Errorf("prompt missing GOAL_ACTIVE marker: %s", prompt)
	}
	if !strings.Contains(prompt, "<<<END_GOAL>>>") {
		t.Errorf("prompt missing END_GOAL marker: %s", prompt)
	}
	if !strings.Contains(prompt, "created user model") {
		t.Errorf("prompt missing progress note: %s", prompt)
	}
}

func TestManager_BuildContinuationPrompt_Inactive(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	// No goal set
	_, ok := mgr.BuildContinuationPrompt()
	if ok {
		t.Error("expected false for no goal")
	}

	// Paused goal
	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	mgr.HandleCommand(context.Background(), Command{Action: "pause"})
	_, ok = mgr.BuildContinuationPrompt()
	if ok {
		t.Error("expected false for paused goal")
	}
}

func TestManager_BuildContinuationPrompt_WithBudget(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	mgr.goal.TokenBudget = 50000
	mgr.goal.TokensUsed = 12000

	prompt, ok := mgr.BuildContinuationPrompt()
	if !ok {
		t.Fatal("expected continuation prompt")
	}
	if !strings.Contains(prompt, "12000 used / 50000 total") {
		t.Errorf("prompt missing budget info: %s", prompt)
	}
}

func TestManager_OnTurnEnd_Budget(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	mgr.goal.TokenBudget = 1000

	// Under budget
	err := mgr.OnTurnEnd(500)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if mgr.ActiveGoal().State != StatePursuing {
		t.Errorf("state = %q, want pursuing", mgr.ActiveGoal().State)
	}
	if mgr.ActiveGoal().TurnCount != 1 {
		t.Errorf("TurnCount = %d, want 1", mgr.ActiveGoal().TurnCount)
	}

	// Over budget
	err = mgr.OnTurnEnd(600)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if mgr.ActiveGoal().State != StateBudgetLimited {
		t.Errorf("state = %q, want budget-limited", mgr.ActiveGoal().State)
	}
}

func TestManager_OnTurnEnd_NoGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	err := mgr.OnTurnEnd(1000)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
}

func TestManager_Status(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	// No goal
	result, _ := mgr.HandleCommand(context.Background(), Command{Action: "status"})
	if !strings.Contains(result, "No active goal") {
		t.Errorf("expected no active goal, got: %s", result)
	}

	// With goal
	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	result, _ = mgr.HandleCommand(context.Background(), Command{Action: "status"})
	if !strings.Contains(result, "test") {
		t.Errorf("expected goal in status, got: %s", result)
	}
}

func TestManager_State(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	if mgr.State() != "" {
		t.Errorf("expected empty state, got %q", mgr.State())
	}

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})
	if mgr.State() != StatePursuing {
		t.Errorf("expected pursuing state, got %q", mgr.State())
	}
}

// --- Store tests ---

func TestStore_ReadWriteRoundTrip(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	origUserProfile := os.Getenv("USERPROFILE")
	origMiniCodeHome := os.Getenv("MINI_CODE_HOME")
	t.Cleanup(func() {
		os.Setenv("HOME", origHome)
		os.Setenv("USERPROFILE", origUserProfile)
		os.Setenv("MINI_CODE_HOME", origMiniCodeHome)
	})
	os.Setenv("MINI_CODE_HOME", dir)
	os.Setenv("HOME", dir)
	os.Setenv("USERPROFILE", dir)

	store := NewStore("/tmp/testproject")

	g := &Goal{
		Objective:     "round trip test",
		State:         StatePursuing,
		ProgressNotes: []string{"note1"},
		StepCount:     1,
		TurnCount:     1,
		TokensUsed:    100,
	}

	if err := store.Write(g); err != nil {
		t.Fatalf("Write error: %v", err)
	}

	read, err := store.Read()
	if err != nil {
		t.Fatalf("Read error: %v", err)
	}
	if read == nil {
		t.Fatal("Read returned nil")
	}
	if read.Objective != "round trip test" {
		t.Errorf("Objective = %q, want %q", read.Objective, "round trip test")
	}
	if read.State != StatePursuing {
		t.Errorf("State = %q, want %q", read.State, StatePursuing)
	}
	if len(read.ProgressNotes) != 1 || read.ProgressNotes[0] != "note1" {
		t.Errorf("ProgressNotes = %v, want [note1]", read.ProgressNotes)
	}
}

func TestStore_ReadMissingFile(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	origUserProfile := os.Getenv("USERPROFILE")
	origMiniCodeHome := os.Getenv("MINI_CODE_HOME")
	t.Cleanup(func() {
		os.Setenv("HOME", origHome)
		os.Setenv("USERPROFILE", origUserProfile)
		os.Setenv("MINI_CODE_HOME", origMiniCodeHome)
	})
	os.Setenv("MINI_CODE_HOME", dir)
	os.Setenv("HOME", dir)
	os.Setenv("USERPROFILE", dir)

	store := NewStore("/tmp/nonexistent")
	g, err := store.Read()
	if err != nil {
		t.Fatalf("Read error: %v", err)
	}
	if g != nil {
		t.Errorf("expected nil goal, got %v", g)
	}
}

func TestStore_Clear(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	origUserProfile := os.Getenv("USERPROFILE")
	origMiniCodeHome := os.Getenv("MINI_CODE_HOME")
	t.Cleanup(func() {
		os.Setenv("HOME", origHome)
		os.Setenv("USERPROFILE", origUserProfile)
		os.Setenv("MINI_CODE_HOME", origMiniCodeHome)
	})
	os.Setenv("MINI_CODE_HOME", dir)
	os.Setenv("HOME", dir)
	os.Setenv("USERPROFILE", dir)

	store := NewStore("/tmp/testproject")
	store.Write(&Goal{Objective: "to be cleared", State: StatePursuing})

	if err := store.Clear(); err != nil {
		t.Fatalf("Clear error: %v", err)
	}

	g, _ := store.Read()
	if g != nil {
		t.Errorf("expected nil after clear, got %v", g)
	}
}

// --- ProgressTool tests ---

func TestProgressTool_Execute(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	mgr.HandleCommand(context.Background(), Command{Action: "set", Objective: "test"})

	toolDef := ProgressTool(mgr)

	// Valid input
	input := json.RawMessage(`{"text": "made progress"}`)
	result, err := toolDef.Run(context.Background(), input, tool.Context{})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if !result.Ok {
		t.Errorf("expected Ok=true, got false: %s", result.Output)
	}
	if !strings.Contains(result.Output, "Progress recorded") {
		t.Errorf("expected progress recorded, got: %s", result.Output)
	}

	// Invalid input
	input = json.RawMessage(`invalid json`)
	result, err = toolDef.Run(context.Background(), input, tool.Context{})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.Ok {
		t.Error("expected Ok=false for invalid input")
	}

	// Done
	input = json.RawMessage(`{"text": "done", "done": true}`)
	result, _ = toolDef.Run(context.Background(), input, tool.Context{})
	if !result.Ok {
		t.Errorf("expected Ok=true, got false: %s", result.Output)
	}
	if !strings.Contains(result.Output, "achieved") {
		t.Errorf("expected achieved message, got: %s", result.Output)
	}
}

func TestProgressTool_NoActiveGoal(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	toolDef := ProgressTool(mgr)
	input := json.RawMessage(`{"text": "random"}`)
	result, _ := toolDef.Run(context.Background(), input, tool.Context{})
	if !result.Ok {
		t.Errorf("expected Ok=true (informational), got false: %s", result.Output)
	}
	if !strings.Contains(result.Output, "No active goal") {
		t.Errorf("expected no active goal message, got: %s", result.Output)
	}
}

// --- Full state machine integration test ---

func TestManager_FullLifecycle(t *testing.T) {
	mgr, cleanup := newTestManager(t)
	defer cleanup()

	ctx := context.Background()

	// Set goal
	mgr.HandleCommand(ctx, Command{Action: "set", Objective: "implement feature X"})
	g := mgr.ActiveGoal()
	if g.State != StatePursuing || g.StepCount != 0 {
		t.Fatalf("unexpected initial state: %+v", g)
	}

	// Record some progress
	mgr.RecordProgress(ctx, ProgressInput{Text: "created file"})
	mgr.RecordProgress(ctx, ProgressInput{Text: "wrote tests"})
	g = mgr.ActiveGoal()
	if g.StepCount != 2 {
		t.Errorf("StepCount = %d, want 2", g.StepCount)
	}

	// Pause
	mgr.HandleCommand(ctx, Command{Action: "pause"})
	if mgr.ActiveGoal().State != StatePaused {
		t.Error("expected paused state")
	}

	// Resume
	mgr.HandleCommand(ctx, Command{Action: "resume"})
	if mgr.ActiveGoal().State != StatePursuing {
		t.Error("expected pursuing state after resume")
	}

	// Mark done
	mgr.RecordProgress(ctx, ProgressInput{Text: "done!", Done: true})
	if mgr.ActiveGoal().State != StateAchieved {
		t.Error("expected achieved state")
	}

	// Clear
	mgr.HandleCommand(ctx, Command{Action: "clear"})
	if mgr.ActiveGoal() != nil {
		t.Error("expected nil goal after clear")
	}
}

// --- Cross-process persistence test ---

func TestManager_PersistenceAcrossInstances(t *testing.T) {
	_, cleanup := withTempDir(t)
	defer cleanup()

	// Create first manager and set goal
	mgr1, err := NewManager("/tmp/testproject")
	if err != nil {
		t.Fatalf("NewManager 1 error: %v", err)
	}
	mgr1.HandleCommand(context.Background(), Command{Action: "set", Objective: "persistent goal"})
	mgr1.RecordProgress(context.Background(), ProgressInput{Text: "note from mgr1"})

	// Create second manager pointing to same directory
	mgr2, err := NewManager("/tmp/testproject")
	if err != nil {
		t.Fatalf("NewManager 2 error: %v", err)
	}

	g := mgr2.ActiveGoal()
	if g == nil {
		t.Fatal("expected goal to be loaded from disk")
	}
	if g.Objective != "persistent goal" {
		t.Errorf("Objective = %q, want %q", g.Objective, "persistent goal")
	}
	if len(g.ProgressNotes) != 1 {
		t.Errorf("ProgressNotes length = %d, want 1", len(g.ProgressNotes))
	}
}

// --- Helper ---

// projectDir is a helper to get the store path for a given cwd (for test verification).
func projectDirForCwd(t *testing.T, cwd string) string {
	t.Helper()
	dir := projectDir(cwd)
	if dir == "" {
		t.Fatal("projectDir returned empty")
	}
	return dir
}

func TestProjectDir_Creation(t *testing.T) {
	_, cleanup := withTempDir(t)
	defer cleanup()

	dir := projectDirForCwd(t, "/tmp/testproject")
	// Verify the directory structure exists after a store write
	store := NewStore("/tmp/testproject")
	store.Write(&Goal{Objective: "test", State: StatePursuing})

	// Verify the file exists
	_, err := os.Stat(filepath.Join(dir, "goal.json"))
	if err != nil {
		t.Errorf("goal.json should exist: %v", err)
	}
}

// ts is a helper to parse RFC3339 timestamps in tests.
func ts(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}
