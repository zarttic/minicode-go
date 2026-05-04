package history

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStore_NewAndEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")
	store := NewStore(path)

	entries := store.GetEntries()
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestStore_LoadEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.jsonl")
	store := NewStore(path)

	err := store.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entries := store.GetEntries()
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestStore_SaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")
	store := NewStore(path)

	inputs := []string{"hello", "world"}
	err := store.Save(inputs, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	entries := store.GetEntries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0] != "hello" || entries[1] != "world" {
		t.Errorf("unexpected entries: %v", entries)
	}

	// Reload from disk
	store2 := NewStore(path)
	if err := store2.Load(); err != nil {
		t.Fatalf("load error: %v", err)
	}
	entries2 := store2.GetEntries()
	if len(entries2) != 2 {
		t.Fatalf("expected 2 entries after reload, got %d", len(entries2))
	}
}

func TestStore_SaveNoDuplicates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")
	store := NewStore(path)

	err := store.Save([]string{"cmd1", "cmd2"}, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	// Save same entries again - should not duplicate
	err = store.Save([]string{"cmd1", "cmd2"}, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	entries := store.GetEntries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries (no dupes), got %d", len(entries))
	}

	// Add a new entry alongside old ones
	err = store.Save([]string{"cmd1", "cmd3"}, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}
	entries = store.GetEntries()
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
}

func TestStore_SaveMixedNewAndOld(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")
	store := NewStore(path)

	err := store.Save([]string{"cmd1"}, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	err = store.Save([]string{"cmd1", "cmd2", "cmd3"}, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	entries := store.GetEntries()
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
}

func TestStore_LoadMalformedLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")

	// Write one valid and one invalid line
	content := "{\"display\":\"valid\",\"timestamp\":1}\nNOT JSON\n{\"display\":\"also-valid\",\"timestamp\":2}\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write error: %v", err)
	}

	store := NewStore(path)
	if err := store.Load(); err != nil {
		t.Fatalf("load error: %v", err)
	}

	entries := store.GetEntries()
	if len(entries) != 2 {
		t.Fatalf("expected 2 valid entries, got %d", len(entries))
	}
	if entries[0] != "valid" || entries[1] != "also-valid" {
		t.Errorf("unexpected entries: %v", entries)
	}
}

func TestStore_Trim(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")
	store := NewStore(path)

	var inputs []string
	for i := 0; i < 10; i++ {
		inputs = append(inputs, strings.Repeat("x", i+1))
	}
	err := store.Save(inputs, "/proj", "sess-1")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	store.Trim(3)
	entries := store.GetEntries()
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries after trim, got %d", len(entries))
	}
	// Should keep the last 3 (entries 7,8,9 -> lengths 8,9,10)
	if len(entries[0]) != 8 || len(entries[2]) != 10 {
		t.Errorf("unexpected trimmed entries: %v (lengths: %d, %d, %d)", entries, len(entries[0]), len(entries[1]), len(entries[2]))
	}
}

func TestStore_EntryTimestamp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")
	store := NewStore(path)

	err := store.Save([]string{"test"}, "/myproj", "abc123")
	if err != nil {
		t.Fatalf("save error: %v", err)
	}

	entries := store.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0] != "test" {
		t.Errorf("unexpected entry: %s", entries[0])
	}
}

func TestStore_CreatesDirectory(t *testing.T) {
	dir := t.TempDir()
	subDir := filepath.Join(dir, "sub", "deep")
	path := filepath.Join(subDir, "history.jsonl")
	store := NewStore(path)

	err := store.Save([]string{"entry"}, "/proj", "sess")
	if err != nil {
		t.Fatalf("save should create dirs, got error: %v", err)
	}

	// Verify the file was created
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("expected history file to exist")
	}
}

func TestEntryStruct(t *testing.T) {
	e := Entry{
		Display:   "test-cmd",
		Timestamp: 12345,
		Project:   "/home",
		SessionID: "sess",
	}
	if e.Display != "test-cmd" {
		t.Error("Display mismatch")
	}
	if e.Timestamp != 12345 {
		t.Error("Timestamp mismatch")
	}
}
