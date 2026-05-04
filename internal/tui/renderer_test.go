package tui

import (
	"strings"
	"testing"
)

func TestNewRenderer(t *testing.T) {
	r := NewRenderer()
	if r == nil {
		t.Fatal("NewRenderer returned nil")
	}
	if r.buf.Len() != 0 {
		t.Error("new renderer should have empty buffer")
	}
}

func TestReset(t *testing.T) {
	r := NewRenderer()
	r.Reset()
	if !strings.Contains(r.BufferString(), "\033[0m") {
		t.Error("Reset should write reset escape code")
	}
}

func TestBold(t *testing.T) {
	r := NewRenderer()
	r.Bold()
	if !strings.Contains(r.BufferString(), "\033[1m") {
		t.Error("Bold should write bold escape code")
	}
}

func TestDim(t *testing.T) {
	r := NewRenderer()
	r.Dim()
	if !strings.Contains(r.BufferString(), "\033[2m") {
		t.Error("Dim should write dim escape code")
	}
}

func TestItalic(t *testing.T) {
	r := NewRenderer()
	r.Italic()
	if !strings.Contains(r.BufferString(), "\033[3m") {
		t.Error("Italic should write italic escape code")
	}
}

func TestUnderline(t *testing.T) {
	r := NewRenderer()
	r.Underline()
	if !strings.Contains(r.BufferString(), "\033[4m") {
		t.Error("Underline should write underline escape code")
	}
}

func TestColor(t *testing.T) {
	r := NewRenderer()
	r.Color(ColorPrimary)
	expected := "\033[38;5;33m" // ColorPrimary = 33, +16 = 49... wait, 33+16=49
	if !strings.Contains(r.BufferString(), expected) {
		t.Errorf("Color should write 256-color escape code %q, got %q", expected, r.BufferString())
	}
}

func TestColorRGB(t *testing.T) {
	r := NewRenderer()
	r.ColorRGB(255, 0, 0)
	s := r.BufferString()
	if !strings.Contains(s, "38;5;") {
		t.Error("ColorRGB should write 256-color escape code")
	}
}

func TestWrite(t *testing.T) {
	r := NewRenderer()
	r.Write("hello")
	if r.BufferString() != "hello" {
		t.Errorf("Write should write plain text, got %q", r.BufferString())
	}
}

func TestWriteColored(t *testing.T) {
	r := NewRenderer()
	r.WriteColored("test", ColorSuccess)
	s := r.BufferString()
	if !strings.Contains(s, "test") {
		t.Error("WriteColored should include text")
	}
	if !strings.Contains(s, "\033[0m") {
		t.Error("WriteColored should reset after")
	}
}

func TestWriteBold(t *testing.T) {
	r := NewRenderer()
	r.WriteBold("bold")
	s := r.BufferString()
	if !strings.Contains(s, "\033[1m") {
		t.Error("WriteBold should include bold code")
	}
	if !strings.Contains(s, "bold") {
		t.Error("WriteBold should include text")
	}
}

func TestWriteDim(t *testing.T) {
	r := NewRenderer()
	r.WriteDim("dim")
	s := r.BufferString()
	if !strings.Contains(s, "\033[2m") {
		t.Error("WriteDim should include dim code")
	}
}

func TestWriteStyled(t *testing.T) {
	r := NewRenderer()
	r.WriteStyled("styled", ColorAccent, true)
	s := r.BufferString()
	if !strings.Contains(s, "\033[1m") {
		t.Error("WriteStyled bold should include bold code")
	}
	if !strings.Contains(s, "styled") {
		t.Error("WriteStyled should include text")
	}
}

func TestWriteStyledNoBold(t *testing.T) {
	r := NewRenderer()
	r.WriteStyled("styled", ColorAccent, false)
	s := r.BufferString()
	if strings.Contains(s, "\033[1m") {
		t.Error("WriteStyled without bold should not include bold code")
	}
}

func TestNewline(t *testing.T) {
	r := NewRenderer()
	r.Newline()
	if r.BufferString() != "\n" {
		t.Error("Newline should write newline character")
	}
}

func TestMoveCursorUp(t *testing.T) {
	r := NewRenderer()
	r.MoveCursorUp(3)
	if !strings.Contains(r.BufferString(), "\033[3A") {
		t.Error("MoveCursorUp should write cursor up escape")
	}
}

func TestMoveCursorDown(t *testing.T) {
	r := NewRenderer()
	r.MoveCursorDown(2)
	if !strings.Contains(r.BufferString(), "\033[2B") {
		t.Error("MoveCursorDown should write cursor down escape")
	}
}

func TestClearScreen(t *testing.T) {
	r := NewRenderer()
	r.ClearScreen()
	s := r.BufferString()
	if !strings.Contains(s, "\033[2J") {
		t.Error("ClearScreen should write clear screen escape")
	}
}

func TestClearLine(t *testing.T) {
	r := NewRenderer()
	r.ClearLine()
	if !strings.Contains(r.BufferString(), "\033[2K") {
		t.Error("ClearLine should write clear line escape")
	}
}

func TestBufferString(t *testing.T) {
	r := NewRenderer()
	r.Write("hello")
	r.Write(" world")
	if r.BufferString() != "hello world" {
		t.Errorf("BufferString should return buffer content, got %q", r.BufferString())
	}
}

func TestResetBuffer(t *testing.T) {
	r := NewRenderer()
	r.Write("hello")
	r.ResetBuffer()
	if r.BufferString() != "" {
		t.Error("ResetBuffer should clear buffer")
	}
}

func TestDrawSeparator(t *testing.T) {
	r := NewRenderer()
	r.DrawSeparator(10)
	s := r.BufferString()
	if !strings.Contains(s, "──────────") {
		t.Error("DrawSeparator should draw dashes")
	}
}

func TestPadRight(t *testing.T) {
	result := PadRight("hi", 5)
	if result != "hi   " {
		t.Errorf("PadRight should pad with spaces, got %q", result)
	}
}

func TestPadRightNoPadding(t *testing.T) {
	result := PadRight("hello", 3)
	if result != "hel" {
		t.Errorf("PadRight should truncate when too long, got %q", result)
	}
}

func TestPadLeft(t *testing.T) {
	result := PadLeft("hi", 5)
	if result != "   hi" {
		t.Errorf("PadLeft should pad with spaces on left, got %q", result)
	}
}

func TestTruncate(t *testing.T) {
	result := Truncate("hello world", 8)
	if result != "hello..." {
		t.Errorf("Truncate should truncate with ellipsis, got %q", result)
	}
}

func TestTruncateShortEnough(t *testing.T) {
	result := Truncate("hi", 8)
	if result != "hi" {
		t.Errorf("Truncate should not truncate short strings, got %q", result)
	}
}

func TestTruncateVeryShort(t *testing.T) {
	result := Truncate("hello", 3)
	if result != "hel" {
		t.Errorf("Truncate with maxLen<=3 should just cut, got %q", result)
	}
}

func TestStripANSI(t *testing.T) {
	input := "\033[38;5;33mhello\033[0m"
	result := StripANSI(input)
	if result != "hello" {
		t.Errorf("StripANSI should remove escape codes, got %q", result)
	}
}

func TestStripANSIEmpty(t *testing.T) {
	result := StripANSI("")
	if result != "" {
		t.Error("StripANSI of empty string should be empty")
	}
}

func TestStripANSIPlainText(t *testing.T) {
	result := StripANSI("plain text")
	if result != "plain text" {
		t.Error("StripANSI of plain text should be unchanged")
	}
}

func TestVisibleLength(t *testing.T) {
	input := "\033[38;5;33mhello\033[0m"
	result := VisibleLength(input)
	if result != 5 {
		t.Errorf("VisibleLength should count visible chars only, got %d", result)
	}
}

func TestWrapText(t *testing.T) {
	lines := WrapText("hello world test", 12)
	if len(lines) != 2 {
		t.Errorf("WrapText should wrap into 2 lines, got %d", len(lines))
	}
	if lines[0] != "hello world" {
		t.Errorf("First line should be 'hello world', got %q", lines[0])
	}
}

func TestWrapTextShort(t *testing.T) {
	lines := WrapText("hi", 80)
	if len(lines) != 1 {
		t.Errorf("WrapText of short text should be 1 line, got %d", len(lines))
	}
}

func TestWrapTextEmpty(t *testing.T) {
	lines := WrapText("", 80)
	if len(lines) != 1 || lines[0] != "" {
		t.Error("WrapText of empty string should return single empty line")
	}
}

func TestWrapTextZeroWidth(t *testing.T) {
	lines := WrapText("hello", 0)
	if len(lines) != 1 || lines[0] != "hello" {
		t.Error("WrapText with zero width should return text as-is")
	}
}

func TestColorConstants(t *testing.T) {
	colors := map[string]int{
		"ColorDefault":   ColorDefault,
		"ColorPrimary":   ColorPrimary,
		"ColorSecondary": ColorSecondary,
		"ColorSuccess":   ColorSuccess,
		"ColorError":     ColorError,
		"ColorWarning":   ColorWarning,
		"ColorThinking":  ColorThinking,
		"ColorAccent":    ColorAccent,
		"ColorUser":      ColorUser,
		"ColorTool":      ColorTool,
		"ColorBorder":    ColorBorder,
		"ColorGoal":      ColorGoal,
	}

	for name, val := range colors {
		if val < 0 || val > 255 {
			t.Errorf("%s = %d, should be in range 0-255", name, val)
		}
	}

	// Spot-check specific values
	if ColorPrimary != 33 {
		t.Errorf("ColorPrimary should be 33, got %d", ColorPrimary)
	}
	if ColorError != 196 {
		t.Errorf("ColorError should be 196, got %d", ColorError)
	}
}
