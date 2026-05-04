package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/minicode/minicode-go/internal/tool"
)

// HTTPClient implements Client for MCP servers that communicate over
// Streamable HTTP transport.
type HTTPClient struct {
	baseURL    string
	headers    map[string]string
	httpClient *http.Client
	connected  int32
	nextID     int64
	sessionID  string
}

// NewHTTPClient creates a new HTTP-based MCP client.
func NewHTTPClient(baseURL string, headers map[string]string) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		headers: headers,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Connect initializes the HTTP MCP session.
func (c *HTTPClient) Connect(ctx context.Context) error {
	if c.IsConnected() {
		return fmt.Errorf("already connected")
	}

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
	if err := c.post(ctx, initReq, &initResp); err != nil {
		return fmt.Errorf("initializing HTTP MCP connection: %w", err)
	}

	// Capture session ID from response headers if present
	atomic.StoreInt32(&c.connected, 1)
	return nil
}

// Disconnect closes the HTTP MCP session.
func (c *HTTPClient) Disconnect() error {
	if c.sessionID != "" {
		req, _ := http.NewRequest(http.MethodDelete, c.baseURL, nil)
		req.Header.Set("Mcp-Session-Id", c.sessionID)
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		c.httpClient.Do(req)
	}
	atomic.StoreInt32(&c.connected, 0)
	c.sessionID = ""
	return nil
}

// IsConnected returns whether the client is connected.
func (c *HTTPClient) IsConnected() bool {
	return atomic.LoadInt32(&c.connected) == 1
}

// ListTools returns all tools from the MCP server.
func (c *HTTPClient) ListTools(ctx context.Context) ([]ToolDescriptor, error) {
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      c.nextIDValue(),
		"method":  "tools/list",
	}

	var result struct {
		Tools []ToolDescriptor `json:"tools"`
	}
	if err := c.post(ctx, req, &result); err != nil {
		return nil, err
	}
	return result.Tools, nil
}

// CallTool invokes a tool on the MCP server.
func (c *HTTPClient) CallTool(ctx context.Context, name string, arguments json.RawMessage) (*tool.Result, error) {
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
	if err := c.post(ctx, req, &result); err != nil {
		return nil, err
	}

	var output string
	for _, ct := range result.Content {
		if ct.Type == "text" {
			output += ct.Text
		}
	}

	return &tool.Result{
		Ok:     !result.IsError,
		Output: output,
	}, nil
}

func (c *HTTPClient) nextIDValue() int64 {
	return atomic.AddInt64(&c.nextID, 1)
}

func (c *HTTPClient) post(ctx context.Context, request, response interface{}) error {
	body, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", c.sessionID)
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	// Capture session ID
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Handle both JSON and SSE responses
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && bytes.Contains([]byte(contentType), []byte("text/event-stream")) {
		return c.parseSSEResponse(resp.Body, response)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	return json.Unmarshal(data, response)
}

func (c *HTTPClient) parseSSEResponse(body io.Reader, response interface{}) error {
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 6 && line[:6] == "data: " {
			data := line[6:]
			if err := json.Unmarshal([]byte(data), response); err == nil {
				return nil
			}
		}
	}
	return fmt.Errorf("no valid JSON found in SSE stream")
}
