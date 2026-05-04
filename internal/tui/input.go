package tui

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/minicode/minicode-go/internal/history"
)

// Input handles user input with visual feedback.
type Input struct {
	prompt      string
	history     *history.Store
	buf         strings.Builder
	cursorPos   int
	placeholder string
}

// NewInput creates a new Input component.
func NewInput() *Input {
	dir := filepath.Join(os.TempDir(), "minicode-go-history")
	os.MkdirAll(dir, 0o755)
	return &Input{
		prompt:  "You: ",
		history: history.NewStore(filepath.Join(dir, "history.jsonl")),
	}
}

// SetPrompt sets the input prompt string.
func (in *Input) SetPrompt(prompt string) {
	in.prompt = prompt
}

// SetPlaceholder sets placeholder text shown when input is empty.
func (in *Input) SetPlaceholder(text string) {
	in.placeholder = text
}

// ReadLine reads a line of input with the styled prompt.
func (in *Input) ReadLine() (string, error) {
	r := NewRenderer()

	// Render prompt with styling
	r.Color(ColorUser)
	r.WriteBold("  You")
	r.Reset()
	r.Color(ColorBorder)
	r.Write(" › ")
	r.Reset()

	if err := r.Flush(); err != nil {
		return "", err
	}

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", nil
	}

	line := scanner.Text()

	// Save to history if non-empty
	if strings.TrimSpace(line) != "" {
		in.history.Save([]string{line}, "", "")
	}

	return line, nil
}

// ReadLineRaw reads a line of input without styling (for non-TTY fallback).
func (in *Input) ReadLineRaw() (string, error) {
	fmt.Print(in.prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", nil
	}
	return scanner.Text(), nil
}

// IsTTY returns true if stdin is connected to a terminal.
func IsTTY() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// IsStdoutTTY returns true if stdout is connected to a terminal.
func IsStdoutTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// TerminalSize returns the terminal width and height.
func TerminalSize() (width, height int) {
	// Default size
	return 80, 24
}
