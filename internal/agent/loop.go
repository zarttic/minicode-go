package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/minicode/minicode-go/internal/goal"
	"github.com/minicode/minicode-go/internal/permission"
	"github.com/minicode/minicode-go/internal/tool"
)

// ModelAdapter is the interface that all AI provider adapters must implement.
// Each provider (Anthropic, OpenAI, etc.) provides a concrete implementation.
// Defined here to avoid circular dependency with provider package.
type ModelAdapter interface {
	// Next sends messages to the model and returns the next agent step
	Next(ctx context.Context, messages []ChatMessage) (*AgentStep, error)
	// Name returns the model identifier string
	Name() string
}

// AgentTurnOptions configures a single agent turn
type AgentTurnOptions struct {
	Model              ModelAdapter
	Tools              *tool.Registry
	Messages           []ChatMessage
	Cwd                string
	Permissions        *permission.Manager
	MaxSteps           int
	ModelName          string
	OnToolStart        func(toolName string, input json.RawMessage)
	OnToolResult       func(toolName string, output string, isError bool)
	OnAssistantMessage func(content string)
	OnProgressMessage  func(content string)
	// GoalManager, if set, enables goal continuation after a final response.
	// When a goal is active and the model produces a final (non-tool) response,
	// the loop injects a continuation prompt instead of returning, continuing
	// the turn until the goal is no longer active or maxSteps is reached.
	GoalManager *goal.Manager
	// TODO(T6): add OnAutoCompact and OnContextStats callbacks
	// TODO(T5): add ContentReplacementState
}

// RunAgentTurn executes the main agent loop.
// It repeatedly calls the model, processes assistant messages and tool calls,
// until a final response is produced or the step limit is reached.
func RunAgentTurn(ctx context.Context, opts AgentTurnOptions) ([]ChatMessage, error) {
	maxSteps := opts.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 20
	}
	modelName := opts.ModelName
	messages := make([]ChatMessage, len(opts.Messages))
	copy(messages, opts.Messages)

	emptyResponseRetryCount := 0
	recoverableThinkingRetryCount := 0
	toolErrorCount := 0
	sawToolResultThisTurn := false

	pushContinuationPrompt := func(content string) {
		messages = append(messages, ChatMessage{
			Role:    "user",
			Content: content,
		})
	}

	appendThinkingBlocks := func(blocks []ThinkingBlock) {
		if len(blocks) == 0 {
			return
		}
		messages = append(messages, ChatMessage{
			Role:     "assistant_thinking",
			Thinking: blocks,
		})
	}

	for step := 0; step < maxSteps; step++ {
		// TODO(T6): microcompact - lightweight tool_result cleanup on every step
		if modelName != "" {
			// messages = microcompact(messages, modelName)
		}

		// TODO(T6): AutoCompact - LLM-based compression when context is critical (first step only)
		// if step == 0 && modelName != "" { ... }

		next, err := opts.Model.Next(ctx, messages)
		if err != nil {
			return messages, err
		}

		if next == nil {
			return messages, nil
		}

		if next.Type == "assistant" {
			isEmpty := len(strings.TrimSpace(next.Content)) == 0

			// Handle progress messages
			if !isEmpty && next.Kind == "progress" {
				if opts.OnProgressMessage != nil {
					opts.OnProgressMessage(next.Content)
				}
				appendThinkingBlocks(next.ThinkingBlocks)
				messages = append(messages, ChatMessage{
					Role:    "assistant_progress",
					Content: next.Content,
				})
				var prompt string
				if sawToolResultThisTurn {
					prompt = "Continue from your progress update. You have already used tools in this turn, so treat plain status text as progress, not a final answer. Respond with the next concrete tool call, code change, or an explicit <final> answer only if the task is truly complete."
				} else {
					prompt = "Continue immediately from your <progress> update with concrete tool calls, code changes, or an explicit <final> answer only if the task is complete."
				}
				pushContinuationPrompt(prompt)
				continue
			}

			// Handle recoverable thinking stop
			if isEmpty && isRecoverableThinkingStop(next) && recoverableThinkingRetryCount < 3 {
				recoverableThinkingRetryCount++
				var progressContent string
				if next.Diagnostics != nil && next.Diagnostics.StopReason == "max_tokens" {
					progressContent = "The model hit max_tokens during thinking, resuming for the next actionable step..."
				} else {
					progressContent = "The model returned pause_turn, resuming..."
				}
				if opts.OnProgressMessage != nil {
					opts.OnProgressMessage(progressContent)
				}
				messages = append(messages, ChatMessage{
					Role:    "assistant_progress",
					Content: progressContent,
				})
				var prompt string
				if next.Diagnostics != nil && next.Diagnostics.StopReason == "max_tokens" {
					prompt = "Your previous response hit max_tokens during thinking before producing the next actionable step. Resume immediately and continue with the next concrete tool call, code change, or an explicit <final> answer only if the task is complete. Do not repeat the earlier plan."
				} else {
					prompt = "Resume from the previous pause_turn and continue the task immediately. Produce the next concrete tool call, code change, or an explicit <final> answer only if the task is complete."
				}
				pushContinuationPrompt(prompt)
				continue
			}

			// Handle empty response retry
			if isEmpty && emptyResponseRetryCount < 2 {
				emptyResponseRetryCount++
				var prompt string
				if sawToolResultThisTurn {
					prompt = "Your last response was empty after recent tool results. Continue immediately by trying the next concrete step, adapting to any tool errors, or giving an explicit <final> answer only if the task is complete."
				} else {
					prompt = "Your last response was empty. Continue immediately with concrete tool calls, code changes, or an explicit <final> answer only if the task is complete."
				}
				pushContinuationPrompt(prompt)
				continue
			}

			// Handle empty response after retries exhausted
			if isEmpty {
				diagnosticsSuffix := formatDiagnostics(next)
				var fallbackContent string
				if sawToolResultThisTurn {
					if toolErrorCount > 0 {
						fallbackContent = "The model returned an empty response after tool execution. The last turn had tool errors; please retry, adjust commands, or try an alternative approach." + diagnosticsSuffix
					} else {
						fallbackContent = "The model returned an empty response after tool execution. Please retry, or ask the model to continue with remaining steps." + diagnosticsSuffix
					}
				} else {
					fallbackContent = "The model returned an empty response. Please retry, or ask the model to continue." + diagnosticsSuffix
				}
				if opts.OnAssistantMessage != nil {
					opts.OnAssistantMessage(fallbackContent)
				}
				appendThinkingBlocks(next.ThinkingBlocks)
				return append(messages, ChatMessage{
					Role:    "assistant",
					Content: fallbackContent,
				}), nil
			}

			// Normal final assistant response
			assistantMessage := ChatMessage{
				Role:    "assistant",
				Content: next.Content,
			}
			if next.Usage != nil {
				assistantMessage.Usage = next.Usage
			}
			appendThinkingBlocks(next.ThinkingBlocks)
			result := append(messages, assistantMessage)
			if opts.OnAssistantMessage != nil {
				opts.OnAssistantMessage(next.Content)
			}

			// Goal continuation: if a goal is active, inject a continuation prompt
			// instead of ending the turn.
			if opts.GoalManager != nil {
				if prompt, ok := opts.GoalManager.BuildContinuationPrompt(); ok {
					turnTokens := 0
					if next.Usage != nil {
						turnTokens = next.Usage.TotalTokens
					}
					opts.GoalManager.OnTurnEnd(turnTokens) //nolint:errcheck
					pushContinuationPrompt(prompt)
					continue
				}
			}

			return result, nil
		}

		// Handle tool_calls step
		appendThinkingBlocks(next.ThinkingBlocks)

		// Handle content in tool_calls step
		if next.Content != "" {
			if next.Kind == "progress" {
				if opts.OnProgressMessage != nil {
					opts.OnProgressMessage(next.Content)
				}
				contentMsg := ChatMessage{
					Role:    "assistant_progress",
					Content: next.Content,
				}
				if next.Usage != nil {
					contentMsg.Usage = next.Usage
				}
				messages = append(messages, contentMsg)
				pushContinuationPrompt("Continue immediately from your <progress> update with concrete tool calls, code changes, or an explicit <final> answer only if the task is complete.")
			} else {
				if opts.OnAssistantMessage != nil {
					opts.OnAssistantMessage(next.Content)
				}
				contentMsg := ChatMessage{
					Role:    "assistant",
					Content: next.Content,
				}
				messages = append(messages, contentMsg)
			}
		}

		// If no tool calls and we have non-progress content, return
		if len(next.Calls) == 0 && next.Content != "" && next.Kind != "progress" {
			return messages, nil
		}

		// Execute each tool call
		toolCallMessages := make([]ChatMessage, 0, len(next.Calls))
		toolResultMessages := make([]ChatMessage, 0, len(next.Calls))
		var awaitUserEntry *struct {
			result  *tool.Result
			content string
		}

		for i, call := range next.Calls {
			if opts.OnToolStart != nil {
				opts.OnToolStart(call.ToolName, call.Input)
			}

			toolCtx := tool.Context{
				Cwd:         opts.Cwd,
				Permissions: opts.Permissions,
			}

			result, err := opts.Tools.Execute(ctx, call.ToolName, call.Input, toolCtx)
			if err != nil {
				result = &tool.Result{
					Ok:     false,
					Output: err.Error(),
				}
			}

			sawToolResultThisTurn = true
			if !result.Ok {
				toolErrorCount++
			}
			if opts.OnToolResult != nil {
				opts.OnToolResult(call.ToolName, result.Output, !result.Ok)
			}

			// Attach usage from the step to the last tool call message
			toolCallMsg := ChatMessage{
				Role:      "assistant_tool_call",
				ToolUseID: call.ID,
				ToolName:  call.ToolName,
				Input:     call.Input,
			}
			if i == len(next.Calls)-1 && next.Usage != nil {
				toolCallMsg.Usage = next.Usage
			}
			toolCallMessages = append(toolCallMessages, toolCallMsg)

			toolResultMsg := ChatMessage{
				Role:      "tool_result",
				ToolUseID: call.ID,
				ToolName:  call.ToolName,
				Content:   result.Output,
				IsError:   !result.Ok,
			}
			toolResultMessages = append(toolResultMessages, toolResultMsg)

			// Check for await_user
			if result.AwaitUser && awaitUserEntry == nil {
				question := strings.TrimSpace(result.Output)
				if len(question) > 0 {
					awaitUserEntry = &struct {
						result  *tool.Result
						content string
					}{result: result, content: question}
				}
			}
		}

		// Append tool call and result messages
		messages = append(messages, toolCallMessages...)
		messages = append(messages, toolResultMessages...)

		// Handle await_user: add final assistant message with question and return
		if awaitUserEntry != nil {
			if opts.OnAssistantMessage != nil {
				opts.OnAssistantMessage(awaitUserEntry.content)
			}
			return append(messages, ChatMessage{
				Role:    "assistant",
				Content: awaitUserEntry.content,
			}), nil
		}
	}

	// Max steps reached
	maxStepContent := "Reached the maximum tool step limit. The turn has been stopped."
	if opts.GoalManager != nil {
		if g := opts.GoalManager.ActiveGoal(); g != nil && g.IsActive() {
			maxStepContent += "\nYour goal is still active. Continue working on it in the next turn."
			opts.GoalManager.RecordProgress(context.Background(), goal.ProgressInput{
				Text: fmt.Sprintf("Turn hit max steps (%d). Will continue next turn.", maxSteps),
			}) //nolint:errcheck
		}
	}
	if opts.OnAssistantMessage != nil {
		opts.OnAssistantMessage(maxStepContent)
	}
	return append(messages, ChatMessage{
		Role:    "assistant",
		Content: maxStepContent,
	}), nil
}

// isEmptyAssistantResponse checks if an assistant response is empty
func isEmptyAssistantResponse(content string) bool {
	return len(strings.TrimSpace(content)) == 0
}

// isRecoverableThinkingStop checks if the model stopped for a recoverable thinking reason
func isRecoverableThinkingStop(step *AgentStep) bool {
	if !isEmptyAssistantResponse(step.Content) {
		return false
	}
	if step.Diagnostics == nil {
		return false
	}
	if step.Diagnostics.StopReason != "pause_turn" && step.Diagnostics.StopReason != "max_tokens" {
		return false
	}
	blockTypes := step.Diagnostics.BlockTypes
	ignored := step.Diagnostics.IgnoredBlockTypes
	for _, bt := range blockTypes {
		if bt == "thinking" {
			return true
		}
	}
	for _, bt := range ignored {
		if bt == "thinking" {
			return true
		}
	}
	return false
}

// formatDiagnostics formats diagnostic info into a suffix string
func formatDiagnostics(step *AgentStep) string {
	if step.Diagnostics == nil {
		return ""
	}
	var parts []string
	if step.Diagnostics.StopReason != "" {
		parts = append(parts, "stop_reason="+step.Diagnostics.StopReason)
	}
	if len(step.Diagnostics.BlockTypes) > 0 {
		parts = append(parts, "blocks="+strings.Join(step.Diagnostics.BlockTypes, ","))
	}
	if len(step.Diagnostics.IgnoredBlockTypes) > 0 {
		parts = append(parts, "ignored="+strings.Join(step.Diagnostics.IgnoredBlockTypes, ","))
	}
	if len(parts) == 0 {
		return ""
	}
	return " Diagnostics: " + strings.Join(parts, "; ") + "."
}
