package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/minicode/minicode-go/internal/agent"
)

// ChatEntry represents a single message in the chat view.
type ChatEntry struct {
	Role      string    // "user" | "assistant" | "tool" | "system" | "progress" | "thinking"
	Content   string
	ToolName  string
	Status    string    // "running" | "success" | "error"
	Timestamp time.Time
	Usage     *agent.ProviderUsage
}

// ChatView renders chat messages with ANSI styling.
type ChatView struct {
	entries     []ChatEntry
	maxWidth    int
	showTimestamps bool
}

// NewChatView creates a new ChatView with the given maximum width.
func NewChatView(maxWidth int) *ChatView {
	if maxWidth < 40 {
		maxWidth = 80
	}
	return &ChatView{
		entries:  make([]ChatEntry, 0),
		maxWidth: maxWidth,
	}
}

// AddEntry adds a message entry to the view.
func (cv *ChatView) AddEntry(entry ChatEntry) {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}
	cv.entries = append(cv.entries, entry)
}

// Clear removes all entries.
func (cv *ChatView) Clear() {
	cv.entries = cv.entries[:0]
}

// Entries returns the current entries.
func (cv *ChatView) Entries() []ChatEntry {
	return cv.entries
}

// SetMaxWidth updates the maximum rendering width.
func (cv *ChatView) SetMaxWidth(w int) {
	if w < 40 {
		w = 80
	}
	cv.maxWidth = w
}

// Render renders all entries to a string with ANSI styling.
func (cv *ChatView) Render() string {
	r := NewRenderer()
	for i, entry := range cv.entries {
		cv.RenderEntry(r, entry)
		// Add spacing between entries
		if i < len(cv.entries)-1 {
			r.Newline()
		}
	}
	return r.BufferString()
}

// RenderLast renders only the last n entries.
func (cv *ChatView) RenderLast(n int) string {
	if n <= 0 {
		return cv.Render()
	}
	r := NewRenderer()
	start := len(cv.entries) - n
	if start < 0 {
		start = 0}
	for i := start; i < len(cv.entries); i++ {
		cv.RenderEntry(r, cv.entries[i])
		if i < len(cv.entries)-1 {
			r.Newline()
		}
	}
	return r.BufferString()
}

// RenderEntry renders a single entry via the given renderer.
func (cv *ChatView) RenderEntry(r *Renderer, entry ChatEntry) {
	switch entry.Role {
	case "user":
		cv.renderUserMessage(r, entry)
	case "assistant":
		cv.renderAssistantMessage(r, entry)
	case "tool":
		cv.renderToolMessage(r, entry)
	case "system":
		cv.renderSystemMessage(r, entry)
	case "progress":
		cv.renderProgressMessage(r, entry)
	case "thinking":
		cv.renderThinkingMessage(r, entry)
	default:
		cv.renderDefaultMessage(r, entry)
	}
}

func (cv *ChatView) renderUserMessage(r *Renderer, entry ChatEntry) {
	// User message: right-aligned style with accent color
	r.Color(ColorUser)
	r.WriteBold("  You")
	r.Reset()
	r.Dim()
	if cv.showTimestamps {
		r.Write(fmt.Sprintf("  %s", entry.Timestamp.Format("15:04")))
	}
	r.Reset()
	r.Newline()

	// Message content with subtle left border
	lines := WrapText(entry.Content, cv.maxWidth-4)
	for _, line := range lines {
		r.Color(ColorBorder)
		r.Write("  │ ")
		r.Reset()
		r.WriteColored(line, ColorPrimary)
		r.Newline()
	}
}

func (cv *ChatView) renderAssistantMessage(r *Renderer, entry ChatEntry) {
	// Assistant header
	r.Color(ColorAccent)
	r.WriteBold("  ● Assistant")
	r.Reset()
	r.Dim()
	if cv.showTimestamps {
		r.Write(fmt.Sprintf("  %s", entry.Timestamp.Format("15:04")))
	}
	r.Reset()
	r.Newline()

	// Message content
	if entry.Content != "" {
		lines := WrapText(entry.Content, cv.maxWidth-4)
		for _, line := range lines {
			r.Color(ColorBorder)
			r.Write("  │ ")
			r.Reset()
			r.Write(line)
			r.Newline()
		}
	}

	// Token usage
	if entry.Usage != nil {
		r.Color(ColorBorder)
		r.Write("  │ ")
		r.Reset()
		r.Dim()
		r.Write(fmt.Sprintf("▸ Tokens: in=%d out=%d total=%d",
			entry.Usage.InputTokens, entry.Usage.OutputTokens, entry.Usage.TotalTokens))
		r.Reset()
		r.Newline()
	}
}

func (cv *ChatView) renderToolMessage(r *Renderer, entry ChatEntry) {
	// Tool call indicator with status-based coloring
	statusColor := ColorWarning
	statusIcon := "◌"
	switch entry.Status {
	case "success":
		statusColor = ColorSuccess
		statusIcon = "✓"
	case "error":
		statusColor = ColorError
		statusIcon = "✗"
	case "running":
		statusColor = ColorThinking
		statusIcon = "●"
	}

	r.Color(ColorBorder)
	r.Write("  ")

	r.Color(statusColor)
	r.WriteBold(statusIcon)
	r.Write(" ")
	if entry.ToolName != "" {
		r.WriteBold(entry.ToolName)
	}
	r.Reset()

	if entry.Content != "" {
		// Show abbreviated output for tool results
		content := entry.Content
		maxLen := cv.maxWidth - 8
		if VisibleLength(content) > maxLen {
			content = Truncate(content, maxLen)
		}
		r.Dim()
		r.Write(fmt.Sprintf(" → %s", content))
		r.Reset()
	}
	r.Newline()
}

func (cv *ChatView) renderSystemMessage(r *Renderer, entry ChatEntry) {
	r.Dim()
	r.Italic()
	r.WriteColored(fmt.Sprintf("  ▸ %s", entry.Content), ColorSecondary)
	r.Reset()
	r.Newline()
}

func (cv *ChatView) renderProgressMessage(r *Renderer, entry ChatEntry) {
	r.Color(ColorThinking)
	r.Write("  ◌ ")
	r.Reset()
	r.Dim()
	r.Write(entry.Content)
	r.Reset()
	r.Newline()
}

func (cv *ChatView) renderThinkingMessage(r *Renderer, entry ChatEntry) {
	r.Color(ColorThinking)
	r.Dim()
	r.Italic()
	r.Write("  💭 Thinking")
	if entry.Content != "" {
		r.Write(": ")
		truncated := Truncate(entry.Content, cv.maxWidth-16)
		r.Write(truncated)
	}
	r.Reset()
	r.Newline()
}

func (cv *ChatView) renderDefaultMessage(r *Renderer, entry ChatEntry) {
	r.Dim()
	r.Write(fmt.Sprintf("  %s", entry.Content))
	r.Reset()
	r.Newline()
}

// RenderToolCall renders a tool call card with input and output.
func (cv *ChatView) RenderToolCall(toolName string, input string, output string, isError bool) string {
	r := NewRenderer()
	width := cv.maxWidth - 4

	// Header
	statusColor := ColorSuccess
	statusText := "success"
	if isError {
		statusColor = ColorError
		statusText = "error"
	}

	r.Color(ColorBorder)
	r.Write("  ┌")
	r.Write(strings.Repeat("─", width))
	r.Write("┐")
	r.Newline()

	// Tool name + status
	r.Color(ColorBorder)
	r.Write("  │ ")
	r.Color(ColorAccent)
	r.WriteBold(toolName)
	r.Reset()
	r.Write(" ")
	r.Color(statusColor)
	r.Write(fmt.Sprintf("(%s)", statusText))
	r.Reset()
	r.Color(ColorBorder)
	r.Write(strings.Repeat(" ", width-VisibleLength(toolName)-len(statusText)-3))
	r.Write("│")
	r.Newline()

	// Separator
	r.Color(ColorBorder)
	r.Write("  ├")
	r.Write(strings.Repeat("─", width))
	r.Write("┤")
	r.Newline()

	// Output (truncated)
	if output != "" {
		lines := WrapText(output, width-2)
		maxLines := 5
		for i, line := range lines {
			if i >= maxLines {
				r.Color(ColorBorder)
				r.Write("  │ ")
				r.Dim()
				r.Write(fmt.Sprintf("... (%d more lines)", len(lines)-maxLines))
				r.Reset()
				break
			}
			r.Color(ColorBorder)
			r.Write("  │ ")
			r.Reset()
			if isError {
				r.Color(ColorError)
			}
			r.Write(line)
			r.Reset()
			r.Newline()
		}
	}

	// Bottom border
	r.Color(ColorBorder)
	r.Write("  └")
	r.Write(strings.Repeat("─", width))
	r.Write("┘")
	r.Reset()
	r.Newline()

	return r.BufferString()
}

// RenderTypingEffect renders text with a character-by-character typing animation.
// It writes directly to stdout for real-time effect.
func (cv *ChatView) RenderTypingEffect(content string, delay time.Duration) {
	r := NewRenderer()
	r.Color(ColorAccent)
	r.WriteBold("  ● Assistant")
	r.Reset()
	r.Newline()
	r.Color(ColorBorder)
	r.Write("  │ ")
	r.Reset()

	for _, ch := range content {
		r.FlushRaw(string(ch))
		time.Sleep(delay)
	}
	r.Newline()
}

// SetShowTimestamps enables or disables timestamp display.
func (cv *ChatView) SetShowTimestamps(show bool) {
	cv.showTimestamps = show
}
