package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/minicode/minicode-go/internal/agent"
)

// helper to create a temporary projects directory and return its path.
// All session file operations will use this directory.
func setupTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	origHome := os.Getenv("MINI_CODE_HOME")
	os.Setenv("MINI_CODE_HOME", dir)
	t.Cleanup(func() {
		if origHome == "" {
			os.Unsetenv("MINI_CODE_HOME")
		} else {
			os.Setenv("MINI_CODE_HOME", origHome)
		}
	})
	return dir
}

func TestProjectDirName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"/home/user/project", "home-user-project"},
		{"C:\\Users\\foo\\bar", "C-Users-foo-bar"},
		{"/a/b/c/d", "a-b-c-d"},
	}
	for _, tt := range tests {
		got := projectDirName(tt.input)
		if got != tt.expected {
			t.Errorf("projectDirName(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestSaveAndLoadSession(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "sess-001"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello!"},
		{Role: "assistant", Content: "Hi there!"},
	}

	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	loaded, err := LoadSession(cwd, sessionID)
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(loaded))
	}
	if loaded[0].Role != "user" || loaded[0].Content != "Hello!" {
		t.Errorf("first message mismatch: %+v", loaded[0])
	}
	if loaded[1].Role != "assistant" || loaded[1].Content != "Hi there!" {
		t.Errorf("second message mismatch: %+v", loaded[1])
	}

	// Verify the file was created in the right place
	expectedPath := filepath.Join(resolveProjectsDir(), projectDirName(cwd), sessionID+".jsonl")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Errorf("session file not found at %s", expectedPath)
	}
}

func TestSaveSession_Incremental(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "sess-incr"

	// Save initial batch
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "msg1"},
		{Role: "assistant", Content: "resp1"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	// Save more messages (simulate alreadySavedCount=2)
	messages2 := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "msg1"},
		{Role: "assistant", Content: "resp1"},
		{Role: "user", Content: "msg2"},
		{Role: "assistant", Content: "resp2"},
	}
	if err := SaveSession(cwd, sessionID, messages2, 2); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadSession(cwd, sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 4 {
		t.Fatalf("expected 4 messages, got %d", len(loaded))
	}
}

func TestSaveSession_NoMessages(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "empty"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// File should not be created
	expectedPath := filepath.Join(resolveProjectsDir(), projectDirName(cwd), sessionID+".jsonl")
	if _, err := os.Stat(expectedPath); !os.IsNotExist(err) {
		t.Error("expected no file for empty session")
	}
}

func TestLoadSession_Nonexistent(t *testing.T) {
	setupTestDir(t)
	messages, err := LoadSession("/no/such/cwd", "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if messages != nil {
		t.Fatal("expected nil for nonexistent session")
	}
}

func TestClearSession(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "to-clear"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hello"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	if err := ClearSession(cwd, sessionID); err != nil {
		t.Fatalf("ClearSession failed: %v", err)
	}

	// Verify file is gone
	expectedPath := filepath.Join(resolveProjectsDir(), projectDirName(cwd), sessionID+".jsonl")
	if _, err := os.Stat(expectedPath); !os.IsNotExist(err) {
		t.Error("session file still exists after clear")
	}

	// Clearing nonexistent should not error
	if err := ClearSession(cwd, "nonexistent"); err != nil {
		t.Fatalf("ClearSession nonexistent failed: %v", err)
	}
}

func TestListSessions(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/list-project"

	// Create session A
	messagesA := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "Content sess-A"},
		{Role: "assistant", Content: "Response sess-A"},
	}
	if err := SaveSession(cwd, "sess-A", messagesA, 0); err != nil {
		t.Fatalf("saving session sess-A: %v", err)
	}

	// Sleep to ensure different mod times (Windows has ~15ms resolution)
	time.Sleep(50 * time.Millisecond)

	// Create session B
	messagesB := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "Content sess-B"},
		{Role: "assistant", Content: "Response sess-B"},
	}
	if err := SaveSession(cwd, "sess-B", messagesB, 0); err != nil {
		t.Fatalf("saving session sess-B: %v", err)
	}

	metas, err := ListSessions(cwd)
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(metas) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(metas))
	}

	// Most recent first
	if metas[0].ID != "sess-B" {
		t.Errorf("expected first session to be sess-B, got %s", metas[0].ID)
	}
	if metas[1].ID != "sess-A" {
		t.Errorf("expected second session to be sess-A, got %s", metas[1].ID)
	}

	// Check message counts
	for _, m := range metas {
		if m.MessageCount != 2 {
			t.Errorf("expected 3 events in session %s, got %d", m.ID, m.MessageCount)
		}
	}
}

func TestListSessions_EmptyDir(t *testing.T) {
	setupTestDir(t)
	metas, err := ListSessions("/empty/cwd")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(metas) != 0 {
		t.Fatalf("expected 0 sessions, got %d", len(metas))
	}
}

func TestRenameSession(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "rename-me"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hello"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	if err := RenameSession(cwd, sessionID, "My Custom Title"); err != nil {
		t.Fatalf("RenameSession failed: %v", err)
	}

	metas, err := ListSessions(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(metas) != 1 {
		t.Fatalf("expected 1 session, got %d", len(metas))
	}
	if metas[0].Title != "My Custom Title" {
		t.Errorf("expected title 'My Custom Title', got %q", metas[0].Title)
	}

	// Renaming nonexistent should error
	if err := RenameSession(cwd, "nonexistent", "title"); err == nil {
		t.Error("expected error for renaming nonexistent session")
	}
}

func TestExtractTitleFallback(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "title-fallback"

	// No rename events, title should be derived from first user message
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "This is the first user message"},
		{Role: "assistant", Content: "response"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	metas, err := ListSessions(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(metas) != 1 {
		t.Fatalf("expected 1 session, got %d", len(metas))
	}
	expected := "This is the first user message"
	if metas[0].Title != expected {
		t.Errorf("expected title %q, got %q", expected, metas[0].Title)
	}
}

func TestExtractTitleLongTruncation(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "long-title"

	longContent := strings.Repeat("x", 100)
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: longContent},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	metas, err := ListSessions(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(metas) != 1 {
		t.Fatal("expected 1 session")
	}
	if len(metas[0].Title) > maxTitleLength+4 {
		t.Errorf("title too long: %d chars", len(metas[0].Title))
	}
}

func TestForkSession(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "original"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "initial message"},
		{Role: "assistant", Content: "initial response"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}
	// Give the source session a title
	if err := RenameSession(cwd, sessionID, "Original Sess"); err != nil {
		t.Fatal(err)
	}

	newID, err := ForkSession(cwd, sessionID)
	if err != nil {
		t.Fatalf("ForkSession failed: %v", err)
	}
	if newID == "" {
		t.Fatal("expected non-empty new session ID")
	}

	// Verify the forked session has the messages
	forkedMessages, err := LoadSession(cwd, newID)
	if err != nil {
		t.Fatalf("loading forked session: %v", err)
	}
	if len(forkedMessages) != 2 {
		t.Fatalf("expected 2 messages in fork, got %d", len(forkedMessages))
	}

	// Verify fork title
	metas, err := ListSessions(cwd)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range metas {
		if m.ID == newID {
			found = true
			if !strings.HasPrefix(m.Title, "Original Sess_fork") {
				t.Errorf("expected fork title prefix, got %q", m.Title)
			}
		}
	}
	if !found {
		t.Error("forked session not found in list")
	}
}

func TestForkSession_Nonexistent(t *testing.T) {
	setupTestDir(t)
	_, err := ForkSession("/test/nonexistent", "no-session")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// newID should be empty for nonexistent session
}

func TestCleanupExpiredSessions(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"

	// Create an "old" session
	sessionID := "old-session"
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "old message"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	// Manually set the file's mod time to 48 hours ago
	filePath := sessionFilePath(cwd, sessionID)
	oldTime := time.Now().Add(-48 * time.Hour)
	os.Chtimes(filePath, oldTime, oldTime)

	removed, err := CleanupExpiredSessions(cwd, 24*time.Hour)
	if err != nil {
		t.Fatalf("CleanupExpiredSessions failed: %v", err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removal, got %d", removed)
	}

	// Verify it's gone
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Error("old session file still exists")
	}
}

func TestCleanupNontouchedRecent(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"

	sessionID := "recent"
	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "recent msg"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	removed, err := CleanupExpiredSessions(cwd, 24*time.Hour)
	if err != nil {
		t.Fatalf("CleanupExpiredSessions failed: %v", err)
	}
	if removed != 0 {
		t.Fatalf("expected 0 removals, got %d", removed)
	}
}

func TestAppendCompactBoundary(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "compact-sess"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "before compact"},
		{Role: "assistant", Content: "response before"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	if err := AppendCompactBoundary(cwd, sessionID, "Summary of earlier conversation", "manual", 5000, 200); err != nil {
		t.Fatalf("AppendCompactBoundary failed: %v", err)
	}

	// Loading should skip messages before the boundary
	loaded, err := LoadSession(cwd, sessionID)
	if err != nil {
		t.Fatalf("LoadSession after compact failed: %v", err)
	}
	// Should get: summary user message only (boundary itself is not a chat message)
	if len(loaded) != 1 {
		t.Fatalf("expected 1 message after compact, got %d", len(loaded))
	}
	if loaded[0].Role != "user" || loaded[0].Content != "Summary of earlier conversation" {
		t.Errorf("unexpected summary message: %+v", loaded[0])
	}
}

func TestLoadTranscript(t *testing.T) {
	setupTestDir(t)
	cwd := "/test/project"
	sessionID := "transcript-sess"

	messages := []agent.ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "world"},
	}
	if err := SaveSession(cwd, sessionID, messages, 0); err != nil {
		t.Fatal(err)
	}

	entries, err := LoadTranscript(cwd, sessionID)
	if err != nil {
		t.Fatalf("LoadTranscript failed: %v", err)
	}
	if entries == nil {
		t.Fatal("expected non-nil entries")
	}

	// Should have a user and an assistant entry
	foundUser := false
	foundAssistant := false
	for _, e := range entries {
		if e.Kind == "user" && e.Body == "hello" {
			foundUser = true
		}
		if e.Kind == "assistant" && e.Body == "world" {
			foundAssistant = true
		}
	}
	if !foundUser {
		t.Error("user entry not found in transcript")
	}
	if !foundAssistant {
		t.Error("assistant entry not found in transcript")
	}
}

func TestLoadTranscript_Nonexistent(t *testing.T) {
	setupTestDir(t)
	entries, err := LoadTranscript("/no/such", "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entries != nil {
		t.Fatal("expected nil for nonexistent transcript")
	}
}

func TestRoleToType(t *testing.T) {
	tests := map[string]string{
		"system":              "system",
		"user":                "user",
		"assistant":           "assistant",
		"assistant_thinking":  "thinking",
		"assistant_progress":  "progress",
		"assistant_tool_call": "tool_call",
		"tool_result":         "tool_result",
		"context_summary":     "summary",
		"unknown":             "user",
	}
	for role, expected := range tests {
		got := roleToType(role)
		if got != expected {
			t.Errorf("roleToType(%q) = %q, want %q", role, got, expected)
		}
	}
}
