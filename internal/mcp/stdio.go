package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"

	"github.com/minicode/minicode-go/internal/tool"
)

// StdioClient implements Client for MCP servers that communicate over stdio
// using JSON-RPC 2.0.
type StdioClient struct {
	cmd    string
	args   []string
	env    []string

	mu       sync.Mutex
	cmdExec  *exec.Cmd
	stdin    io.WriteCloser
	stdout   *bufio.Scanner
	connected int32
	nextID   int64
}

// NewStdioClient creates a new stdio-based MCP client.
func NewStdioClient(command string, args []string, env []string) *StdioClient {
	return &StdioClient{
		cmd:  command,
		args: args,
		env:  env,
	}
}

// Connect starts the MCP server process and initializes the connection.
func (c *StdioClient) Connect(ctx context.Context) error {
	if c.IsConnected() {
		return fmt.Errorf("already connected")
	}

	c.cmdExec = exec.CommandContext(ctx, c.cmd, c.args...)
	if len(c.env) > 0 {
		c.cmdExec.Env = c.env
	}

	stdin, err := c.cmdExec.StdinPipe()
	if err != nil {
		return fmt.Errorf("getting stdin pipe: %w", err)
	}
	c.stdin = stdin

	stdout, err := c.cmdExec.StdoutPipe()
	if err != nil {
		return fmt.Errorf("getting stdout pipe: %w", err)
	}
	c.stdout = bufio.NewScanner(stdout)

	if err := c.cmdExec.Start(); err != nil {
		return fmt.Errorf("starting MCP server: %w", err)
	}

	// Initialize the connection
	initReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      c.nextIDValue(),
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo": map[string]interface{}{
				"name":    "minicode-go",
				"version": "0.1.0",
			},
		},
	}

	var initResp map[string]interface{}
	if err := c.call(ctx, initReq, &initResp); err != nil {
		c.cmdExec.Process.Kill()
		return fmt.Errorf("initializing MCP connection: %w", err)
	}

	// Send initialized notification
	notif := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	}
	c.write(notif)

	atomic.StoreInt32(&c.connected, 1)
	return nil
}

// Disconnect closes the MCP server connection.
func (c *StdioClient) Disconnect() error {
	if c.stdin != nil {
		c.stdin.Close()
	}
	if c.cmdExec != nil && c.cmdExec.Process != nil {
		c.cmdExec.Process.Kill()
		c.cmdExec.Wait()
	}
	atomic.StoreInt32(&c.connected, 0)
	return nil
}

// IsConnected returns whether the client is connected.
func (c *StdioClient) IsConnected() bool {
	return atomic.LoadInt32(&c.connected) == 1
}

// ListTools returns all tools from the MCP server.
func (c *StdioClient) ListTools(ctx context.Context) ([]ToolDescriptor, error) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      c.nextIDValue(),
		"method":  "tools/list",
	}

	var result struct {
		Tools []ToolDescriptor `json:"tools"`
	}
	if err := c.call(ctx, req, &result); err != nil {
		return nil, err
	}
	return result.Tools, nil
}

// CallTool invokes a tool on the MCP server.
func (c *StdioClient) CallTool(ctx context.Context, name string, arguments json.RawMessage) (*tool.Result, error) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      c.nextIDValue(),
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      name,
			"arguments": arguments,
		},
	}

	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := c.call(ctx, req, &result); err != nil {
		return nil, err
	}

	var output string
	for _, c := range result.Content {
		if c.Type == "text" {
			output += c.Text
		}
	}

	return &tool.Result{
		Ok:      !result.IsError,
		Output:  output,
	}, nil
}

func (c *StdioClient) nextIDValue() int64 {
	return atomic.AddInt64(&c.nextID, 1)
}

func (c *StdioClient) write(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = c.stdin.Write(append(data, '\n'))
	return err
}

func (c *StdioClient) call(ctx context.Context, request, response interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.write(request); err != nil {
		return fmt.Errorf("writing request: %w", err)
	}

	// Read response with context cancellation support
	done := make(chan error, 1)
	var line string
	go func() {
		if c.stdout.Scan() {
			line = c.stdout.Text()
			done <- nil
		} else {
			done <- fmt.Errorf("stdout closed or scan error: %v", c.stdout.Err())
		}
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		if err != nil {
			return err
		}
	}

	if line == "" {
		return fmt.Errorf("empty response from MCP server")
	}

	return json.Unmarshal([]byte(line), response)
}
