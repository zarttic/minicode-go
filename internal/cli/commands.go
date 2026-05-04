// Package cli implements the command-line interface for MiniCode.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/goal"
	"github.com/minicode/minicode-go/internal/permission"
	"github.com/minicode/minicode-go/internal/provider"
	"github.com/minicode/minicode-go/internal/session"
	"github.com/minicode/minicode-go/internal/tool"
)

// App holds the CLI application state.
type App struct {
	cfg          *config.RuntimeConfig
	adapter      agent.ModelAdapter
	toolRegistry *tool.Registry
	sessionID    string
	messages     []agent.ChatMessage
	goalMgr      *goal.Manager
	cwd          string
}

// NewApp creates a new CLI application.
func NewApp() (*App, error) {
	cfg, err := config.LoadRuntimeConfig()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	registry := tool.CreateDefaultToolRegistry()

	goalMgr, err := goal.NewManager(cwd)
	if err != nil {
		return nil, fmt.Errorf("initializing goal manager: %w", err)
	}
	registry.Register(goal.ProgressTool(goalMgr))

	adapter, err := provider.NewAdapter(cfg, registry)
	if err != nil {
		return nil, fmt.Errorf("creating adapter: %w", err)
	}

	return &App{
		cfg:          cfg,
		adapter:      adapter,
		toolRegistry: registry,
		messages: []agent.ChatMessage{
			{Role: "system", Content: defaultSystemPrompt()},
		},
		goalMgr: goalMgr,
		cwd:     cwd,
	}, nil
}

// RunInteractive starts an interactive CLI session.
func (a *App) RunInteractive(ctx context.Context) error {
	fmt.Printf("MiniCode Go - Model: %s\n", a.adapter.Name())
	fmt.Println("Type your message, /quit to exit, /goal <objective> to set a goal.")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\nYou: ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "/quit" || input == "/exit" {
			fmt.Println("Goodbye!")
			return nil
		}

		if input == "/help" {
			fmt.Println("Available commands: /quit, /help, /clear, /tools, /goal")
			continue
		}

		if input == "/clear" {
			a.messages = a.messages[:0]
			a.messages = append(a.messages, agent.ChatMessage{
				Role:    "system",
				Content: defaultSystemPrompt(),
			})
			fmt.Println("Conversation cleared.")
			continue
		}

		if input == "/tools" {
			for _, def := range a.toolRegistry.List() {
				fmt.Printf("  %s - %s\n", def.Name, def.Description)
			}
			continue
		}

		// Handle /goal commands
		if cmd := goal.Parse(input); cmd != nil {
			result, err := a.goalMgr.HandleCommand(ctx, *cmd)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Goal error: %v\n", err)
			} else if result != "" {
				fmt.Printf("Goal: %s\n", result)
			}
			continue
		}

		// Run agent turn with goal support
		a.messages = append(a.messages, agent.ChatMessage{
			Role:    "user",
			Content: input,
		})

		permMgr := permission.NewManager(a.cwd, nil)

		resultMsgs, err := agent.RunAgentTurn(ctx, agent.AgentTurnOptions{
			Model:       a.adapter,
			Tools:       a.toolRegistry,
			Messages:    a.messages,
			Cwd:         a.cwd,
			Permissions: permMgr,
			MaxSteps:    20,
			ModelName:   a.adapter.Name(),
			GoalManager: a.goalMgr,
			OnAssistantMessage: func(content string) {
				fmt.Printf("\nAssistant: %s\n", content)
			},
			OnProgressMessage: func(content string) {
				fmt.Printf("  [Progress] %s\n", content)
			},
			OnToolStart: func(toolName string, input json.RawMessage) {
				fmt.Printf("  [Tool] %s\n", toolName)
			},
			OnToolResult: func(toolName string, output string, isError bool) {
				if isError {
					fmt.Printf("  [Tool Error] %s: %s\n", toolName, output)
				}
			},
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			continue
		}

		a.messages = resultMsgs
	}

	return scanner.Err()
}

// RunSingle runs a single agent turn and returns the result.
func (a *App) RunSingle(ctx context.Context, input string) error {
	a.messages = append(a.messages, agent.ChatMessage{
		Role:    "user",
		Content: input,
	})

	permMgr := permission.NewManager(a.cwd, nil)

	resultMsgs, err := agent.RunAgentTurn(ctx, agent.AgentTurnOptions{
		Model:       a.adapter,
		Tools:       a.toolRegistry,
		Messages:    a.messages,
		Cwd:         a.cwd,
		Permissions: permMgr,
		MaxSteps:    20,
		ModelName:   a.adapter.Name(),
		GoalManager: a.goalMgr,
		OnAssistantMessage: func(content string) {
			fmt.Print(content)
		},
	})
	_ = resultMsgs
	return err
}

// SaveSession saves the current session.
func (a *App) SaveSession(cwd string) error {
	if a.sessionID == "" {
		a.sessionID = fmt.Sprintf("session-%d", os.Getpid())
	}
	return session.SaveSession(cwd, a.sessionID, a.messages, 0)
}

func defaultSystemPrompt() string {
	return `You are MiniCode, a helpful AI coding assistant. You have access to tools
for reading, writing, and editing files, running commands, and searching code.
Always explain what you're doing before using tools. Be concise and helpful.

When a goal is active, work toward completing it. Use the goal_progress tool
to report your progress. Set done=true when the goal is achieved.`
}
