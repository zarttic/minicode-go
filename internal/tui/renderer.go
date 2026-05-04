// Package tui provides terminal UI rendering for MiniCode.
package tui

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"sync"
)

// ANSI escape code helpers.
const (
	esc          = "\033["
	reset        = esc + "0m"
	bold         = esc + "1m"
	dim          = esc + "2m"
	italic       = esc + "3m"
	underline    = esc + "4m"
	blink        = esc + "5m"
	reverse      = esc + "7m"
	strikethrough = esc + "9m"

	// Cursor control
	cursorUp      = esc + "%dA"
	cursorDown    = esc + "%dB"
	cursorRight   = esc + "%dC"
	cursorLeft    = esc + "%dD"
	cursorTo      = esc + "%d;%dH"
	cursorSave    = esc + "s"
	cursorRestore = esc + "u"

	// Screen control
	clearScreen    = esc + "2J"
	clearLine      = esc + "2K"
	clearLineEnd   = esc + "0K"
	clearLineStart = esc + "1K"
)

// Color constants (ANSI 256-color palette).
const (
	ColorDefault   = 0
	ColorPrimary   = 33  // Blue — user messages
	ColorSecondary = 245 // Gray — system/dim text
	ColorSuccess   = 40  // Green — tool success
	ColorError     = 196 // Red — tool error
	ColorWarning   = 178 // Yellow — warnings
	ColorThinking  = 141 // Purple — thinking state
	ColorAccent    = 208 // Orange — highlights
	ColorUser      = 39  // Light blue — user name
	ColorTool      = 250 // Light gray — tool output
	ColorBorder    = 240 // Dark gray — borders
	ColorGoal      = 213 // Pink — goal indicator
)

// Renderer provides buffered ANSI terminal output.
// It accumulates output in a buffer and flushes it atomically to minimize flicker.
type Renderer struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	output *os.File
	dirty  bool
}

// NewRenderer creates a new Renderer writing to stdout.
func NewRenderer() *Renderer {
	return &Renderer{output: os.Stdout}
}

// NewRendererToFile creates a new Renderer writing to a specific file.
func NewRendererToFile(f *os.File) *Renderer {
	return &Renderer{output: f}
}

// Reset clears all formatting.
func (r *Renderer) Reset() {
	r.buf.WriteString(reset)
}

// Bold enables bold text.
func (r *Renderer) Bold() {
	r.buf.WriteString(bold)
}

// Dim enables dim text.
func (r *Renderer) Dim() {
	r.buf.WriteString(dim)
}

// Italic enables italic text.
func (r *Renderer) Italic() {
	r.buf.WriteString(italic)
}

// Underline enables underline.
func (r *Renderer) Underline() {
	r.buf.WriteString(underline)
}

// Color sets the foreground color (256-color).
func (r *Renderer) Color(c int) {
	r.buf.WriteString(fmt.Sprintf("%s38;5;%dm", esc, c))
}

// ColorRGB sets approximate color from RGB using 256-color cube.
func (r *Renderer) ColorRGB(red, green, blue int) {
	rr := (red * 5) / 255
	g := (green * 5) / 255
	b := (blue * 5) / 255
	idx := 16 + 36*rr + 6*g + b
	r.buf.WriteString(fmt.Sprintf("%s38;5;%dm", esc, idx))
}

// BGColor sets the background color (256-color).
func (r *Renderer) BGColor(c int) {
	r.buf.WriteString(fmt.Sprintf("%s48;5;%dm", esc, c))
}

// Write writes plain text.
func (r *Renderer) Write(s string) {
	r.buf.WriteString(s)
	r.dirty = true
}

// WriteColored writes text with the given foreground color.
func (r *Renderer) WriteColored(s string, color int) {
	r.Color(color)
	r.buf.WriteString(s)
	r.Reset()
	r.dirty = true
}

// WriteBold writes bold text.
func (r *Renderer) WriteBold(s string) {
	r.Bold()
	r.buf.WriteString(s)
	r.Reset()
	r.dirty = true
}

// WriteDim writes dimmed text.
func (r *Renderer) WriteDim(s string) {
	r.Dim()
	r.buf.WriteString(s)
	r.Reset()
	r.dirty = true
}

// WriteStyled writes text with multiple style attributes.
func (r *Renderer) WriteStyled(s string, color int, bold bool) {
	if bold {
		r.Bold()
	}
	r.Color(color)
	r.buf.WriteString(s)
	r.Reset()
	r.dirty = true
}

// Newline writes a newline.
func (r *Renderer) Newline() {
	r.buf.WriteByte('\n')
	r.dirty = true
}

// MoveCursorUp moves the cursor up n lines.
func (r *Renderer) MoveCursorUp(n int) {
	if n <= 0 {
		return
	}
	r.buf.WriteString(fmt.Sprintf(cursorUp, n))
}

// MoveCursorDown moves the cursor down n lines.
func (r *Renderer) MoveCursorDown(n int) {
	if n <= 0 {
		return
	}
	r.buf.WriteString(fmt.Sprintf(cursorDown, n))
}

// MoveCursorLeft moves the cursor left n columns.
func (r *Renderer) MoveCursorLeft(n int) {
	if n <= 0 {
		return
	}
	r.buf.WriteString(fmt.Sprintf(cursorLeft, n))
}

// MoveCursorRight moves the cursor right n columns.
func (r *Renderer) MoveCursorRight(n int) {
	if n <= 0 {
		return
	}
	r.buf.WriteString(fmt.Sprintf(cursorRight, n))
}

// MoveCursorTo moves the cursor to a specific row and column (1-indexed).
func (r *Renderer) MoveCursorTo(row, col int) {
	r.buf.WriteString(fmt.Sprintf(cursorTo, row, col))
}

// SaveCursor saves the current cursor position.
func (r *Renderer) SaveCursor() {
	r.buf.WriteString(cursorSave)
}

// RestoreCursor restores the saved cursor position.
func (r *Renderer) RestoreCursor() {
	r.buf.WriteString(cursorRestore)
}

// ClearScreen clears the entire screen and moves cursor to top-left.
func (r *Renderer) ClearScreen() {
	r.buf.WriteString(clearScreen)
	r.buf.WriteString(fmt.Sprintf(cursorTo, 1, 1))
}

// ClearLine clears the current line.
func (r *Renderer) ClearLine() {
	r.buf.WriteString(clearLine)
}

// ClearLineFromCursor clears from cursor to end of line.
func (r *Renderer) ClearLineFromCursor() {
	r.buf.WriteString(clearLineEnd)
}

// ClearLineToCursor clears from start of line to cursor.
func (r *Renderer) ClearLineToCursor() {
	r.buf.WriteString(clearLineStart)
}

// Flush writes the buffered content to the output and clears the buffer.
func (r *Renderer) Flush() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.dirty {
		return nil
	}
	_, err := r.output.Write(r.buf.Bytes())
	r.buf.Reset()
	r.dirty = false
	return err
}

// FlushRaw writes raw data directly to output, bypassing the buffer.
func (r *Renderer) FlushRaw(s string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, err := r.output.WriteString(s)
	return err
}

// BufferString returns the current buffer content as a string without flushing.
func (r *Renderer) BufferString() string {
	return r.buf.String()
}

// ResetBuffer clears the buffer without flushing.
func (r *Renderer) ResetBuffer() {
	r.buf.Reset()
	r.dirty = false
}

// DrawBox draws a simple box with a title.
func (r *Renderer) DrawBox(title string, width int) {
	if width < 4 {
		width = 4
	}
	r.Color(ColorBorder)
	r.Write("┌")
	r.Write(strings.Repeat("─", width-2))
	r.Write("┌")
	r.Newline()

	if title != "" {
		r.Color(ColorBorder)
		r.Write("│ ")
		r.Color(ColorAccent)
		r.WriteBold(title)
		r.Color(ColorBorder)
		padding := width - 4 - len(title)
		if padding > 0 {
			r.Write(strings.Repeat(" ", padding))
		}
		r.Write(" │")
		r.Newline()
		r.Write("├")
		r.Write(strings.Repeat("─", width-2))
		r.Write("┤")
		r.Newline()
	}
}

// DrawBoxEnd draws the bottom of a box.
func (r *Renderer) DrawBoxEnd(width int) {
	if width < 4 {
		width = 4
	}
	r.Color(ColorBorder)
	r.Write("└")
	r.Write(strings.Repeat("─", width-2))
	r.Write("┘")
	r.Reset()
	r.Newline()
}

// DrawSeparator draws a horizontal separator line.
func (r *Renderer) DrawSeparator(width int) {
	r.Color(ColorBorder)
	r.Write(strings.Repeat("─", width))
	r.Reset()
	r.Newline()
}

// DrawThickSeparator draws a thick horizontal separator.
func (r *Renderer) DrawThickSeparator(width int) {
	r.Color(ColorBorder)
	r.Write(strings.Repeat("━", width))
	r.Reset()
	r.Newline()
}

// DrawVerticalSeparator draws a vertical bar character.
func (r *Renderer) DrawVerticalSeparator() {
	r.Color(ColorBorder)
	r.Write("│")
	r.Reset()
}

// PadRight pads a string to the given width.
func PadRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}

// PadLeft pads a string to the given width on the left.
func PadLeft(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return strings.Repeat(" ", width-len(s)) + s
}

// Truncate truncates a string to maxLen, adding "..." if truncated.
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// StripANSI removes ANSI escape codes from a string.
// Handles CSI sequences (ESC [ <params> <final byte>) and other ESC sequences.
func StripANSI(s string) string {
	result := make([]byte, 0, len(s))
	inEscape := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\033' {
			inEscape = true
			continue
		}
		if inEscape {
			// For ESC [, skip the [ and then all param bytes until final byte
			// For other ESC sequences, just skip until final byte
			if c == '[' {
				// CSI sequence: skip all bytes until a letter (0x40-0x7E)
				i++
				for i < len(s) {
					if s[i] >= 0x40 && s[i] <= 0x7E {
						inEscape = false
						break
					}
					i++
				}
				if i >= len(s) {
					inEscape = false
				}
				continue
			}
			// Non-CSI ESC sequence: skip until final byte
			if c >= 0x40 && c <= 0x7E {
				inEscape = false
			}
			continue
		}
		result = append(result, c)
	}
	return string(result)
}

// VisibleLength returns the visible length of a string (excluding ANSI codes).
func VisibleLength(s string) int {
	return len(StripANSI(s))
}

// WrapText wraps text to the given width, preserving ANSI codes.
func WrapText(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}
	var lines []string
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}
	current := words[0]
	for _, w := range words[1:] {
		if VisibleLength(current)+1+VisibleLength(w) <= width {
			current += " " + w
		} else {
			lines = append(lines, current)
			current = w
		}
	}
	lines = append(lines, current)
	return lines
}
