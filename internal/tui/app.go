// Package tui implements the terminal UI for MiniCode.
// Provides animated terminal output with spinners, colored message bubbles,
// typing effects, and a status bar — all via ANSI escape codes (zero dependencies).
package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/goal"
)

// AppModel holds the TUI application state with full animation support.
type AppModel struct {
	// Core components
	renderer  *Renderer
	input     *Input
	chatView  *ChatView
	statusBar *StatusBar
	spinner   *Spinner

	// Agent integration
	modelName string
	messages  []agent.ChatMessage
	goalMgr   *goal.Manager
	running   bool

	// Runtime state
	ctx        context.Context
	cancel     context.CancelFunc
	width      int
	height     int
	isTTY      bool
	permMgr    interface{ Allow(path string) bool }

	// Callbacks (injected by CLI)
	runAgentTurn func(ctx context.Context, input string) (agent.AgentTurnOptions, error)
}

// NewAppModel creates a new TUI application model.
func NewAppModel(goalMgr *goal.Manager) *AppModel {
	width, height := TerminalSize()
	ctx, cancel := context.WithCancel(context.Background())

	isTTY := IsTTY() && IsStdoutTTY()

	return &AppModel{
		renderer:  NewRenderer(),
		input:     NewInput(),
		chatView:  NewChatView(width),
		statusBar: NewStatusBar(width),
		spinner:   NewSpinner(SpinnerDots, ""),
		goalMgr:   goalMgr,
		running:   true,
		ctx:       ctx,
		cancel:    cancel,
		width:     width,
		height:    height,
		isTTY:     isTTY,
		messages:  make([]agent.ChatMessage, 0),
	}
}

// SetModelName sets the model name displayed in the status bar.
func (m *AppModel) SetModelName(name string) {
	m.modelName = name
	m.statusBar.SetModel(name)
}

// SetRunAgentTurn sets the callback that runs a single agent turn.
func (m *AppModel) SetRunAgentTurn(fn func(ctx context.Context, input string) (agent.AgentTurnOptions, error)) {
	m.runAgentTurn = fn
}

// SetPermissionManager sets the permission manager for tool execution.
func (m *AppModel) SetPermissionManager(pm interface{ Allow(path string) bool }) {
	m.permMgr = pm
}

// Run starts the terminal UI loop with full animation support.
func (m *AppModel) Run() error {
	if !m.isTTY {
		return m.runSimple()
	}

	defer m.cancel()

	// Print welcome header
	m.renderHeader()

	for m.running {
		// Render status bar before each input
		m.renderStatusBar()

		// Read input with styled prompt
		line, err := m.input.ReadLine()
		if err != nil {
			return err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Handle built-in commands
		if m.handleCommand(line) {
			continue
		}

		// Add user message to chat
		m.chatView.AddEntry(ChatEntry{
			Role:    "user",
			Content: line,
		})

		// Display user message
		m.renderUserEntry(line)

		// Run agent turn with animation
		m.runAgentTurnWithAnimation(line)
	}

	return nil
}

// runSimple falls back to plain text output for non-TTY.
func (m *AppModel) runSimple() error {
	scanner := m.input // reuse for history, but use raw reads
	for m.running {
		line, err := scanner.ReadLineRaw()
		if err != nil {
			return err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if line == "/quit" || line == "/exit" {
			fmt.Println("Goodbye!")
			return nil
		}

		if m.handleCommand(line) {
			continue
		}

		if m.runAgentTurn != nil {
			fmt.Printf("\nAssistant: ")
			opts, err := m.runAgentTurn(m.ctx, line)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				continue}
			// Consume the returned opts (used by CLI integration)
			_ = opts
			fmt.Println()
		}
	}
	return nil
}

// handleCommand processes built-in commands. Returns true if handled.
func (m *AppModel) handleCommand(input string) bool {
	if input == "/quit" || input == "/exit" {
		if m.isTTY {
			r := NewRenderer()
			r.Color(ColorSecondary)
			r.Write("  Goodbye! 👋")
			r.Reset()
			r.Newline()
			r.Flush()
		} else {
			fmt.Println("Goodbye!")
		}
		m.running = false
		return true
	}

	if input == "/help" {
		m.renderHelp()
		return true
	}

	if input == "/clear" {
		m.chatView.Clear()
		m.messages = m.messages[:0]
		if m.isTTY {
			r := NewRenderer()
			r.Color(ColorSecondary)
			r.Dim()
			r.Write("  Conversation cleared.")
			r.Reset()
			r.Newline()
			r.Flush()
		} else {
			fmt.Println("Conversation cleared.")
		}
		return true
	}

	if input == "/tools" {
		m.renderTools()
		return true
	}

	// Handle /goal commands
	if cmd := goal.Parse(input); cmd != nil {
		result, err := m.goalMgr.HandleCommand(m.ctx, *cmd)
		if err != nil {
			m.renderError(fmt.Sprintf("Goal error: %v", err))
		} else if result != "" {
			m.renderGoalStatus(result)
		}
		return true
	}

	return false
}

// runAgentTurnWithAnimation runs a single agent turn with full visual feedback.
func (m *AppModel) runAgentTurnWithAnimation(input string) {
	if m.runAgentTurn == nil {
		m.renderError("Agent not connected")
		return
	}

	// Start thinking spinner
	m.statusBar.StartSpinner("Thinking...")
	if m.isTTY {
		m.renderStatusBar()
	}

	// Run the agent turn
	opts, err := m.runAgentTurn(m.ctx, input)

	// Stop spinner
	m.statusBar.StopSpinner()

	if err != nil {
		m.renderError(fmt.Sprintf("Error: %v", err))
		m.renderStatusBar()
		return
	}

	_ = opts

	// Render final status
	m.renderStatusBar()
}

// renderHeader prints the welcome banner.
func (m *AppModel) renderHeader() {
	if !m.isTTY {
		fmt.Println("MiniCode Go - Interactive Mode")
		fmt.Println("Type your message or /quit to exit.")
		fmt.Println()
		return
	}

	r := NewRenderer()
	width := m.width

	// Top border
	r.Color(ColorBorder)
	r.Write("  ┌")
	r.Write(strings.Repeat("─", width-4))
	r.Write("┐")
	r.Newline()

	// Title
	r.Color(ColorBorder)
	r.Write("  │ ")
	r.Color(ColorAccent)
	r.WriteBold("MiniCode Go")
	r.Reset()
	r.Color(ColorSecondary)
	r.Write(" — Interactive Mode")
	r.Reset()
	r.Color(ColorBorder)
	padding := width - 30
	if padding > 0 {
		r.Write(strings.Repeat(" ", padding))
	}
	r.Write(" │")
	r.Newline()

	// Subtitle
	r.Color(ColorBorder)
	r.Write("  │ ")
	r.Reset()
	r.Dim()
	r.Write("  Type /help for commands, /quit to exit")
	r.Reset()
	r.Color(ColorBorder)
	padding = width - 44
	if padding > 0 {
		r.Write(strings.Repeat(" ", padding))
	}
	r.Write(" │")
	r.Newline()

	// Bottom border
	r.Color(ColorBorder)
	r.Write("  └")
	r.Write(strings.Repeat("─", width-4))
	r.Write("┘")
	r.Reset()
	r.Newline()
	r.Newline()

	r.Flush()
}

// renderUserEntry renders a user message in the chat view.
func (m *AppModel) renderUserEntry(content string) {
	if !m.isTTY {
		fmt.Printf("You: %s\n", content)
		return
	}

	entry := ChatEntry{
		Role:    "user",
		Content: content,
	}
	m.chatView.AddEntry(entry)

	r := NewRenderer()
	m.chatView.RenderEntry(r, entry)
	r.Flush()
}

// renderStatusBar renders the bottom status bar.
func (m *AppModel) renderStatusBar() {
	if !m.isTTY {
		return
	}

	// Update goal state in status bar
	if m.goalMgr != nil {
		g := m.goalMgr.ActiveGoal()
		if g != nil {
			m.statusBar.SetGoalState(g.State, g.Objective)
		} else {
			m.statusBar.SetGoalState("", "")
		}
	}

	// Move cursor to status bar area and render
	r := NewRenderer()
	r.DrawSeparator(m.width)
	r.Write(m.statusBar.Render())
	r.Flush()
}

// renderHelp renders the help message.
func (m *AppModel) renderHelp() {
	if m.isTTY {
		r := NewRenderer()
		r.Color(ColorBorder)
		r.Write("  ┌─────────────────────────────────────┐")
		r.Newline()
		r.Color(ColorBorder)
		r.Write("  │ ")
		r.Color(ColorAccent)
		r.WriteBold("Commands")
		r.Reset()
		r.Color(ColorBorder)
		r.Write("                             │")
		r.Newline()
		r.Write("  │ ")
		r.Reset()
		r.Dim()
		r.Write("/help  - Show this help")
		r.Reset()
		r.Color(ColorBorder)
		r.Write("                │")
		r.Newline()
		r.Write("  │ ")
		r.Dim()
		r.Write("/quit  - Exit")
		r.Reset()
		r.Color(ColorBorder)
		r.Write("                          │")
		r.Newline()
		r.Write("  │ ")
		r.Dim()
		r.Write("/clear - Clear conversation")
		r.Reset()
		r.Color(ColorBorder)
		r.Write("             │")
		r.Newline()
		r.Write("  │ ")
		r.Dim()
		r.Write("/tools - List available tools")
		r.Reset()
		r.Color(ColorBorder)
		r.Write("            │")
		r.Newline()
		r.Write("  │ ")
		r.Dim()
		r.Write("/goal  - Set/manage objective")
		r.Reset()
		r.Color(ColorBorder)
		r.Write("             │")
		r.Newline()
		r.Color(ColorBorder)
		r.Write("  └─────────────────────────────────────┘")
		r.Reset()
		r.Newline()
		r.Flush()
	} else {
		fmt.Println("Available commands: /quit, /help, /clear, /tools, /goal")
	}
}

// renderTools renders the tool list.
func (m *AppModel) renderTools() {
	if m.isTTY {
		r := NewRenderer()
		r.Color(ColorSecondary)
		r.Dim()
		r.Write("  Tools: (use /tools in CLI mode)")
		r.Reset()
		r.Newline()
		r.Flush()
	}
}

// renderError renders an error message.
func (m *AppModel) renderError(msg string) {
	if m.isTTY {
		r := NewRenderer()
		r.Color(ColorBorder)
		r.Write("  ")
		r.Color(ColorError)
		r.WriteBold("✗ ")
		r.Reset()
		r.Color(ColorError)
		r.Write(msg)
		r.Reset()
		r.Newline()
		r.Flush()
	} else {
		fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	}
}

// renderGoalStatus renders goal status output.
func (m *AppModel) renderGoalStatus(msg string) {
	if m.isTTY {
		r := NewRenderer()
		r.Color(ColorGoal)
		r.Write("  ◎ ")
		r.Reset()
		lines := strings.Split(msg, "\n")
		for _, line := range lines {
			r.Write(line)
			r.Newline()
		}
		r.Flush()
	} else {
		fmt.Printf("Goal: %s\n", msg)
	}
}

// OnAssistantMessage is called when the agent produces an assistant message.
func (m *AppModel) OnAssistantMessage(content string) {
	m.chatView.AddEntry(ChatEntry{
		Role:    "assistant",
		Content: content,
	})

	if m.isTTY {
		r := NewRenderer()
		m.chatView.RenderEntry(r, ChatEntry{
			Role:    "assistant",
			Content: content,
		})
		r.Flush()
	} else {
		fmt.Printf("\nAssistant: %s\n", content)
	}
}

// OnToolStart is called when a tool call begins.
func (m *AppModel) OnToolStart(toolName string, input json.RawMessage) {
	m.statusBar.StartSpinner(fmt.Sprintf("Running %s...", toolName))
	if m.isTTY {
		m.chatView.AddEntry(ChatEntry{
			Role:     "tool",
			Content:  formatToolInput(input),
			ToolName: toolName,
			Status:   "running",
		})
	}
}

// OnToolResult is called when a tool call completes.
func (m *AppModel) OnToolResult(toolName string, output string, isError bool) {
	m.statusBar.StopSpinner()

	status := "success"
	if isError {
		status = "error"
	}

	m.chatView.AddEntry(ChatEntry{
		Role:     "tool",
		Content:  output,
		ToolName: toolName,
		Status:   status,
	})

	if m.isTTY {
		r := NewRenderer()
		entry := ChatEntry{
			Role:     "tool",
			Content:  output,
			ToolName: toolName,
			Status:   status,
		}
		m.chatView.RenderEntry(r, entry)
		r.Flush()
	} else {
		if isError {
			fmt.Fprintf(os.Stderr, "  [Tool Error] %s: %s\n", toolName, output)
		}
	}
}

// OnProgressMessage is called for progress updates.
func (m *AppModel) OnProgressMessage(content string) {
	m.chatView.AddEntry(ChatEntry{
		Role:    "progress",
		Content: content,
	})

	if m.isTTY {
		r := NewRenderer()
		m.chatView.RenderEntry(r, ChatEntry{
			Role:    "progress",
			Content: content,
		})
		r.Flush()
	} else {
		fmt.Printf("  [Progress] %s\n", content)
	}
}

// OnContextStats updates the context usage display.
func (m *AppModel) OnContextStats(stats *agent.ContextStats) {
	m.statusBar.SetContextUsage(stats)
}

// OnTokenUsage updates the token usage display.
func (m *AppModel) OnTokenUsage(usage *agent.ProviderUsage) {
	m.statusBar.SetTokenUsage(usage)
}

// Stop stops the TUI loop.
func (m *AppModel) Stop() {
	m.running = false
	m.cancel()
}

// Run starts the TUI application (convenience function).
func Run(goalMgr *goal.Manager) error {
	model := NewAppModel(goalMgr)
	return model.Run()
}

// formatToolInput returns a compact string representation of tool input.
func formatToolInput(input json.RawMessage) string {
	if len(input) == 0 {
		return "{}"
	}
	var compact json.RawMessage
	if err := json.Unmarshal(input, &compact); err != nil {
		return string(input)
	}
	s := string(compact)
	if len(s) > 100 {
		s = s[:97] + "..."
	}
	return s
}
