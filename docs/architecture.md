# MiniCode Go Architecture

## Overview

MiniCode Go is a terminal AI coding assistant written in Go. It implements an
agent loop that interacts with AI model providers (Anthropic, OpenAI, Ollama)
to help users with software engineering tasks through natural language.

## Core Architecture

```
┌─────────────┐     ┌──────────────┐     ┌───────────────┐
│   CLI/TUI   │────▶│  Agent Loop  │────▶│   Provider    │
│  (main.go)  │     │  (agent/)    │     │  (provider/)  │
└─────────────┘     └──────┬───────┘     └───────────────┘
                           │
                    ┌──────▼───────┐
                    │    Tool      │
                    │  Registry    │
                    │  (tool/)     │
                    └──────┬───────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
        ┌─────▼────┐ ┌────▼─────┐ ┌───▼──────┐
        │ Built-in │ │   MCP    │ │ Session  │
        │  Tools   │ │  Client  │ │  Store   │
        └──────────┘ └──────────┘ └──────────┘
```

## Package Structure

| Package | Purpose |
|---------|---------|
| `cmd/minicode` | Entry point |
| `internal/agent` | Agent loop, type definitions, ModelAdapter interface |
| `internal/provider` | AI model provider adapters (Anthropic, OpenAI, Ollama) |
| `internal/tool` | Tool system — built-in tools and registry |
| `internal/config` | Configuration management |
| `internal/session` | JSONL-based session persistence |
| `internal/skills` | Skill discovery and loading |
| `internal/compact` | Context compaction strategies |
| `internal/mcp` | MCP protocol client (stdio + HTTP) |
| `internal/permission` | Permission management |
| `internal/workspace` | Workspace path resolution |
| `internal/history` | Input history persistence |
| `internal/tui` | Terminal UI |
| `internal/cli` | CLI command logic |

## Agent Loop

The agent loop is the core of MiniCode. It follows this pattern:

1. **Collect messages** — system prompt + conversation history
2. **Call model** — send messages to the AI provider via `ModelAdapter.Next()`
3. **Process response** — if the model returns text, display it; if it returns
   tool calls, execute them
4. **Execute tools** — run each tool via the `ToolRegistry`, collect results
5. **Append results** — add tool results to the message history
6. **Repeat** — continue until the model returns text (no more tool calls) or
   max steps reached

### ModelAdapter Interface

The `ModelAdapter` interface in `internal/agent` abstracts over different AI
providers:

```go
type ModelAdapter interface {
    Next(ctx context.Context, messages []ChatMessage) (*AgentStep, error)
    Name() string
}
```

Each provider (Anthropic, OpenAI, Ollama) implements this interface, handling
their specific API formats, authentication, and retry logic.

## Tool System

Tools are the agent's way of interacting with the world. Each tool implements:

```go
type ToolDefinition struct {
    Name        string
    Description string
    InputSchema map[string]interface{}
    Run         func(ctx, input, toolCtx) (*Result, error)
}
```

### Built-in Tools

| Tool | Description |
|------|-------------|
| `read_file` | Read file contents |
| `write_file` | Create or overwrite files |
| `edit_file` | Make precise edits to files |
| `list_files` | List directory contents |
| `grep` | Search for patterns in files |
| `run_command` | Execute shell commands |
| `ask_user` | Prompt the user for input |
| `web_fetch` | Fetch web page content |
| `web_search` | Search the web |
| `load_skill` | Load a skill definition |

### MCP Tools

The MCP (Model Context Protocol) client discovers tools from external MCP
servers and registers them alongside built-in tools. Two transports are
supported:
- **Stdio** — communicates with a local process over stdin/stdout
- **HTTP** — communicates with a remote server over Streamable HTTP

## Configuration

Configuration is loaded from multiple sources in priority order:

1. `~/.claude/settings.json` (Claude Code compatibility)
2. `~/.mini-code/mcp.json` (global MCP servers)
3. `./.mcp.json` (project MCP servers)
4. `~/.mini-code/settings.json` (MiniCode settings)

Environment variables can override settings:
- `ANTHROPIC_API_KEY` / `ANTHROPIC_AUTH_TOKEN` — API authentication
- `ANTHROPIC_BASE_URL` — custom API endpoint
- `MINI_CODE_MODEL` — model name override

## Session Persistence

Sessions are stored as JSONL files at:
```
~/.minicode/projects/<project-dir>/<session-id>.jsonl
```

Each line is a JSON object representing a session event (user message,
assistant response, tool call, compact boundary, etc.). Sessions can be
listed, renamed, forked, and cleaned up.

## Context Compaction

When conversation history grows too large, MiniCode applies compaction:

1. **Microcompact** — truncates oversized tool results on every step
2. **Autocompact** — summarizes older conversation history when context
   usage exceeds a threshold

## Skills

Skills are markdown files (`SKILL.md`) organized in four search directories:

1. `<cwd>/.mini-code/skills/` (project-specific, highest priority)
2. `~/.mini-code/skills/` (user-global)
3. `<cwd>/.claude/skills/` (project, Claude compatibility)
4. `~/.claude/skills/` (user, Claude compatibility)

Skills discovered from earlier sources take priority over later ones with the
same name.
