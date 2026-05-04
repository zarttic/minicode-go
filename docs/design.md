# Design Decisions

## Why Go?

The original MiniCode is written in TypeScript. The Go rewrite offers:
- **Single binary deployment** — no Node.js runtime required
- **Performance** — faster startup and lower memory usage
- **Type safety** — Go's type system catches errors at compile time
- **Concurrency** — goroutines for parallel tool execution
- **Cross-compilation** — easy builds for multiple platforms

## ModelAdapter Interface

The `ModelAdapter` interface is defined in the `agent` package (not `provider`)
to avoid a circular dependency. The `provider` package depends on `agent`, so
placing the interface in `agent` keeps the dependency graph acyclic.

## Session JSONL Format

Sessions use JSONL (one JSON object per line) for:
- **Append-only writes** — no need to rewrite the entire file
- **Streaming-friendly** — events can be read as they arrive
- **Human-readable** — can be inspected with standard tools
- **Compatibility** — matches the original TypeScript implementation

## Tool Registry Pattern

Tools are registered in a central registry that maps names to `ToolDefinition`
structs. This allows:
- **Dynamic tool discovery** — MCP servers can add tools at runtime
- **Uniform interface** — all tools (built-in, MCP, skills) share the same API
- **Lazy execution** — tools are only invoked when the model requests them

## Context Compaction Strategy

Two levels of compaction manage context window limits:

1. **Microcompact** (per-step): Truncates oversized tool results. This is
   lightweight and runs on every agent step.

2. **Autocompact** (on-demand): Summarizes older conversation history when
   context usage exceeds ~70%. This preserves the most recent messages and
   the system prompt while compressing older exchanges.

## Skills System

Skills use a simple file-based approach (`SKILL.md` files in known directories)
rather than a database or complex format. This makes them:
- **Easy to create** — just write markdown
- **Version-controllable** — skills live in the project or home directory
- **Portable** — the same skills work across installations

## Permission Management

Path-based permissions ensure the agent doesn't access files outside the
workspace without explicit approval. The permission system:
- **Tracks per-path decisions** — remember allow/deny for each path
- **Supports scopes** — allow once, allow always, or deny
- **Persists across sessions** — decisions are saved to disk

## MCP Protocol Support

The MCP client abstracts over two transport mechanisms:
- **Stdio** — for local tools and development
- **HTTP** — for remote services and production deployments

Both transports use JSON-RPC 2.0 for communication, following the MCP
specification.
