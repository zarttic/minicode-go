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
	ollamaTimeout      = 120 * time.Second
	ollamaChatEndpoint = "/api/chat"
)

// ollamaRequest is the request body for Ollama API.
type ollamaRequest struct {
	Model    string            `json:"model"`
	Messages []ollamaMessage   `json:"messages"`
	Tools    []ollamaTool      `json:"tools,omitempty"`
	Stream   bool              `json:"stream"`
}

type ollamaMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content,omitempty"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
}

type ollamaTool struct {
	Type     string                 `json:"type"`
	Function ollamaFunctionDef      `json:"function"`
}

type ollamaFunctionDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

type ollamaToolCall struct {
	ID       string                `json:"id,omitempty"`
	Type     string                `json:"type"`
	Function ollamaFunctionCall    `json:"function"`
}

type ollamaFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ollamaResponse is the response from Ollama API.
type ollamaResponse struct {
	Message    ollamaMessage `json:"message"`
	Done       bool          `json:"done"`
	Error      string        `json:"error,omitempty"`
}

// OllamaAdapter implements agent.ModelAdapter for Ollama's /api/chat endpoint.
type OllamaAdapter struct {
	cfg       *config.RuntimeConfig
	client    *http.Client
	tools     []ollamaTool
	modelName string
}

// NewOllamaAdapter creates a new Ollama adapter.
func NewOllamaAdapter(cfg *config.RuntimeConfig, toolDefs []tool.Definition) *OllamaAdapter {
	tools := make([]ollamaTool, len(toolDefs))
	for i, t := range toolDefs {
		inputSchema := t.InputSchema
		if inputSchema == nil {
			inputSchema = map[string]interface{}{"type": "object", "additionalProperties": true}
		}
		tools[i] = ollamaTool{
			Type: "function",
			Function: ollamaFunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  inputSchema,
			},
		}
	}
	return &OllamaAdapter{
		cfg:       cfg,
		client:    &http.Client{Timeout: ollamaTimeout},
		tools:     tools,
		modelName: cfg.Model,
	}
}

// Name returns the model identifier.
func (a *OllamaAdapter) Name() string {
	return a.modelName
}

// Next sends messages to the Ollama API and returns the next agent step.
func (a *OllamaAdapter) Next(ctx context.Context, messages []agent.ChatMessage) (*agent.AgentStep, error) {
	ollamaMsgs := toOllamaMessages(messages)

	maxOutputTokens := a.cfg.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = 4096
	}
	_ = maxOutputTokens // Ollama uses different options format

	reqBody := ollamaRequest{
		Model:    a.cfg.Model,
		Messages: ollamaMsgs,
		Stream:   false,
	}

	if len(a.tools) > 0 {
		reqBody.Tools = a.tools
	}

	url := strings.TrimRight(a.cfg.BaseURL, "/") + ollamaChatEndpoint

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling ollama request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating ollama request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending ollama request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading ollama response body: %w", err)
	}

	var ollamaResp ollamaResponse
	if err := json.Unmarshal(data, &ollamaResp); err != nil {
		return nil, fmt.Errorf("parsing ollama response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("Ollama API error (HTTP %d)", resp.StatusCode)
		if ollamaResp.Error != "" {
			msg = ollamaResp.Error
		}
		return nil, fmt.Errorf("%s", msg)
	}

	return parseOllamaResponse(&ollamaResp), nil
}

// toOllamaMessages converts internal chat messages to Ollama format.
func toOllamaMessages(messages []agent.ChatMessage) []ollamaMessage {
	var result []ollamaMessage

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			result = append(result, ollamaMessage{
				Role:    "system",
				Content: msg.Content,
			})
		case "user":
			result = append(result, ollamaMessage{
				Role:    "user",
				Content: msg.Content,
			})
		case "assistant":
			om := ollamaMessage{
				Role:    "assistant",
				Content: msg.Content,
			}
			if msg.ToolName != "" {
				om.ToolCalls = []ollamaToolCall{
					{
						Type: "function",
						Function: ollamaFunctionCall{
							Name:      msg.ToolName,
							Arguments: string(msg.Input),
						},
					},
				}
			}
			result = append(result, om)
		case "assistant_progress":
			result = append(result, ollamaMessage{
				Role:    "assistant",
				Content: msg.Content,
			})
		case "assistant_thinking":
			for _, block := range msg.Thinking {
				result = append(result, ollamaMessage{
					Role:    "assistant",
					Content: "[Thinking] " + block.Content,
				})
			}
		case "context_summary":
			result = append(result, ollamaMessage{
				Role:    "user",
				Content: "[Context Summary from earlier conversation]\n" + msg.Content,
			})
		case "tool_result":
			result = append(result, ollamaMessage{
				Role:    "tool",
				Content: msg.Content,
			})
		default:
			result = append(result, ollamaMessage{
				Role:    "user",
				Content: msg.Content,
			})
		}
	}

	return result
}

// parseOllamaResponse converts an Ollama API response into an AgentStep.
func parseOllamaResponse(resp *ollamaResponse) *agent.AgentStep {
	msg := resp.Message
	textContent := msg.Content

	var toolCalls []agent.ToolCall
	for _, tc := range msg.ToolCalls {
		toolCalls = append(toolCalls, agent.ToolCall{
			ID:       tc.ID,
			ToolName: tc.Function.Name,
			Input:    json.RawMessage(tc.Function.Arguments),
		})
	}

	diagnostics := &agent.StepDiagnostics{}

	if len(toolCalls) > 0 {
		return &agent.AgentStep{
			Type:        "tool_calls",
			Calls:       toolCalls,
			Content:     textContent,
			Diagnostics: diagnostics,
		}
	}

	return &agent.AgentStep{
		Type:        "assistant",
		Content:     textContent,
		Diagnostics: diagnostics,
	}
}
