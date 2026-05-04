package tui

import (
	"strings"
	"testing"
)

func TestNewInput(t *testing.T) {
	in := NewInput()
	if in == nil {
		t.Fatal("NewInput returned nil")
	}
	if in.prompt != "You: " {
		t.Errorf("default prompt should be 'You: ', got %q", in.prompt)
	}
	if in.history == nil {
		t.Error("history should be initialized")
	}
}

func TestSetPrompt(t *testing.T) {
	in := NewInput()
	in.SetPrompt(">>> ")
	if in.prompt != ">>> " {
		t.Errorf("prompt should be '>>> ', got %q", in.prompt)
	}
}

func TestSetPlaceholder(t *testing.T) {
	in := NewInput()
	in.SetPlaceholder("Type something...")
	if in.placeholder != "Type something..." {
		t.Errorf("placeholder should be set, got %q", in.placeholder)
	}
}

func TestReadLineRawOutput(t *testing.T) {
	// We can't easily test ReadLineRaw with stdin mocking,
	// but we can verify the prompt field is set correctly.
	in := NewInput()
	in.SetPrompt("test> ")
	if in.prompt != "test> " {
		t.Error("SetPrompt should update prompt for ReadLineRaw")
	}
}

func TestReadLineStyledOutput(t *testing.T) {
	// Verify ReadLine produces styled output by checking the renderer
	// Since we can't mock stdin easily, just verify the renderer works
	r := NewRenderer()
	r.Color(ColorUser)
	r.WriteBold("  You")
	r.Reset()
	r.Color(ColorBorder)
	r.Write(" › ")
	r.Reset()

	s := r.BufferString()
	if !strings.Contains(s, "You") {
		t.Error("Styled prompt should contain 'You'")
	}
	if !strings.Contains(s, "\033[1m") {
		t.Error("Styled prompt should contain bold code")
	}
}

func TestIsTTY(t *testing.T) {
	// Just verify it doesn't panic — result depends on environment
	_ = IsTTY()
}

func TestIsStdoutTTY(t *testing.T) {
	// Just verify it doesn't panic — result depends on environment
	_ = IsStdoutTTY()
}

func TestTerminalSize(t *testing.T) {
	w, h := TerminalSize()
	if w != 80 {
		t.Errorf("default width should be 80, got %d", w)
	}
	if h != 24 {
		t.Errorf("default height should be 24, got %d", h)
	}
}
