# MiniCode Go

A terminal AI coding assistant written in Go. MiniCode interacts with AI model
providers (Anthropic, OpenAI, Ollama, and compatible APIs) to help you with
software engineering tasks through natural language.

## Features

- **Multi-provider support** — Anthropic Claude, OpenAI GPT, Ollama, and any
  Anthropic-compatible API
- **Built-in tools** — Read, write, edit files; run commands; search code;
  fetch web content
- **MCP protocol** — Extend with external tools via Model Context Protocol
- **Session persistence** — Conversations saved as JSONL files
- **Skills system** — Discover and load custom skills from markdown files
- **Context compaction** — Automatic context window management
- **Interactive and single-prompt modes**

## Quick Start

```bash
# Build
go build -o minicode ./cmd/minicode

# Configure
export ANTHROPIC_API_KEY="your-key"
echo '{"model": "claude-sonnet-4-20250514"}' > ~/.mini-code/settings.json

# Run interactive mode
./minicode

# Or single prompt
./minicode -p "List all Go files in this directory"
```

## Supported Providers

| Provider | Base URL | Auth |
|----------|----------|------|
| Anthropic | `https://api.anthropic.com` | API key |
| OpenAI | `https://api.openai.com` | API key |
| Ollama | `http://localhost:11434` | None |
| LongCat | `https://api.longcat.chat/anthropic` | API key |

## Documentation

- [Architecture](docs/architecture.md) — System design and package structure
- [Getting Started](docs/getting-started.md) — Installation and usage
- [Configuration](docs/configuration.md) — Settings reference
- [Design Decisions](docs/design.md) — Why things are the way they are
- [Contributing](docs/contributing.md) — How to contribute

## Project Structure

```
minicode-go/
├── cmd/minicode/          # Entry point
├── internal/
│   ├── agent/             # Agent loop core
│   ├── provider/          # AI provider adapters
│   ├── tool/              # Tool system
│   ├── config/            # Configuration
│   ├── session/           # Session persistence
│   ├── skills/            # Skill system
│   ├── compact/           # Context compaction
│   ├── mcp/               # MCP protocol client
│   ├── permission/        # Permission management
│   ├── workspace/         # Path resolution
│   ├── history/           # Input history
│   ├── tui/               # Terminal UI
│   └── cli/               # CLI commands
├── docs/                  # Documentation
├── go.mod
├── Makefile
└── README.md
```

## Build & Test

```bash
# Build
go build ./...

# Test all packages
go test ./internal/...

# Run with verbose output
go test ./internal/... -v
```

## License

MIT
