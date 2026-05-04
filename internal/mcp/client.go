// Package mcp implements the Model Context Protocol (MCP) client for MiniCode.
// It supports both stdio and Streamable HTTP transports.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/minicode/minicode-go/internal/tool"
)

// Client defines the interface for MCP server connections.
type Client interface {
	// Connect establishes the connection to the MCP server.
	Connect(ctx context.Context) error
	// Disconnect closes the connection.
	Disconnect() error
	// ListTools returns all tools exposed by the MCP server.
	ListTools(ctx context.Context) ([]ToolDescriptor, error)
	// CallTool invokes a tool on the MCP server.
	CallTool(ctx context.Context, name string, arguments json.RawMessage) (*tool.Result, error)
	// IsConnected returns whether the client is currently connected.
	IsConnected() bool
}

// ToolDescriptor describes a tool exposed by an MCP server.
type ToolDescriptor struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	InputSchema map[string]interface{} `json:"input_schema,omitempty"`
}

// ToolDefinitions converts MCP tool descriptors to MiniCode tool definitions.
func ToolDefinitions(client Client, serverName string) ([]tool.Definition, error) {
	ctx := context.Background()
	descriptors, err := client.ListTools(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing tools from MCP server %q: %w", serverName, err)
	}

	defs := make([]tool.Definition, 0, len(descriptors))
	for _, d := range descriptors {
		defs = append(defs, tool.Definition{
			Name:        d.Name,
			Description: d.Description,
			InputSchema: d.InputSchema,
			Run: func(ctx context.Context, input json.RawMessage, toolCtx tool.Context) (*tool.Result, error) {
				return client.CallTool(ctx, d.Name, input)
			},
		})
	}
	return defs, nil
}
