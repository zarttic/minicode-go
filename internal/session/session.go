// Package session provides JSONL-based session persistence for MiniCode.
// Sessions are stored as JSONL files in ~/.mini-code/projects/<project-dir>/<session-id>.jsonl,
// where <project-dir> is derived from the working directory with path separators replaced.
package session

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/minicode/minicode-go/internal/agent"
)

const maxTitleLength = 64

// CompactMetadata holds information about a context compaction event.
type CompactMetadata struct {
	Trigger    string `json:"trigger"`
	PreTokens  int    `json:"preTokens"`
	PostTokens int    `json:"postTokens"`
}

// SessionEvent is a single event written to the JSONL session file.
type SessionEvent struct {
	Type            string                  `json:"type"`
	Message         *agent.ChatMessage      `json:"message,omitempty"`
	UUID            string                  `json:"uuid"`
	Timestamp       string                  `json:"timestamp"`
	SessionID       string                  `json:"sessionId"`
	Cwd             string                  `json:"cwd"`
	ParentUUID      *string                 `json:"parentUuid,omitempty"`
	LogicalParentUUID *string               `json:"logicalParentUuid,omitempty"`
	Subtype         string                  `json:"subtype,omitempty"`
	CompactMetadata *CompactMetadata        `json:"compactMetadata,omitempty"`
	Title           string                  `json:"title,omitempty"`
}

// SessionMeta stores summary information about a persisted session.
type SessionMeta struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	MessageCount int    `json:"messageCount"`
	UpdatedAt    int64  `json:"updatedAt"`
}

// TranscriptEntry is a user-facing representation of a session event.
type TranscriptEntry struct {
	Kind     string `json:"kind"` // "user" | "assistant" | "progress" | "tool"
	Body     string `json:"body"`
	ToolName string `json:"toolName,omitempty"`
	Status   string `json:"status,omitempty"` // "running" | "success" | "error"
}

// helpers

// projectDirName converts a working directory path to a flat directory name
// by replacing /, \, and : with hyphens.
func projectDirName(cwd string) string {
	// Replace any sequence of /, \, or : with a single hyphen (matching TS regex [/\\:]+)
	replaced := regexp.MustCompile(`[/\\:]+`).ReplaceAllString(cwd, "-")
	// Strip leading hyphens
	return strings.TrimLeft(replaced, "-")
}

func resolveProjectsDir() string {
	home, _ := os.UserHomeDir()
	if d := os.Getenv("MINI_CODE_HOME"); d != "" {
		return filepath.Join(d, "projects")
	}
	return filepath.Join(home, ".mini-code", "projects")
}

// projectDir returns the directory path for a given cwd.
func projectDir(cwd string) string {
	return filepath.Join(resolveProjectsDir(), projectDirName(cwd))
}

// sessionFilePath returns the full path to a session JSONL file.
func sessionFilePath(cwd, sessionID string) string {
	return filepath.Join(projectDir(cwd), sessionID+".jsonl")
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func roleToType(role string) string {
	switch role {
	case "system":
		return "system"
	case "user":
		return "user"
	case "assistant":
		return "assistant"
	case "assistant_thinking":
		return "thinking"
	case "assistant_progress":
		return "progress"
	case "assistant_tool_call":
		return "tool_call"
	case "tool_result":
		return "tool_result"
	case "context_summary":
		return "summary"
	default:
		return "user"
	}
}

func wrapEvent(msg agent.ChatMessage, sessionID, cwd string, parentUUID *string) string {
	event := SessionEvent{
		Type:       roleToType(msg.Role),
		Message:    &msg,
		UUID:       newUUID(),
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		SessionID:  sessionID,
		Cwd:        cwd,
		ParentUUID: parentUUID,
	}
	data, _ := json.Marshal(event)
	return string(data)
}

func parseEvent(line string) *SessionEvent {
	var event SessionEvent
	if err := json.Unmarshal([]byte(line), &event); err != nil {
		return nil
	}
	return &event
}

func unwrapMessage(event *SessionEvent) *agent.ChatMessage {
	if event == nil {
		return nil
	}
	return event.Message
}

// extractTitleFromLines scans lines for a rename event, then falls back to
// the first user message content.
func extractTitleFromLines(lines []string) string {
	var renameTitle string
	for _, line := range lines {
		event := parseEvent(line)
		if event != nil && event.Type == "rename" && event.Title != "" {
			renameTitle = event.Title
		}
	}
	if renameTitle != "" {
		return renameTitle
	}

	for _, line := range lines {
		event := parseEvent(line)
		if event == nil || event.Type != "user" || event.Message == nil {
			continue
		}
		text := strings.TrimSpace(event.Message.Content)
		if text == "" {
			continue
		}
		if len(text) > maxTitleLength {
			return text[:maxTitleLength] + "..."
		}
		return text
	}
	return ""
}

// readLastEventUUID returns the UUID from the last valid event in a JSONL file.
func readLastEventUUID(filePath string) (*string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		event := parseEvent(line)
		if event != nil {
			return &event.UUID, nil
		}
	}
	return nil, nil
}

// public API

// SaveSession appends new messages to the session JSONL file. It skips the
// first message (system prompt) and any messages already saved (up to
// alreadySavedCount).
func SaveSession(cwd, sessionID string, messages []agent.ChatMessage, alreadySavedCount int) error {
	toSave := messages[1:] // skip system prompt
	if alreadySavedCount > 0 && alreadySavedCount < len(toSave) {
		toSave = toSave[alreadySavedCount:]
	}
	if len(toSave) == 0 {
		return nil
	}

	dir := projectDir(cwd)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating session directory: %w", err)
	}

	filePath := sessionFilePath(cwd, sessionID)

	parentUUID, _ := readLastEventUUID(filePath)

	var lines []string
	for _, m := range toSave {
		line := wrapEvent(m, sessionID, cwd, parentUUID)
		// Extract the UUID we just created so the next event chains to it
		evt := parseEvent(line)
		if evt != nil {
			parentUUID = &evt.UUID
		}
		lines = append(lines, line)
	}

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opening session file: %w", err)
	}
	defer f.Close()

	for _, line := range lines {
		if _, err := f.WriteString(line + "\n"); err != nil {
			return fmt.Errorf("writing session event: %w", err)
		}
	}
	return nil
}

// LoadSession reads messages from a session JSONL file, resuming from the
// last compact boundary if present. Returns nil if the session does not exist
// or has no messages.
func LoadSession(cwd, sessionID string) ([]agent.ChatMessage, error) {
	filePath := sessionFilePath(cwd, sessionID)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	// Find last compact boundary
	lastBoundaryIdx := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		event := parseEvent(strings.TrimSpace(lines[i]))
		if event != nil && event.Type == "compact_boundary" {
			lastBoundaryIdx = i
			break
		}
	}

	startIdx := 0
	if lastBoundaryIdx >= 0 {
		startIdx = lastBoundaryIdx + 1
	}

	var messages []agent.ChatMessage
	for i := startIdx; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		event := parseEvent(line)
		if event == nil {
			continue
		}
		msg := unwrapMessage(event)
		if msg != nil {
			messages = append(messages, *msg)
		}
	}

	if len(messages) == 0 {
		return nil, nil
	}
	return messages, nil
}

// ClearSession removes the session JSONL file and cleans up the project
// directory if it is empty.
func ClearSession(cwd, sessionID string) error {
	filePath := sessionFilePath(cwd, sessionID)
	_ = os.Remove(filePath)

	dir := projectDir(cwd)
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) == 0 {
		os.RemoveAll(dir)
	}
	return nil
}

// ListSessions returns metadata for all sessions in the working directory,
// sorted by most recently updated first.
func ListSessions(cwd string) ([]SessionMeta, error) {
	dir := projectDir(cwd)
	entries, err := os.ReadDir(dir)
	if err != nil {
		// If the directory doesn't exist, return empty list
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading session directory: %w", err)
	}

	var metas []SessionMeta
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		sessionID := strings.TrimSuffix(entry.Name(), ".jsonl")
		filePath := filepath.Join(dir, entry.Name())

		info, err := entry.Info()
		if err != nil {
			continue
		}

		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		title := extractTitleFromLines(lines)

		metas = append(metas, SessionMeta{
			ID:           sessionID,
			Title:        title,
			MessageCount: len(lines),
			UpdatedAt:    info.ModTime().UnixMilli(),
		})
	}

	// Sort by UpdatedAt descending
	for i := 0; i < len(metas); i++ {
		for j := i + 1; j < len(metas); j++ {
			if metas[j].UpdatedAt > metas[i].UpdatedAt {
				metas[i], metas[j] = metas[j], metas[i]
			}
		}
	}

	return metas, nil
}

// RenameSession appends a rename event to the session file.
// Returns false if the session does not exist.
func RenameSession(cwd, sessionID, newTitle string) error {
	filePath := sessionFilePath(cwd, sessionID)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("session %s does not exist", sessionID)
	}

	dir := projectDir(cwd)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating session directory: %w", err)
	}

	event := map[string]interface{}{
		"type":      "rename",
		"title":     newTitle,
		"uuid":      newUUID(),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"sessionId": sessionID,
		"cwd":       cwd,
	}
	data, _ := json.Marshal(event)

	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opening session file: %w", err)
	}
	defer f.Close()

	_, err = f.WriteString(string(data) + "\n")
	return err
}

// ForkSession creates a copy of the session with a new ID. The new session
// receives a title derived from the original session name with a "_forkN" suffix.
// Returns the new session ID or an empty string if the source session is empty.
func ForkSession(cwd, sessionID string) (string, error) {
	messages, err := LoadSession(cwd, sessionID)
	if err != nil {
		return "", err
	}
	if len(messages) == 0 {
		return "", nil
	}

	newID := newUUID()[:8]
	sysMsg := agent.ChatMessage{Role: "system", Content: ""}
	allMessages := append([]agent.ChatMessage{sysMsg}, messages...)

	if err := SaveSession(cwd, newID, allMessages, 0); err != nil {
		return "", fmt.Errorf("saving forked session: %w", err)
	}

	// Determine fork title
	allSessions, err := ListSessions(cwd)
	if err != nil {
		return newID, nil // return ID even if we can't title it
	}

	baseTitle := "session"
	for _, s := range allSessions {
		if s.ID == sessionID {
			if s.Title != "" {
				baseTitle = s.Title
			}
			break
		}
	}

	forkPrefix := baseTitle + "_fork"
	maxNum := 0
	for _, s := range allSessions {
		if s.Title == "" || !strings.HasPrefix(s.Title, forkPrefix) {
			continue
		}
		numStr := strings.TrimPrefix(s.Title, forkPrefix)
		num := 0
		fmt.Sscanf(numStr, "%d", &num)
		if num > maxNum {
			maxNum = num
		}
	}

	newTitle := fmt.Sprintf("%s_fork%d", baseTitle, maxNum+1)
	if err := RenameSession(cwd, newID, newTitle); err != nil {
		return newID, nil
	}
	return newID, nil
}

// CleanupExpiredSessions removes session files older than maxAge. Returns
// the number of removed files.
func CleanupExpiredSessions(cwd string, maxAge time.Duration) (int, error) {
	dir := projectDir(cwd)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("reading session directory: %w", err)
	}

	now := time.Now()
	removed := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if now.Sub(info.ModTime()) > maxAge {
			filePath := filepath.Join(dir, entry.Name())
			if err := os.Remove(filePath); err != nil {
				continue
			}
			removed++
		}
	}

	// Clean up empty directory
	remaining, err := os.ReadDir(dir)
	if err == nil && len(remaining) == 0 {
		os.RemoveAll(dir)
	}

	return removed, nil
}

// AppendCompactBoundary writes a compact_boundary event followed by a user
// message with the summary text to the session file.
func AppendCompactBoundary(cwd, sessionID, summaryText, trigger string, preTokens, postTokens int) error {
	dir := projectDir(cwd)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating session directory: %w", err)
	}

	filePath := sessionFilePath(cwd, sessionID)

	lastUUID, _ := readLastEventUUID(filePath)
	now := time.Now().UTC().Format(time.RFC3339)

	boundaryUUID := newUUID()
	boundary := SessionEvent{
		Type:            "compact_boundary",
		Subtype:         "compact_boundary",
		UUID:            boundaryUUID,
		Timestamp:       now,
		SessionID:       sessionID,
		Cwd:             cwd,
		ParentUUID:      nil,
		LogicalParentUUID: lastUUID,
		CompactMetadata: &CompactMetadata{
			Trigger:    trigger,
			PreTokens:  preTokens,
			PostTokens: postTokens,
		},
	}

	summaryParent := boundaryUUID
	summary := SessionEvent{
		Type:       "user",
		Message:    &agent.ChatMessage{Role: "user", Content: summaryText},
		UUID:       newUUID(),
		Timestamp:  now,
		SessionID:  sessionID,
		Cwd:        cwd,
		ParentUUID: &summaryParent,
	}

	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("opening session file: %w", err)
	}
	defer f.Close()

	boundaryData, _ := json.Marshal(boundary)
	summaryData, _ := json.Marshal(summary)

	if _, err := f.WriteString(string(boundaryData) + "\n" + string(summaryData) + "\n"); err != nil {
		return fmt.Errorf("writing compact boundary: %w", err)
	}
	return nil
}

// LoadTranscript reads a session file and returns a simplified transcript
// representation.
func LoadTranscript(cwd, sessionID string) ([]TranscriptEntry, error) {
	filePath := sessionFilePath(cwd, sessionID)
	f, err := os.Open(filePath)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	var entries []TranscriptEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		event := parseEvent(line)
		if event == nil {
			continue
		}

		switch event.Type {
		case "user":
			body := ""
			if event.Message != nil {
				body = event.Message.Content
			}
			entries = append(entries, TranscriptEntry{Kind: "user", Body: body})
		case "assistant":
			body := ""
			if event.Message != nil {
				body = event.Message.Content
			}
			entries = append(entries, TranscriptEntry{Kind: "assistant", Body: body})
		case "progress":
			body := ""
			if event.Message != nil {
				body = event.Message.Content
			}
			entries = append(entries, TranscriptEntry{Kind: "progress", Body: body})
		case "tool_call":
			input := ""
			msgBytes, _ := json.Marshal(event.Message)
			if len(msgBytes) > 0 {
				input = string(msgBytes)
			}
			entries = append(entries, TranscriptEntry{
				Kind:   "tool",
				Status: "success",
				Body:   input,
			})
		case "summary":
			entries = append(entries, TranscriptEntry{
				Kind: "assistant",
				Body: "[Context summary: compression event]",
			})
		case "compact_boundary":
			pre := "?"
			post := "?"
			if event.CompactMetadata != nil {
				pre = fmt.Sprintf("%d", event.CompactMetadata.PreTokens)
				post = fmt.Sprintf("%d", event.CompactMetadata.PostTokens)
			}
			entries = append(entries, TranscriptEntry{
				Kind: "assistant",
				Body: fmt.Sprintf("[Context compacted: %s -> %s tokens]", pre, post),
			})
		}
	}

	if len(entries) == 0 {
		return nil, nil
	}
	return entries, scanner.Err()
}
