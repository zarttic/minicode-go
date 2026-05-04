package goal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Store persists a Goal to disk so it survives session restarts.
type Store struct {
	mu       sync.Mutex
	filePath string
}

// NewStore creates a goal store for the given working directory.
// The goal file is stored at ~/.mini-code/projects/<project-dir>/goal.json.
func NewStore(cwd string) *Store {
	dir := projectDir(cwd)
	return &Store{filePath: filepath.Join(dir, "goal.json")}
}

// Read loads the goal from disk. Returns nil, nil if no goal is persisted.
func (s *Store) Read() (*Goal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading goal file: %w", err)
	}
	var g Goal
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("parsing goal file: %w", err)
	}
	return &g, nil
}

// Write persists the goal to disk.
func (s *Store) Write(g *Goal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g.UpdatedAt = time.Now().UTC()
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating goal directory: %w", err)
	}
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling goal: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(s.filePath, data, 0o644); err != nil {
		return fmt.Errorf("writing goal file: %w", err)
	}
	return nil
}

// Clear removes the persisted goal file.
func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(s.filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing goal file: %w", err)
	}
	return nil
}

// projectDir converts a working directory path to the goal storage directory,
// following the same convention as session.projectDir.
func projectDir(cwd string) string {
	home, _ := os.UserHomeDir()
	base := os.Getenv("MINI_CODE_HOME")
	if base == "" {
		base = filepath.Join(home, ".mini-code")
	}
	dirName := regexp.MustCompile(`[/\\:]+`).ReplaceAllString(cwd, "-")
	dirName = strings.TrimLeft(dirName, "-")
	return filepath.Join(base, "projects", dirName)
}
