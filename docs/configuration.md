# Configuration Reference

## Configuration Sources

MiniCode loads configuration from multiple sources, merged in priority order
(lowest to highest):

1. `~/.claude/settings.json`
2. `~/.mini-code/mcp.json`
3. `./.mcp.json` (project directory)
4. `~/.mini-code/settings.json`
5. Environment variables (highest priority)

## Settings File Format

```json
{
  "model": "claude-sonnet-4-20250514",
  "maxOutputTokens": 4096,
  "env": {
    "MY_VAR": "value"
  },
  "mcpServers": {
    "my-server": {
      "command": "npx",
      "args": ["-y", "my-mcp-server"],
      "env": { "API_KEY": "secret" }
    }
  }
}
```

## Settings Reference

| Setting | Type | Description |
|---------|------|-------------|
| `model` | string | Default model name |
| `maxOutputTokens` | int | Maximum tokens in model response |
| `env` | object | Environment variables to inject |
| `mcpServers` | object | MCP server configurations |

## Environment Variables

| Variable | Description |
|----------|-------------|
| `ANTHROPIC_API_KEY` | API key for authentication (x-api-key header) |
| `ANTHROPIC_AUTH_TOKEN` | Auth token (Authorization: Bearer header) |
| `ANTHROPIC_BASE_URL` | Custom API base URL |
| `MINI_CODE_MODEL` | Override the configured model |
| `MINI_CODE_MAX_OUTPUT_TOKENS` | Override max output tokens |
| `MINI_CODE_HOME` | Override config directory (default: `~/.mini-code`) |

## MCP Server Configuration

### Stdio Transport

```json
{
  "mcpServers": {
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/path/to/root"],
      "env": {}
    }
  }
}
```

### HTTP Transport

```json
{
  "mcpServers": {
    "remote-server": {
      "url": "https://mcp.example.com/api",
      "headers": {
        "Authorization": "Bearer token"
      },
      "protocol": "http"
    }
  }
}
```

## Model Selection

The model name determines which provider adapter is used:

| Model Pattern | Provider |
|---------------|----------|
| `*claude*` | Anthropic |
| `*gpt*` | OpenAI |
| `*llama*` | Ollama |
| `*mistral*` | Ollama |
| Base URL contains `anthropic` | Anthropic |
| Base URL contains `openai` | OpenAI |
| Base URL contains `ollama` | Ollama |
| Default | Anthropic-compatible |
