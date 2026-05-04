package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func EditFileTool() Definition {
	return Definition{
		Name:        "edit_file",
		Description: "Edit a file by replacing exact text. The oldText must match exactly (including whitespace).",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":     map[string]interface{}{"type": "string", "description": "Path to the file to edit"},
				"oldText":  map[string]interface{}{"type": "string", "description": "Exact text to find and replace (must match exactly)"},
				"newText":  map[string]interface{}{"type": "string", "description": "Replacement text"},
			},
			"required": []string{"path", "oldText", "newText"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Path    string `json:"path"`
				OldText string `json:"oldText"`
				NewText string `json:"newText"`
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
			fileContent := string(content)
			if !strings.Contains(fileContent, params.OldText) {
				return &Result{Ok: false, Output: fmt.Sprintf("Text not found in file: %q", params.OldText)}, nil
			}
			count := strings.Count(fileContent, params.OldText)
			if count > 1 {
				return &Result{Ok: false, Output: fmt.Sprintf("Text appears %d times in file; use a more specific match", count)}, nil
			}
			newContent := strings.Replace(fileContent, params.OldText, params.NewText, 1)
			if err := os.WriteFile(resolvedPath, []byte(newContent), 0o644); err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error writing file: %v", err)}, nil
			}
			return &Result{Ok: true, Output: fmt.Sprintf("Successfully replaced text in %s", params.Path)}, nil
		},
	}
}
