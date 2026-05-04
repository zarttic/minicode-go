package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ModifyFileTool() Definition {
	return Definition{
		Name:        "modify_file",
		Description: "Modify a file using line-based operations: insert, replace, or delete lines.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{"type": "string", "description": "Path to the file to modify"},
				"edits": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"action": map[string]interface{}{"type": "string", "description": "Action: insert, replace, or delete"},
							"line":   map[string]interface{}{"type": "integer", "description": "Line number (1-indexed)"},
							"content": map[string]interface{}{"type": "string", "description": "Content to write (for insert/replace)"},
						},
					},
				},
			},
			"required": []string{"path", "edits"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Path  string `json:"path"`
				Edits []struct {
					Action  string `json:"action"`
					Line    int    `json:"line"`
					Content string `json:"content"`
				} `json:"edits"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			resolvedPath := params.Path
			if !filepath.IsAbs(resolvedPath) {
				resolvedPath = filepath.Join(toolCtx.Cwd, params.Path)
			}
			content, err := os.ReadFile(resolvedPath)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error reading file: %v", err)}, nil
			}

			// Build a mutable line-slice
			lines := strings.Split(string(content), "\n")

			// Track offsets as we insert/delete (line numbers shift)
			offset := 0
			for _, edit := range params.Edits {
				lineIdx := edit.Line - 1 + offset
				switch edit.Action {
				case "insert":
					if lineIdx < 0 {
						lineIdx = 0
					}
					// Insert before lineIdx
					lines = append(lines[:lineIdx], append([]string{edit.Content}, lines[lineIdx:]...)...)
					offset++
				case "replace":
					if lineIdx < 0 || lineIdx >= len(lines) {
						return &Result{Ok: false, Output: fmt.Sprintf("Line %d out of range for replace", edit.Line)}, nil
					}
					lines[lineIdx] = edit.Content
				case "delete":
					if lineIdx < 0 || lineIdx >= len(lines) {
						return &Result{Ok: false, Output: fmt.Sprintf("Line %d out of range for delete", edit.Line)}, nil
					}
					lines = append(lines[:lineIdx], lines[lineIdx+1:]...)
					offset--
				default:
					return &Result{Ok: false, Output: fmt.Sprintf("Unknown action: %s", edit.Action)}, nil
				}
			}

			newContent := strings.Join(lines, "\n")
			if err := os.WriteFile(resolvedPath, []byte(newContent), 0o644); err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error writing file: %v", err)}, nil
			}
			return &Result{Ok: true, Output: fmt.Sprintf("Applied %d edit(s) to %s", len(params.Edits), params.Path)}, nil
		},
	}
}
