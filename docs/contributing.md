# Contributing Guide

## Development Setup

1. Install Go 1.22+
2. Clone the repository
3. Run `go test ./internal/...` to verify everything works

## Project Layout

```
minicode-go/
├── cmd/minicode/          # Entry point (main.go)
├── internal/              # Internal packages (not importable)
│   ├── agent/             # Agent loop and types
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
└── docs/                  # Documentation
```

## Code Conventions

- Follow standard Go conventions (`gofmt`, `go vet`)
- Keep packages focused and cohesive
- Write tests for all new functionality
- Use table-driven tests where appropriate
- Avoid circular dependencies between packages

## Testing

Run all tests:
```bash
go test ./internal/... -v
```

Run tests for a specific package:
```bash
go test ./internal/agent/... -v
```

Run integration tests (requires API key):
```bash
export ANTHROPIC_API_KEY="your-key"
go test ./internal/provider/... -run TestIntegration -v
```

## Adding a New Tool

1. Create a new file in `internal/tool/` (e.g., `my_tool.go`)
2. Implement the `ToolDefinition` with a `Run` function
3. Register the tool in `internal/tool/index.go`'s `CreateDefaultToolRegistry()`
4. Add tests in `internal/tool/tools_test.go`

## Adding a New Provider

1. Create a new file in `internal/provider/` (e.g., `myprovider.go`)
2. Implement the `agent.ModelAdapter` interface
3. Add a factory function (e.g., `NewMyProviderAdapter`)
4. Register the provider in `internal/provider/factory.go`
5. Add tests and integration tests

## Pull Request Process

1. Fork the repository
2. Create a feature branch
3. Add tests for your changes
4. Ensure all tests pass
5. Update documentation if needed
6. Submit a pull request
