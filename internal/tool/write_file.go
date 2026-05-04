package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func WriteFileTool() Definition {
	return Definition{
		Name:        "write_file",
		Description: "Write content to a file. Creates the file if it doesn't exist, overwrites if it does.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":    map[string]interface{}{"type": "string", "description": "Path to the file to write"},
				"content": map[string]interface{}{"type": "string", "description": "Content to write"},
			},
			"required": []string{"path", "content"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			resolvedPath := params.Path
			if !filepath.IsAbs(resolvedPath) {
				resolvedPath = filepath.Join(toolCtx.Cwd, params.Path)
			}
			relPath := params.Path
			if _, err := os.Stat(resolvedPath); os.IsNotExist(err) {
				relPath = params.Path + " (new file)"
			}
			if err := os.MkdirAll(filepath.Dir(resolvedPath), 0o755); err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error creating directory: %v", err)}, nil
			}
			if err := os.WriteFile(resolvedPath, []byte(params.Content), 0o644); err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error writing file: %v", err)}, nil
			}
			return &Result{Ok: true, Output: fmt.Sprintf("Wrote %d bytes to %s", len(params.Content), relPath)}, nil
		},
	}
}
