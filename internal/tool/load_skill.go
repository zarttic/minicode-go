package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/minicode/minicode-go/internal/skills"
)

func LoadSkillTool() Definition {
	return Definition{
		Name:        "load_skill",
		Description: "Load a skill by name to get detailed instructions for a specific workflow.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{"type": "string", "description": "Name of the skill to load"},
			},
			"required": []string{"name"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			skill, err := skills.LoadSkill(toolCtx.Cwd, params.Name)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error loading skill: %v", err)}, nil
			}
			if skill == nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Skill '%s' not found", params.Name)}, nil
			}
			return &Result{
				Ok:     true,
				Output: fmt.Sprintf("=== Skill: %s ===\n%s", skill.Name, skill.Content),
			}, nil
		},
	}
}
