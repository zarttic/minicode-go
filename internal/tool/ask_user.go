package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func AskUserTool() Definition {
	return Definition{
		Name:        "ask_user",
		Description: "Ask the user a question and wait for their response. Use when clarification is needed.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"question": map[string]interface{}{"type": "string", "description": "The question to ask the user"},
			},
			"required": []string{"question"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Question string `json:"question"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			q := strings.TrimSpace(params.Question)
			if q == "" {
				return &Result{Ok: false, Output: "Question cannot be empty"}, nil
			}
			return &Result{
				Ok:        true,
				Output:    fmt.Sprintf("Question for user: %s\n\nWaiting for user response...", q),
				AwaitUser: true,
			}, nil
		},
	}
}
