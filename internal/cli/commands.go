// Package cli implements the command-line interface for MiniCode.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/goal"
	"github.com/minicode/minicode-go/internal/permission"
	"github.com/minicode/minicode-go/internal/provider"
	"github.com/minicode/minicode-go/internal/session"
	"github.com/minicode/minicode-go/internal/tool"
	"github.com/minicode/minicode-go/internal/tui"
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
	tuiModel     *tui.AppModel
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

// RunInteractive starts an interactive CLI session with the animated TUI.
func (a *App) RunInteractive(ctx context.Context) error {
	// Create the TUI model
	a.tuiModel = tui.NewAppModel(a.goalMgr)
	a.tuiModel.SetModelName(a.adapter.Name())

	// Wire up the agent turn callback
	a.tuiModel.SetRunAgentTurn(func(ctx context.Context, input string) (agent.AgentTurnOptions, error) {
		return a.runAgentTurn(ctx, input)
	})

	// Run the TUI loop (blocks until user quits)
	return a.tuiModel.Run()
}

// runAgentTurn executes a single agent turn with TUI callbacks.
// It returns the AgentTurnOptions (for TUI compatibility) and any error.
func (a *App) runAgentTurn(ctx context.Context, input string) (agent.AgentTurnOptions, error) {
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
			if a.tuiModel != nil {
				a.tuiModel.OnAssistantMessage(content)
			}
		},
		OnProgressMessage: func(content string) {
			if a.tuiModel != nil {
				a.tuiModel.OnProgressMessage(content)
			}
		},
		OnToolStart: func(toolName string, input json.RawMessage) {
			if a.tuiModel != nil {
				a.tuiModel.OnToolStart(toolName, input)
			}
		},
		OnToolResult: func(toolName string, output string, isError bool) {
			if a.tuiModel != nil {
				a.tuiModel.OnToolResult(toolName, output, isError)
			}
		},
	})
	if err != nil {
		return agent.AgentTurnOptions{}, err
	}

	a.messages = resultMsgs
	return agent.AgentTurnOptions{}, nil
}

// RunSingle runs a single agent turn and returns the result (plain output, no TUI).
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
