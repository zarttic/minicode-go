package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/tool"
)

const (
	anthropicVersion      = "2023-06-01"
	anthropicMessagesPath = "/v1/messages"
	defaultMaxRetries     = 4
	baseRetryDelayMs      = 500
	maxRetryDelayMs       = 8000
	defaultTimeout        = 120 * time.Second
)

type anthropicContentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	Thinking  string          `json:"thinking,omitempty"`
	Signature string          `json:"signature,omitempty"`
	Data      string          `json:"data,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

type anthropicRequest struct {
	Model     string                `json:"model"`
	System    string                `json:"system,omitempty"`
	Messages  []anthropicMessage    `json:"messages"`
	Tools     []anthropicToolSchema `json:"tools,omitempty"`
	MaxTokens int                   `json:"max_tokens"`
}

type anthropicMessage struct {
	Role    string                  `json:"role"`
	Content []anthropicContentBlock `json:"content"`
}

type anthropicToolSchema struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

type anthropicResponse struct {
	StopReason string                 `json:"stop_reason,omitempty"`
	Content    []anthropicContentBlock `json:"content,omitempty"`
	Usage      *anthropicUsage        `json:"usage,omitempty"`
	Error      *anthropicError        `json:"error,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens,omitempty"`
	OutputTokens int `json:"output_tokens,omitempty"`
}

type anthropicError struct {
	Type    string `json:"type,omitempty"`
	Message string `json:"message,omitempty"`
}

// AnthropicAdapter implements agent.ModelAdapter for Anthropic's Claude API.
type AnthropicAdapter struct {
	cfg       *config.RuntimeConfig
	client    *http.Client
	tools     []anthropicToolSchema
	modelName string
}

// NewAnthropicAdapter creates a new Anthropic Claude adapter.
func NewAnthropicAdapter(cfg *config.RuntimeConfig, toolDefs []tool.Definition) *AnthropicAdapter {
	tools := make([]anthropicToolSchema, len(toolDefs))
	for i, t := range toolDefs {
		inputSchema := t.InputSchema
		if inputSchema == nil {
			inputSchema = map[string]interface{}{"type": "object", "additionalProperties": true}
		}
		tools[i] = anthropicToolSchema{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: inputSchema,
		}
	}
	return &AnthropicAdapter{
		cfg:       cfg,
		client:    &http.Client{Timeout: defaultTimeout},
		tools:     tools,
		modelName: cfg.Model,
	}
}

// Name returns the model identifier.
func (a *AnthropicAdapter) Name() string {
	return a.modelName
}

// Next sends messages to the Anthropic API and returns the next agent step.
func (a *AnthropicAdapter) Next(ctx context.Context, messages []agent.ChatMessage) (*agent.AgentStep, error) {
	system, anthMsgs := toAnthropicMessages(messages)

	maxOutputTokens := a.cfg.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = 4096
	}

	reqBody := anthropicRequest{
		Model:     a.cfg.Model,
		System:    system,
		Messages:  anthMsgs,
		Tools:     a.tools,
		MaxTokens: maxOutputTokens,
	}

	url := strings.TrimRight(a.cfg.BaseURL, "/") + anthropicMessagesPath

	maxRetries := defaultMaxRetries
	var resp *http.Response
	var err error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		jsonBody, marshalErr := json.Marshal(reqBody)
		if marshalErr != nil {
			return nil, fmt.Errorf("marshaling anthropic request: %w", marshalErr)
		}

		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
		if reqErr != nil {
			return nil, fmt.Errorf("creating anthropic request: %w", reqErr)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("anthropic-version", anthropicVersion)
		if a.cfg.AuthToken != "" {
			req.Header.Set("Authorization", "Bearer "+a.cfg.AuthToken)
		}
		if a.cfg.APIKey != "" {
			req.Header.Set("x-api-key", a.cfg.APIKey)
		}

		resp, err = a.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("sending anthropic request: %w", err)
		}

		if resp.StatusCode == http.StatusOK {
			break
		}
		if !shouldRetry(resp.StatusCode) || attempt >= maxRetries {
			break
		}
		retryAfterMs := parseRetryAfterMs(resp.Header.Get("Retry-After"))
		delay := getRetryDelayMs(attempt+1, retryAfterMs)
		resp.Body.Close()
		resp = nil
		time.Sleep(delay)
	}

	if resp == nil {
		return nil, fmt.Errorf("model request failed before receiving a response")
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading anthropic response body: %w", err)
	}

	var anthResp anthropicResponse
	if err := json.Unmarshal(data, &anthResp); err != nil {
		return nil, fmt.Errorf("parsing anthropic response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, extractError(anthResp, resp.StatusCode)
	}

	return parseAnthropicResponse(anthResp), nil
}

func toAnthropicMessages(messages []agent.ChatMessage) (string, []anthropicMessage) {
	var system string
	var result []anthropicMessage

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			if msg.Content != "" {
				if system != "" {
					system += "\n\n"
				}
				system += msg.Content
			}
		case "user":
			content := msg.Content
			// Check if this is a tool result message
			if msg.ToolUseID != "" {
				result = append(result, anthropicMessage{
					Role: "user",
					Content: []anthropicContentBlock{
						{
							Type:      "tool_result",
							ToolUseID: msg.ToolUseID,
							Content:   content,
						},
					},
				})
			} else {
				result = append(result, anthropicMessage{
					Role: "user",
					Content: []anthropicContentBlock{
						{Type: "text", Text: content},
					},
				})
			}
		case "assistant":
			var blocks []anthropicContentBlock
			if msg.Content != "" {
				blocks = append(blocks, anthropicContentBlock{Type: "text", Text: msg.Content})
			}
			if msg.ToolName != "" {
				blocks = append(blocks, anthropicContentBlock{
					Type:  "tool_use",
					ID:    msg.ToolUseID,
					Name:  msg.ToolName,
					Input: msg.Input,
				})
			}
			if len(blocks) > 0 {
				result = append(result, anthropicMessage{
					Role:    "assistant",
					Content: blocks,
				})
			}
		case "assistant_tool_call":
			var toolBlocks []anthropicContentBlock
			if msg.Content != "" {
				toolBlocks = append(toolBlocks, anthropicContentBlock{Type: "text", Text: msg.Content})
			}
			if msg.ToolName != "" {
				toolBlocks = append(toolBlocks, anthropicContentBlock{
					Type:  "tool_use",
					ID:    msg.ToolUseID,
					Name:  msg.ToolName,
					Input: msg.Input,
				})
			}
			if len(toolBlocks) > 0 {
				result = append(result, anthropicMessage{
					Role:    "assistant",
					Content: toolBlocks,
				})
			}
		case "tool_result":
			result = append(result, anthropicMessage{
				Role: "user",
				Content: []anthropicContentBlock{
					{
						Type:      "tool_result",
						ToolUseID: msg.ToolUseID,
						Content:   msg.Content,
						IsError:   msg.IsError,
					},
				},
			})

		case "assistant_thinking":
			if len(msg.Thinking) > 0 {
				for _, block := range msg.Thinking {
					result = append(result, anthropicMessage{
						Role: "assistant",
						Content: []anthropicContentBlock{
							{Type: "thinking", Thinking: block.Content},
						},
					})
				}
			}
		case "assistant_progress":
			if msg.Content != "" {
				result = append(result, anthropicMessage{
					Role: "assistant",
					Content: []anthropicContentBlock{
						{Type: "text", Text: msg.Content},
					},
				})
			}
		}
	}

	return system, result
}

func parseAnthropicResponse(anthResp anthropicResponse) *agent.AgentStep {
	var textContent strings.Builder
	var toolCalls []agent.ToolCall
	var thinkingBlocks []agent.ThinkingBlock

	for _, block := range anthResp.Content {
		switch block.Type {
		case "text":
			if textContent.Len() > 0 {
				textContent.WriteString("\n")
			}
			textContent.WriteString(block.Text)
		case "tool_use":
			toolCalls = append(toolCalls, agent.ToolCall{
				ID:       block.ID,
				ToolName: block.Name,
				Input:    block.Input,
			})
		case "thinking":
			thinkingBlocks = append(thinkingBlocks, agent.ThinkingBlock{
				Type:    "thinking",
				Content: block.Thinking,
			})
		case "redacted_thinking":
			thinkingBlocks = append(thinkingBlocks, agent.ThinkingBlock{
				Type: "redacted_thinking",
			})
		}
	}

	step := &agent.AgentStep{
		ThinkingBlocks: thinkingBlocks,
		Usage:          convertUsage(anthResp.Usage),
		Diagnostics: &agent.StepDiagnostics{
			StopReason: anthResp.StopReason,
		},
	}

	if len(toolCalls) > 0 {
		step.Type = "tool_calls"
		step.Calls = toolCalls
		if textContent.Len() > 0 {
			step.Content = textContent.String()
		}
	} else {
		step.Type = "assistant"
		step.Content = textContent.String()
	}

	return step
}

func convertUsage(u *anthropicUsage) *agent.ProviderUsage {
	if u == nil {
		return nil
	}
	total := u.InputTokens + u.OutputTokens
	return &agent.ProviderUsage{
		InputTokens:  u.InputTokens,
		OutputTokens: u.OutputTokens,
		TotalTokens:  total,
		Source:       "anthropic",
	}
}

func shouldRetry(statusCode int) bool {
	return statusCode == 429 || statusCode == 500 || statusCode == 502 || statusCode == 503
}

func parseRetryAfterMs(retryAfter string) int {
	if retryAfter == "" {
		return 0
	}
	var seconds int
	fmt.Sscanf(retryAfter, "%d", &seconds)
	return seconds * 1000
}

func getRetryDelayMs(attempt int, retryAfterMs int) time.Duration {
	if retryAfterMs > 0 {
		return time.Duration(retryAfterMs) * time.Millisecond
	}
	delay := float64(baseRetryDelayMs) * math.Pow(2, float64(attempt))
	if delay > float64(maxRetryDelayMs) {
		delay = float64(maxRetryDelayMs)
	}
	jitter := rand.Float64() * delay * 0.25
	return time.Duration(delay+jitter) * time.Millisecond
}

func extractError(anthResp anthropicResponse, statusCode int) error {
	if anthResp.Error != nil {
		return fmt.Errorf("anthropic API error (%d): %s - %s", statusCode, anthResp.Error.Type, anthResp.Error.Message)
	}
	return fmt.Errorf("anthropic API error (HTTP %d)", statusCode)
}
