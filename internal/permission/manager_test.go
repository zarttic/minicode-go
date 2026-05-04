package permission

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newTestManager(workspace string, prompt PromptHandler) *Manager {
	m := &Manager{
		workspaceRoot:       workspace,
		prompt:              prompt,
		ready:               make(chan struct{}),
		allowedDirs:         make(map[string]bool),
		deniedDirs:          make(map[string]bool),
		allowedCmds:         make(map[string]bool),
		deniedCmds:          make(map[string]bool),
		allowedEdits:        make(map[string]bool),
		deniedEdits:         make(map[string]bool),
		sessionAllowedPaths: make(map[string]bool),
		sessionDeniedPaths:  make(map[string]bool),
		sessionAllowedCmds:  make(map[string]bool),
		sessionDeniedCmds:   make(map[string]bool),
		sessionAllowedEdits: make(map[string]bool),
		sessionDeniedEdits:  make(map[string]bool),
		turnAllowedEdits:    make(map[string]bool),
	}
	close(m.ready)
	return m
}

func TestEnsurePathAccess_WithinWorkspace(t *testing.T) {
	ws := "/home/user/project"
	m := newTestManager(ws, nil)

	err := m.EnsurePathAccess("/home/user/project/src/main.go", "read")
	if err != nil {
		t.Errorf("expected nil error for in-workspace path, got: %v", err)
	}

	err = m.EnsurePathAccess("/home/user/project", "read")
	if err != nil {
		t.Errorf("expected nil error for workspace root itself, got: %v", err)
	}
}

func TestEnsurePathAccess_OutsideWorkspace_NoPrompt(t *testing.T) {
	ws := "/home/user/project"
	m := newTestManager(ws, nil)

	err := m.EnsurePathAccess("/etc/passwd", "read")
	if err == nil {
		t.Fatal("expected error for outside-workspace path with no prompt handler")
	}
	if !strings.Contains(err.Error(), "outside cwd") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestEnsurePathAccess_OutsideWorkspace_AllowOnce(t *testing.T) {
	ws := "/home/user/project"
	prompted := false
	prompt := func(req Request) (PromptResult, error) {
		prompted = true
		return PromptResult{Decision: AllowOnce}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsurePathAccess("/tmp/outside.txt", "write")
	if err != nil {
		t.Fatalf("expected nil error for allow_once, got: %v", err)
	}
	if !prompted {
		t.Error("expected prompt to be called")
	}

	// Same path should now be allowed without prompting
	prompted = false
	err = m.EnsurePathAccess("/tmp/outside.txt", "write")
	if err != nil {
		t.Fatalf("expected nil error for session-allowed path, got: %v", err)
	}
	if prompted {
		t.Error("expected no prompt for session-allowed path")
	}
}

func TestEnsurePathAccess_OutsideWorkspace_AllowAlways(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: AllowAlways}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsurePathAccess("/tmp/outside.txt", "read")
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}

	// The parent directory should be allowlisted
	if !m.allowedDirs[filepath.Dir("/tmp/outside.txt")] {
		t.Error("expected parent dir to be in allowedDirs")
	}
}

func TestEnsurePathAccess_OutsideWorkspace_DenyOnce(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: DenyOnce}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsurePathAccess("/tmp/secret.txt", "read")
	if err == nil {
		t.Fatal("expected error for denied path")
	}
	if !strings.Contains(err.Error(), "access denied") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEnsurePathAccess_OutsideWorkspace_DenyAlways(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: DenyAlways}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsurePathAccess("/tmp/blocked.txt", "write")
	if err == nil {
		t.Fatal("expected error for deny_always path")
	}

	// Parent dir should be in deny list
	if !m.deniedDirs[filepath.Dir("/tmp/blocked.txt")] {
		t.Error("expected parent dir to be in deniedDirs")
	}
}

func TestEnsurePathAccess_PersistentDeny(t *testing.T) {
	ws := "/home/user/project"
	deniedDir := "/tmp/blocked"
	m := newTestManager(ws, nil)
	m.deniedDirs[deniedDir] = true

	err := m.EnsurePathAccess("/tmp/blocked/file.txt", "read")
	if err == nil {
		t.Fatal("expected error for persistently denied path")
	}
	if !strings.Contains(err.Error(), "access denied") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEnsurePathAccess_PersistentAllow(t *testing.T) {
	ws := "/home/user/project"
	allowedDir := "/tmp/allowed"
	m := newTestManager(ws, nil)
	m.allowedDirs[allowedDir] = true

	err := m.EnsurePathAccess("/tmp/allowed/file.txt", "read")
	if err != nil {
		t.Fatalf("expected nil error for persistently allowed path, got: %v", err)
	}
}

func TestEnsureCommand_SafeCommand(t *testing.T) {
	ws := "/home/user/project"
	m := newTestManager(ws, nil)

	// echo hello is not dangerous
	err := m.EnsureCommand("echo", []string{"hello"}, ws, "")
	if err != nil {
		t.Fatalf("expected nil error for safe command, got: %v", err)
	}
}

func TestEnsureCommand_ForceReason(t *testing.T) {
	ws := "/home/user/project"
	prompted := false
	prompt := func(req Request) (PromptResult, error) {
		prompted = true
		return PromptResult{Decision: AllowOnce}, nil
	}
	m := newTestManager(ws, prompt)

	// echo is not dangerous but forceReason provides a reason
	err := m.EnsureCommand("echo", []string{"hello"}, ws, "need approval for any echo")
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !prompted {
		t.Error("expected prompt to be called for forced reason")
	}
}

func TestEnsureCommand_SessionDenied(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: DenyOnce}, nil
	}
	m := newTestManager(ws, prompt)

	// First call denies
	_ = m.EnsureCommand("echo", []string{"hello"}, ws, "force")

	// Second call should be denied without prompting
	err := m.EnsureCommand("echo", []string{"hello"}, ws, "force")
	if err == nil {
		t.Fatal("expected error for session-denied command")
	}
	if !strings.Contains(err.Error(), "command denied") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEnsureEdit_AllowOnce(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: AllowOnce}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsureEdit("/tmp/file.go", "+ new line\n- old line")
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !m.sessionAllowedEdits[normalizePath("/tmp/file.go")] {
		t.Error("expected sessionAllowedEdits to contain the file")
	}
}

func TestEnsureEdit_AllowTurn(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: AllowTurn}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsureEdit("/tmp/file.go", "diff")
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !m.turnAllowedEdits[normalizePath("/tmp/file.go")] {
		t.Error("expected turnAllowedEdits to contain the file")
	}

	// Same file should be allowed within the turn
	err = m.EnsureEdit("/tmp/file.go", "diff2")
	if err != nil {
		t.Fatalf("expected nil error within turn, got: %v", err)
	}
}

func TestEnsureEdit_AllowAllTurn(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: AllowAllTurn}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsureEdit("/tmp/file1.go", "diff")
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}

	// All files should be allowed now
	err = m.EnsureEdit("/tmp/file2.go", "diff")
	if err != nil {
		t.Fatalf("expected nil error for turn-all, got: %v", err)
	}
	err = m.EnsureEdit("/tmp/file3.go", "diff")
	if err != nil {
		t.Fatalf("expected nil error for turn-all, got: %v", err)
	}
}

func TestEnsureEdit_DenyAlways(t *testing.T) {
	ws := "/home/user/project"
	promptCalled := false
	prompt := func(req Request) (PromptResult, error) {
		promptCalled = true
		return PromptResult{Decision: DenyAlways}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsureEdit("/tmp/blocked.go", "diff")
	if err == nil {
		t.Fatal("expected error for denied edit")
	}
	if !m.deniedEdits[normalizePath("/tmp/blocked.go")] {
		t.Error("expected deniedEdits to contain the file")
	}

	// Subsequent attempt should fail without prompting
	promptCalled = false
	err = m.EnsureEdit("/tmp/blocked.go", "diff2")
	if err == nil {
		t.Fatal("expected error for persistently denied edit")
	}
	if promptCalled {
		t.Error("expected no prompt for persistently denied edit")
	}
}

func TestEnsureEdit_DenyWithFeedback(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: DenyWithFeedback, Feedback: "please add tests first"}, nil
	}
	m := newTestManager(ws, prompt)

	err := m.EnsureEdit("/tmp/file.go", "diff")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "User guidance") {
		t.Errorf("expected guidance in error, got: %v", err)
	}
}

func TestEnsureEdit_PersistentAllow(t *testing.T) {
	ws := "/home/user/project"
	allowed := normalizePath("/tmp/trusted.go")
	m := newTestManager(ws, nil)
	m.allowedEdits[allowed] = true

	err := m.EnsureEdit("/tmp/trusted.go", "diff")
	if err != nil {
		t.Fatalf("expected nil error for persistently allowed edit, got: %v", err)
	}
}

func TestBeginTurn_EndTurn(t *testing.T) {
	ws := "/home/user/project"
	prompt := func(req Request) (PromptResult, error) {
		return PromptResult{Decision: AllowAllTurn}, nil
	}
	m := newTestManager(ws, prompt)

	// Set up some turn state
	_ = m.EnsureEdit("/tmp/a.go", "diff")
	if !m.turnAllowAllEdits {
		t.Fatal("expected turnAllowAllEdits to be true")
	}

	m.EndTurn()
	if m.turnAllowAllEdits {
		t.Error("expected turnAllowAllEdits to be false after EndTurn")
	}
	if len(m.turnAllowedEdits) != 0 {
		t.Error("expected turnAllowedEdits to be empty after EndTurn")
	}

	m.BeginTurn()
	if m.turnAllowAllEdits {
		t.Error("expected turnAllowAllEdits to be false after BeginTurn")
	}
}

func TestGetSummary(t *testing.T) {
	ws := "/home/user/project"
	m := newTestManager(ws, nil)

	summary := m.GetSummary()
	if len(summary) == 0 {
		t.Fatal("expected non-empty summary")
	}
	if !strings.Contains(summary[0], "cwd:") {
		t.Errorf("first summary line should contain cwd, got: %s", summary[0])
	}
}

func TestClassifyDangerousCommand(t *testing.T) {
	tests := []struct {
		name     string
		command  string
		args     []string
		wantNil  bool
		contains string
	}{
		{
			name:    "safe echo",
			command: "echo",
			args:    []string{"hello"},
			wantNil: true,
		},
		{
			name:     "git reset --hard",
			command:  "git",
			args:     []string{"reset", "--hard", "HEAD~1"},
			contains: "discard local changes",
		},
		{
			name:     "git clean",
			command:  "git",
			args:     []string{"clean", "-fd"},
			contains: "delete untracked files",
		},
		{
			name:     "git checkout --",
			command:  "git",
			args:     []string{"checkout", "--", "file.txt"},
			contains: "overwrite working tree",
		},
		{
			name:     "git push --force",
			command:  "git",
			args:     []string{"push", "--force", "origin", "main"},
			contains: "rewrites remote history",
		},
		{
			name:     "git push -f",
			command:  "git",
			args:     []string{"push", "-f"},
			contains: "rewrites remote history",
		},
		{
			name:     "npm publish",
			command:  "npm",
			args:     []string{"publish"},
			contains: "affects a registry",
		},
		{
			name:     "node execution",
			command:  "node",
			args:     []string{"-e", "console.log(1)"},
			contains: "can execute arbitrary local code",
		},
		{
			name:     "bash execution",
			command:  "bash",
			args:     []string{"-c", "rm -rf /"},
			contains: "can execute arbitrary local code",
		},
		{
			name:     "sh execution",
			command:  "sh",
			args:     []string{"-c", "echo"},
			contains: "can execute arbitrary local code",
		},
		{
			name:     "python3 execution",
			command:  "python3",
			args:     []string{"script.py"},
			contains: "can execute arbitrary local code",
		},
		{
			name:     "bun execution",
			command:  "bun",
			args:     []string{"run", "app.ts"},
			contains: "can execute arbitrary local code",
		},
		{
			name:    "git status is safe",
			command: "git",
			args:    []string{"status"},
			wantNil: true,
		},
		{
			name:    "git log is safe",
			command: "git",
			args:    []string{"log", "--oneline"},
			wantNil: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyDangerousCommand(tt.command, tt.args)
			if tt.wantNil && got != "" {
				t.Errorf("expected nil/empty, got: %q", got)
			}
			if !tt.wantNil && got == "" {
				t.Errorf("expected non-empty classification")
			}
			if tt.contains != "" && !strings.Contains(got, tt.contains) {
				t.Errorf("expected result to contain %q, got: %q", tt.contains, got)
			}
		})
	}
}

func TestFormatCommandSignature(t *testing.T) {
	got := formatCommandSignature("git", []string{"commit", "-m", "hello world"})
	want := "git commit -m hello world"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNormalizePath(t *testing.T) {
	// On Windows, filepath.Clean behavior differs, so test the function exists and works
	p := normalizePath("/a/b/../c")
	if p == "" {
		t.Error("normalizePath should return non-empty")
	}
}

func TestIsWithinDirectory(t *testing.T) {
	tests := []struct {
		root    string
		target  string
		want    bool
	}{
		{"/a/b", "/a/b/c", true},
		{"/a/b", "/a/b", true},
		{"/a/b", "/a/b/c/d/e", true},
		{"/a/b", "/a/c", false},
		{"/a/b", "/x/y/z", false},
	}
	for _, tt := range tests {
		// Skip OS-specific test cases
		if runtime.GOOS == "windows" && (tt.root[0] == '/') {
			continue
		}
		got := isWithinDirectory(tt.root, tt.target)
		if got != tt.want {
			t.Errorf("isWithinDirectory(%q, %q) = %v, want %v", tt.root, tt.target, got, tt.want)
		}
	}
}
