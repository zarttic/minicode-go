package permission

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Decision represents a user's permission decision.
type Decision string

const (
	AllowOnce        Decision = "allow_once"
	AllowAlways      Decision = "allow_always"
	AllowTurn        Decision = "allow_turn"
	AllowAllTurn     Decision = "all_all_turn"
	DenyOnce         Decision = "deny_once"
	DenyAlways       Decision = "deny_always"
	DenyWithFeedback Decision = "deny_with_feedback"
)

// Choice represents a single option in a permission prompt.
type Choice struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Decision Decision `json:"decision"`
}

// Request is sent to the prompt handler for user approval.
type Request struct {
	Kind    string   `json:"kind"` // "path" | "command" | "edit"
	Summary string   `json:"summary"`
	Details []string `json:"details"`
	Scope   string   `json:"scope"`
	Choices []Choice `json:"choices"`
}

// PromptResult is returned by the prompt handler.
type PromptResult struct {
	Decision Decision `json:"decision"`
	Feedback string   `json:"feedback,omitempty"`
}

// PromptHandler is called when user input is needed for permission approval.
type PromptHandler func(request Request) (PromptResult, error)

// Manager handles tool permission checks with persistent and session-scoped state.
type Manager struct {
	mu sync.RWMutex

	workspaceRoot string
	prompt        PromptHandler
	ready         chan struct{}

	// Persistent store (from permissions.json)
	allowedDirs  map[string]bool
	deniedDirs   map[string]bool
	allowedCmds  map[string]bool
	deniedCmds   map[string]bool
	allowedEdits map[string]bool
	deniedEdits  map[string]bool

	// Session-scoped
	sessionAllowedPaths map[string]bool
	sessionDeniedPaths  map[string]bool
	sessionAllowedCmds  map[string]bool
	sessionDeniedCmds   map[string]bool
	sessionAllowedEdits map[string]bool
	sessionDeniedEdits  map[string]bool

	// Turn-scoped
	turnAllowedEdits  map[string]bool
	turnAllowAllEdits bool
}

// NewManager creates a PermissionManager and asynchronously loads the persistent store.
func NewManager(workspaceRoot string, prompt PromptHandler) *Manager {
	m := &Manager{
		workspaceRoot:       workspaceRoot,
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
	go func() {
		m.initialize()
		close(m.ready)
	}()
	return m
}

// ensureCloseOldManager closes the ready channel on the old manager so WhenReady unblocks.
// This is used when a test calls NewManager twice; the previous manager's goroutine
// may never finish its Wait call. Not exported – only tests use it indirectly.
func (m *Manager) resetReady() {
	m.ready = make(chan struct{})
	close(m.ready)
}

func (m *Manager) initialize() {
	store, err := readPermissionStore()
	if err != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, dir := range store.AllowedDirectoryPrefixes {
		m.allowedDirs[normalizePath(dir)] = true
	}
	for _, dir := range store.DeniedDirectoryPrefixes {
		m.deniedDirs[normalizePath(dir)] = true
	}
	for _, cmd := range store.AllowedCommandPatterns {
		m.allowedCmds[cmd] = true
	}
	for _, cmd := range store.DeniedCommandPatterns {
		m.deniedCmds[cmd] = true
	}
	for _, edit := range store.AllowedEditPatterns {
		m.allowedEdits[normalizePath(edit)] = true
	}
	for _, edit := range store.DeniedEditPatterns {
		m.deniedEdits[normalizePath(edit)] = true
	}
}

// Initialize synchronously loads the persistent store and blocks until ready.
// Useful for tests that need deterministic initialization.
func (m *Manager) Initialize() error {
	<-m.ready
	return nil
}

// WhenReady blocks until the permission store has been loaded.
func (m *Manager) WhenReady() {
	<-m.ready
}

// BeginTurn clears turn-scoped permission state.
func (m *Manager) BeginTurn() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.turnAllowedEdits = make(map[string]bool)
	m.turnAllowAllEdits = false
}

// EndTurn clears turn-scoped permission state.
func (m *Manager) EndTurn() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.turnAllowedEdits = make(map[string]bool)
	m.turnAllowAllEdits = false
}

// GetSummary returns a human-readable summary of current permission state.
func (m *Manager) GetSummary() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	summary := []string{"cwd: " + m.workspaceRoot}

	extraDirs := sortedKeys(m.allowedDirs)
	if len(extraDirs) > 0 {
		summary = append(summary, "extra allowed dirs: "+strings.Join(truncateSlice(extraDirs, 4), ", "))
	} else {
		summary = append(summary, "extra allowed dirs: none")
	}

	dangerous := sortedKeys(m.allowedCmds)
	if len(dangerous) > 0 {
		summary = append(summary, "dangerous allowlist: "+strings.Join(truncateSlice(dangerous, 4), ", "))
	} else {
		summary = append(summary, "dangerous allowlist: none")
	}

	trusted := sortedKeys(m.allowedEdits)
	if len(trusted) > 0 {
		summary = append(summary, "trusted edit targets: "+strings.Join(truncateSlice(trusted, 2), ", "))
	}

	return summary
}

// persist writes the persistent store to disk.
func (m *Manager) persist() error {
	store := permissionStore{
		AllowedDirectoryPrefixes: keysSlice(m.allowedDirs),
		DeniedDirectoryPrefixes:  keysSlice(m.deniedDirs),
		AllowedCommandPatterns:   keysSlice(m.allowedCmds),
		DeniedCommandPatterns:    keysSlice(m.deniedCmds),
		AllowedEditPatterns:      keysSlice(m.allowedEdits),
		DeniedEditPatterns:       keysSlice(m.deniedEdits),
	}
	return writePermissionStore(store)
}

// EnsurePathAccess checks whether the target path is accessible.
//
// Already-inside-workspace paths auto-approve. Out-of-workscope paths are checked
// against persistent *and* session-scoped deny/allow sets. If no rule matches the
// prompt handler (when set) is consulted. A deny decision always produces an error;
// an allow decision updates the relevant in-memory set.
func (m *Manager) EnsurePathAccess(targetPath, intent string) error {
	<-m.ready

	normalizedTarget := normalizePath(targetPath)
	if isWithinDirectory(m.workspaceRoot, normalizedTarget) {
		return nil
	}

	m.mu.RLock()
	if m.sessionDeniedPaths[normalizedTarget] || matchesDirectoryPrefix(normalizedTarget, m.deniedDirs) {
		m.mu.RUnlock()
		return fmt.Errorf("access denied for path outside cwd: %s", normalizedTarget)
	}
	if m.sessionAllowedPaths[normalizedTarget] || matchesDirectoryPrefix(normalizedTarget, m.allowedDirs) {
		m.mu.RUnlock()
		return nil
	}
	prompt := m.prompt
	m.mu.RUnlock()

	if prompt == nil {
		return fmt.Errorf("path %s is outside cwd %s. Start minicode in TTY mode to approve it", normalizedTarget, m.workspaceRoot)
	}

	scopeDir := normalizedTarget
	if intent != "list" && intent != "search" {
		scopeDir = filepath.Dir(normalizedTarget)
	}

	choiceSlice := []Choice{
		{Key: "y", Label: "allow once", Decision: AllowOnce},
		{Key: "a", Label: "allow this directory", Decision: AllowAlways},
		{Key: "n", Label: "deny once", Decision: DenyOnce},
		{Key: "d", Label: "deny this directory", Decision: DenyAlways},
	}

	summary := "mini-code wants " + strings.ReplaceAll(intent, "_", " ") + " access outside the current cwd"
	details := []string{
		"cwd: " + m.workspaceRoot,
		"target: " + normalizedTarget,
		"scope directory: " + scopeDir,
	}

	result, err := prompt(Request{
		Kind:    "path",
		Summary: summary,
		Details: details,
		Scope:   scopeDir,
		Choices: choiceSlice,
	})
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	switch result.Decision {
	case AllowOnce:
		m.sessionAllowedPaths[normalizedTarget] = true
		return nil
	case AllowAlways:
		m.allowedDirs[scopeDir] = true
		m.persist() //nolint:errcheck
		return nil
	case DenyAlways:
		m.deniedDirs[scopeDir] = true
		m.persist() //nolint:errcheck
	default:
		m.sessionDeniedPaths[normalizedTarget] = true
	}
	return fmt.Errorf("access denied for path outside cwd: %s", normalizedTarget)
}

// EnsureCommand checks whether a shell command is safe to run.
//
// It first validates the command working directory path.  Then it runs the
// dangerous-command classifier; if the command is *not* dangerous the check
// is a no-op.  Dangerous commands go through the same persistent / session
// allow/deny checks, with a prompt fallback when the handler is set.
func (m *Manager) EnsureCommand(command string, args []string, cmdCwd string, forceReason string) error {
	<-m.ready

	if err := m.EnsurePathAccess(cmdCwd, "command_cwd"); err != nil {
		return err
	}

	dangerousReason := classifyDangerousCommand(command, args)
	reason := strings.TrimSpace(forceReason)
	if reason == "" {
		reason = dangerousReason
	}
	if reason == "" {
		return nil
	}

	signature := formatCommandSignature(command, args)

	m.mu.RLock()
	if m.sessionDeniedCmds[signature] || m.deniedCmds[signature] {
		m.mu.RUnlock()
		return fmt.Errorf("command denied: %s", signature)
	}
	if m.sessionAllowedCmds[signature] || m.allowedCmds[signature] {
		m.mu.RUnlock()
		return nil
	}
	prompt := m.prompt
	m.mu.RUnlock()

	if prompt == nil {
		return fmt.Errorf("command requires approval: %s. Start minicode in TTY mode to approve it", signature)
	}

	summary := "mini-code wants to run a dangerous command"
	if strings.TrimSpace(forceReason) != "" {
		summary = "mini-code wants approval for this command"
	}

	result, err := prompt(Request{
		Kind:    "command",
		Summary: summary,
		Details: []string{
			"cwd: " + cmdCwd,
			"command: " + signature,
			"reason: " + reason,
		},
		Scope: signature,
		Choices: []Choice{
			{Key: "y", Label: "allow once", Decision: AllowOnce},
			{Key: "a", Label: "always allow this command", Decision: AllowAlways},
			{Key: "n", Label: "deny once", Decision: DenyOnce},
			{Key: "d", Label: "always deny this command", Decision: DenyAlways},
		},
	})
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	switch result.Decision {
	case AllowOnce:
		m.sessionAllowedCmds[signature] = true
		return nil
	case AllowAlways:
		m.allowedCmds[signature] = true
		m.persist() //nolint:errcheck
		return nil
	case DenyAlways:
		m.deniedCmds[signature] = true
		m.persist() //nolint:errcheck
	default:
		m.sessionDeniedCmds[signature] = true
	}
	return fmt.Errorf("command denied: %s", signature)
}

// EnsureEdit verifies that an edit to the given path is allowed.
//
// Inspection order: persistent/session deny, turn allow-all, persistent/session
// allow, turn allow.  If none matched the prompt handler (when present) is
// consulted. The decision controls how the scope is escalated:
//   - once:   session-only
//   - turn:   turn-scoped (single file)
//   - all:    turn-scoped (all files)
//   - always: persisted to disk
func (m *Manager) EnsureEdit(targetPath, diffPreview string) error {
	<-m.ready

	normalizedTarget := normalizePath(targetPath)

	m.mu.RLock()
	if m.sessionDeniedEdits[normalizedTarget] || m.deniedEdits[normalizedTarget] {
		m.mu.RUnlock()
		return fmt.Errorf("edit denied: %s", normalizedTarget)
	}
	if m.sessionAllowedEdits[normalizedTarget] || m.turnAllowedEdits[normalizedTarget] || m.turnAllowAllEdits || m.allowedEdits[normalizedTarget] {
		m.mu.RUnlock()
		return nil
	}
	prompt := m.prompt
	m.mu.RUnlock()

	if prompt == nil {
		return fmt.Errorf("edit requires approval: %s. Start minicode in TTY mode to review it", normalizedTarget)
	}

	details := []string{
		"target: " + normalizedTarget,
		"",
		diffPreview,
	}

	result, err := prompt(Request{
		Kind:    "edit",
		Summary: "mini-code wants to apply a file modification",
		Details: details,
		Scope:   normalizedTarget,
		Choices: []Choice{
			{Key: "1", Label: "apply once", Decision: AllowOnce},
			{Key: "2", Label: "allow this file in this turn", Decision: AllowTurn},
			{Key: "3", Label: "allow all edits in this turn", Decision: AllowAllTurn},
			{Key: "4", Label: "always allow this file", Decision: AllowAlways},
			{Key: "5", Label: "reject once", Decision: DenyOnce},
			{Key: "6", Label: "reject and send guidance to model", Decision: DenyWithFeedback},
			{Key: "7", Label: "always reject this file", Decision: DenyAlways},
		},
	})
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	switch result.Decision {
	case AllowOnce:
		m.sessionAllowedEdits[normalizedTarget] = true
		return nil
	case AllowTurn:
		m.turnAllowedEdits[normalizedTarget] = true
		return nil
	case AllowAllTurn:
		m.turnAllowAllEdits = true
		return nil
	case AllowAlways:
		m.allowedEdits[normalizedTarget] = true
		m.persist() //nolint:errcheck
		return nil
	case DenyWithFeedback:
		guidance := strings.TrimSpace(result.Feedback)
		if guidance != "" {
			return fmt.Errorf("edit denied: %s\nUser guidance: %s", normalizedTarget, guidance)
		}
		m.sessionDeniedEdits[normalizedTarget] = true
		return fmt.Errorf("edit denied: %s", normalizedTarget)
	case DenyAlways:
		m.deniedEdits[normalizedTarget] = true
		m.persist() //nolint:errcheck
	default:
		m.sessionDeniedEdits[normalizedTarget] = true
	}
	return fmt.Errorf("edit denied: %s", normalizedTarget)
}

// --- Persistent store ---

type permissionStore struct {
	AllowedDirectoryPrefixes []string `json:"allowedDirectoryPrefixes,omitempty"`
	DeniedDirectoryPrefixes  []string `json:"deniedDirectoryPrefixes,omitempty"`
	AllowedCommandPatterns   []string `json:"allowedCommandPatterns,omitempty"`
	DeniedCommandPatterns    []string `json:"deniedCommandPatterns,omitempty"`
	AllowedEditPatterns      []string `json:"allowedEditPatterns,omitempty"`
	DeniedEditPatterns       []string `json:"deniedEditPatterns,omitempty"`
}

func permissionsFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".mini-code", "permissions.json")
}

func readPermissionStore() (permissionStore, error) {
	path := permissionsFilePath()
	var store permissionStore
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return store, nil
		}
		return store, err
	}
	if err := json.Unmarshal(data, &store); err != nil {
		return store, err
	}
	return store, nil
}

func writePermissionStore(store permissionStore) error {
	path := permissionsFilePath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// --- Helpers ---

func normalizePath(p string) string {
	return filepath.Clean(p)
}

func isWithinDirectory(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "" || rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel))
}

func matchesDirectoryPrefix(targetPath string, dirs map[string]bool) bool {
	for dir := range dirs {
		if isWithinDirectory(dir, targetPath) {
			return true
		}
	}
	return false
}

func formatCommandSignature(command string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, command)
	parts = append(parts, args...)
	return strings.TrimSpace(strings.Join(parts, " "))
}

// classifyDangerousCommand returns a human-readable reason when the command
// is considered dangerous, or nil when it is safe.
func classifyDangerousCommand(command string, args []string) string {
	normalizedArgs := make([]string, 0, len(args))
	for _, a := range args {
		t := strings.TrimSpace(a)
		if t != "" {
			normalizedArgs = append(normalizedArgs, t)
		}
	}
	signature := formatCommandSignature(command, normalizedArgs)

	if command == "git" {
		if hasAll(normalizedArgs, "reset", "--hard") {
			return "git reset --hard can discard local changes (" + signature + ")"
		}
		if sliceContains(normalizedArgs, "clean") {
			return "git clean can delete untracked files (" + signature + ")"
		}
		if hasAll(normalizedArgs, "checkout", "--") {
			return "git checkout -- can overwrite working tree files (" + signature + ")"
		}
		if sliceContains(normalizedArgs, "restore") && hasPrefixArg(normalizedArgs, "--source") {
			return "git restore --source can overwrite local files (" + signature + ")"
		}
		if sliceContains(normalizedArgs, "push") && hasAny(normalizedArgs, "--force", "-f") {
			return "git push --force rewrites remote history (" + signature + ")"
		}
	}
	if command == "npm" && sliceContains(normalizedArgs, "publish") {
		return "npm publish affects a registry outside this machine (" + signature + ")"
	}
	switch command {
	case "node", "python3", "bun", "bash", "sh":
		return command + " can execute arbitrary local code (" + signature + ")"
	}
	return ""
}

func sliceContains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}

func hasAll(slice []string, vals ...string) bool {
	for _, v := range vals {
		if !sliceContains(slice, v) {
			return false
		}
	}
	return true
}

func hasAny(slice []string, vals ...string) bool {
	for _, v := range vals {
		if sliceContains(slice, v) {
			return true
		}
	}
	return false
}

func hasPrefixArg(slice []string, prefix string) bool {
	for _, s := range slice {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func keysSlice(m map[string]bool) []string {
	keys := sortedKeys(m)
	if len(keys) == 0 {
		return nil
	}
	return keys
}

func truncateSlice(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
