package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/minicode/minicode-go/internal/agent"
	"github.com/minicode/minicode-go/internal/config"
	"github.com/minicode/minicode-go/internal/tool"
)

const (
	openaiTimeout      = 120 * time.Second
	openaiChatEndpoint = "/v1/chat/completions"
)

// openaiRequest is the request body for OpenAI Chat Completions API.
type openaiRequest struct {
	Model     string              `json:"model"`
	Messages  []openaiMessage     `json:"messages"`
	Tools     []openaiTool        `json:"tools,omitempty"`
	MaxTokens int                 `json:"max_tokens,omitempty"`
}

type openaiMessage struct {
	Role       string              `json:"role"`
	Content    string              `json:"content,omitempty"`
	ToolCalls  []openaiToolCall    `json:"tool_calls,omitempty"`
	ToolCallID string              `json:"tool_call_id,omitempty"`
}

type openaiTool struct {
	Type     string                 `json:"type"`
	Function openaiFunctionDef      `json:"function"`
}

type openaiFunctionDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// openaiResponse is the response from OpenAI Chat Completions API.
type openaiResponse struct {
	Choices []openaiChoice        `json:"choices,omitempty"`
	Usage   *openaiUsage          `json:"usage,omitempty"`
	Error   *openaiError          `json:"error,omitempty"`
}

type openaiChoice struct {
	Message      openaiMessage `json:"message"`
	FinishReason string        `json:"finish_reason,omitempty"`
}

type openaiUsage struct {
	PromptTokens     int `json:"prompt_tokens,omitempty"`
	CompletionTokens int `json:"completion_tokens,omitempty"`
	TotalTokens      int `json:"total_tokens,omitempty"`
}

type openaiError struct {
	Message string `json:"message,omitempty"`
	Type    string `json:"type,omitempty"`
}

type openaiToolCall struct {
	ID       string             `json:"id"`
	Type     string             `json:"type"`
	Function openaiFunctionCall `json:"function"`
}

type openaiFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// OpenAIAdapter implements agent.ModelAdapter for OpenAI's Chat Completions API.
type OpenAIAdapter struct {
	cfg       *config.RuntimeConfig
	client    *http.Client
	tools     []openaiTool
	modelName string
}

// NewOpenAIAdapter creates a new OpenAI adapter.
func NewOpenAIAdapter(cfg *config.RuntimeConfig, toolDefs []tool.Definition) *OpenAIAdapter {
	tools := make([]openaiTool, len(toolDefs))
	for i, t := range toolDefs {
		inputSchema := t.InputSchema
		if inputSchema == nil {
			inputSchema = map[string]interface{}{"type": "object", "additionalProperties": true}
		}
		tools[i] = openaiTool{
			Type: "function",
			Function: openaiFunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  inputSchema,
			},
		}
	}
	return &OpenAIAdapter{
		cfg:       cfg,
		client:    &http.Client{Timeout: openaiTimeout},
		tools:     tools,
		modelName: cfg.Model,
	}
}

// Name returns the model identifier.
func (a *OpenAIAdapter) Name() string {
	return a.modelName
}

// Next sends messages to the OpenAI API and returns the next agent step.
func (a *OpenAIAdapter) Next(ctx context.Context, messages []agent.ChatMessage) (*agent.AgentStep, error) {
	openaiMsgs := toOpenAIMessages(messages)

	maxOutputTokens := a.cfg.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = 4096
	}

	reqBody := openaiRequest{
		Model:     a.cfg.Model,
		Messages:  openaiMsgs,
		MaxTokens: maxOutputTokens,
	}

	if len(a.tools) > 0 {
		reqBody.Tools = a.tools
	}

	url := strings.TrimRight(a.cfg.BaseURL, "/") + openaiChatEndpoint

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling openai request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating openai request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if a.cfg.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+a.cfg.AuthToken)
	}
	if a.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.cfg.APIKey)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending openai request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading openai response body: %w", err)
	}

	var openaiResp openaiResponse
	if err := json.Unmarshal(data, &openaiResp); err != nil {
		return nil, fmt.Errorf("parsing openai response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("OpenAI API error (HTTP %d)", resp.StatusCode)
		if openaiResp.Error != nil && openaiResp.Error.Message != "" {
			msg = openaiResp.Error.Message
		}
		return nil, fmt.Errorf("%s", msg)
	}

	return parseOpenAIResponse(&openaiResp), nil
}

// toOpenAIMessages converts internal chat messages to OpenAI format.
func toOpenAIMessages(messages []agent.ChatMessage) []openaiMessage {
	var result []openaiMessage

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			result = append(result, openaiMessage{
				Role:    "system",
				Content: msg.Content,
			})
		case "user":
			result = append(result, openaiMessage{
				Role:    "user",
				Content: msg.Content,
			})
		case "assistant":
			openaiMsg := openaiMessage{
				Role:    "assistant",
				Content: msg.Content,
			}
			if msg.ToolName != "" {
				openaiMsg.ToolCalls = []openaiToolCall{
					{
						ID:   msg.ToolUseID,
						Type: "function",
						Function: openaiFunctionCall{
							Name:      msg.ToolName,
							Arguments: string(msg.Input),
						},
					},
				}
			}
			if openaiMsg.Content != "" || len(openaiMsg.ToolCalls) > 0 {
				result = append(result, openaiMsg)
			}
		case "assistant_progress":
			result = append(result, openaiMessage{
				Role:    "assistant",
				Content: msg.Content,
			})
		case "assistant_thinking":
			// OpenAI doesn't have thinking blocks; embed as content
			for _, block := range msg.Thinking {
				result = append(result, openaiMessage{
					Role:    "assistant",
					Content: "[Thinking] " + block.Content,
				})
			}
		case "context_summary":
			result = append(result, openaiMessage{
				Role:    "user",
				Content: "[Context Summary from earlier conversation]\n" + msg.Content,
			})
		case "tool_result":
			result = append(result, openaiMessage{
				Role:       "tool",
				Content:    msg.Content,
				ToolCallID: msg.ToolUseID,
			})
		default:
			result = append(result, openaiMessage{
				Role:    "user",
				Content: msg.Content,
			})
		}
	}

	return result
}

// parseOpenAIResponse converts an OpenAI API response into an AgentStep.
func parseOpenAIResponse(resp *openaiResponse) *agent.AgentStep {
	if len(resp.Choices) == 0 {
		return &agent.AgentStep{
			Type: "assistant",
		}
	}

	choice := resp.Choices[0]
	textContent := choice.Message.Content

	var toolCalls []agent.ToolCall
	for _, tc := range choice.Message.ToolCalls {
		toolCalls = append(toolCalls, agent.ToolCall{
			ID:       tc.ID,
			ToolName: tc.Function.Name,
			Input:    json.RawMessage(tc.Function.Arguments),
		})
	}

	usage := convertOpenAIUsage(resp.Usage)
	diagnostics := &agent.StepDiagnostics{
		StopReason: choice.FinishReason,
	}

	if len(toolCalls) > 0 {
		return &agent.AgentStep{
			Type:        "tool_calls",
			Calls:       toolCalls,
			Content:     textContent,
			Usage:       usage,
			Diagnostics: diagnostics,
		}
	}

	return &agent.AgentStep{
		Type:        "assistant",
		Content:     textContent,
		Usage:       usage,
		Diagnostics: diagnostics,
	}
}

func convertOpenAIUsage(u *openaiUsage) *agent.ProviderUsage {
	if u == nil {
		return nil
	}
	return &agent.ProviderUsage{
		InputTokens:  u.PromptTokens,
		OutputTokens: u.CompletionTokens,
		TotalTokens:  u.TotalTokens,
		Source:       "openai",
	}
}
