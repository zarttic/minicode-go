package goal

import (
	"context"
	"encoding/json"

	"github.com/minicode/minicode-go/internal/tool"
)

// ProgressTool creates a goal_progress tool bound to a goal Manager.
// The model uses this tool to report progress toward the current goal.
func ProgressTool(manager *Manager) tool.Definition {
	return tool.Definition{
		Name:        "goal_progress",
		Description: "Report progress toward the current goal. " +
			"Use this to log what you've done and what remains. " +
			"Set done=true when the goal objective is fully achieved. " +
			"Set pause=true to pause the goal (user must /goal resume to continue).",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text": map[string]interface{}{
					"type":        "string",
					"description": "Progress note describing current status, what was done, and what remains.",
				},
				"done": map[string]interface{}{
					"type":        "boolean",
					"description": "Set to true when the goal is fully achieved.",
				},
				"pause": map[string]interface{}{
					"type":        "boolean",
					"description": "Set to true to pause goal pursuit.",
				},
			},
			"required": []string{"text"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx tool.Context) (*tool.Result, error) {
			var params ProgressInput
			if err := json.Unmarshal(input, &params); err != nil {
				return &tool.Result{Ok: false, Output: "invalid input: " + err.Error()}, nil
			}
			result, err := manager.RecordProgress(ctx, params)
			if err != nil {
				return &tool.Result{Ok: false, Output: err.Error()}, nil
			}
			return &tool.Result{Ok: true, Output: result}, nil
		},
	}
}
