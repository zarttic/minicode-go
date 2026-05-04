# Getting Started

## Prerequisites

- Go 1.22 or later
- An API key for one of the supported providers

## Installation

```bash
git clone https://github.com/minicode/minicode-go.git
cd minicode-go
go build -o minicode ./cmd/minicode
```

## Configuration

### Quick Start

Create `~/.mini-code/settings.json`:

```json
{
  "model": "claude-sonnet-4-20250514"
}
```

Set your API key:

```bash
export ANTHROPIC_API_KEY="your-api-key"
```

### Using with LongCat API

```bash
export ANTHROPIC_API_KEY="your-longcat-key"
export ANTHROPIC_BASE_URL="https://api.longcat.chat/anthropic"
export MINI_CODE_MODEL="LongCat-Flash-Lite"
```

### Using with OpenAI

```bash
export ANTHROPIC_API_KEY="your-openai-key"
export ANTHROPIC_BASE_URL="https://api.openai.com"
export MINI_CODE_MODEL="gpt-4o"
```

### Using with Ollama (Local)

```bash
export ANTHROPIC_BASE_URL="http://localhost:11434"
export MINI_CODE_MODEL="llama3"
```

## Usage

### Interactive Mode

```bash
./minicode
```

This starts an interactive session where you can chat with the agent.

### Single Prompt Mode

```bash
./minicode -p "List all Go files in the current directory"
```

### Slash Commands

In interactive mode, these commands are available:

| Command | Description |
|---------|-------------|
| `/quit` | Exit the session |
| `/exit` | Exit the session |
| `/help` | Show available commands |
| `/clear` | Clear conversation history |
| `/tools` | List available tools |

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

## Running Tests

```bash
go test ./internal/... -v
```

## Adding Custom Skills

Create a directory with a `SKILL.md` file:

```bash
mkdir -p ~/.mini-code/skills/my-skill
cat > ~/.mini-code/skills/my-skill/SKILL.md << 'EOF'
# My Skill

This skill helps with a specific task.
EOF
```

The skill will be automatically discovered and available to the agent.
