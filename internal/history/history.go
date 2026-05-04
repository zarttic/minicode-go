package history

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const maxEntries = 500

// Entry represents a single history line.
type Entry struct {
	Display   string `json:"display"`
	Timestamp int64  `json:"timestamp"`
	Project   string `json:"project"`
	SessionID string `json:"sessionId"`
}

// Store manages conversation history persisted as JSONL.
type Store struct {
	mu       sync.Mutex
	filePath string
	entries  []Entry
}

// NewStore creates a history store that reads/writes the given file path.
func NewStore(filePath string) *Store {
	return &Store{
		filePath: filePath,
	}
}

// Load reads existing entries from the history file.
func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries = nil
	f, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var e Entry
		if err := json.Unmarshal(line, &e); err != nil {
			continue // skip malformed lines
		}
		if e.Display != "" {
			s.entries = append(s.entries, e)
		}
	}
	return scanner.Err()
}

// Save appends new entries to the history file and trims to maxEntries.
func (s *Store) Save(entries []string, cwd, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Determine which entries are new
	existingSet := make(map[string]bool)
	for _, e := range s.entries {
		existingSet[e.Display] = true
	}

	var newEntries []string
	for _, display := range entries {
		if !existingSet[display] {
			newEntries = append(newEntries, display)
		}
	}

	if len(newEntries) == 0 {
		return nil
	}

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}

	// Append new entries
	f, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	now := time.Now().UnixMilli()
	for _, display := range newEntries {
		e := Entry{
			Display:   display,
			Timestamp: now,
			Project:   cwd,
			SessionID: sessionID,
		}
		s.entries = append(s.entries, e)
		data, err := json.Marshal(e)
		if err != nil {
			continue
		}
		if _, err := f.Write(data); err != nil {
			return err
		}
		if _, err := f.Write([]byte{'\n'}); err != nil {
			return err
		}
	}

	// Trim if needed
	return s.trimLocked()
}

// GetEntries returns all display strings in order.
func (s *Store) GetEntries() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]string, 0, len(s.entries))
	for _, e := range s.entries {
		result = append(result, e.Display)
	}
	return result
}

// Trim removes oldest entries so that at most maxEntries remain.
func (s *Store) Trim(max int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.trimTo(max)
}

func (s *Store) trimLocked() error {
	if len(s.entries) <= maxEntries {
		return nil
	}

	kept := s.entries[len(s.entries)-maxEntries:]
	data := make([]byte, 0, len(kept)*128)
	for _, e := range kept {
		b, err := json.Marshal(e)
		if err != nil {
			continue
		}
		data = append(data, b...)
		data = append(data, '\n')
	}
	if err := os.WriteFile(s.filePath, data, 0o644); err != nil {
		return err
	}
	s.entries = kept
	return nil
}

func (s *Store) trimTo(max int) {
	if len(s.entries) <= max {
		return
	}
	s.entries = s.entries[len(s.entries)-max:]
}
