package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ReadFileTool() Definition {
	return Definition{
		Name:        "read_file",
		Description: "Read the contents of a file. Returns the file content with line numbers. Use offset/limit for large files.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":   map[string]interface{}{"type": "string", "description": "Path to the file to read (relative or absolute)"},
				"offset": map[string]interface{}{"type": "integer", "description": "Line number to start reading from (1-indexed)"},
				"limit":  map[string]interface{}{"type": "integer", "description": "Maximum number of lines to read"},
			},
			"required": []string{"path"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Path   string `json:"path"`
				Offset int    `json:"offset"`
				Limit  int    `json:"limit"`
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
			lines := strings.Split(string(content), "\n")
			start := 0
			if params.Offset > 0 {
				start = params.Offset - 1
			}
			end := len(lines)
			if params.Limit > 0 && start+params.Limit < end {
				end = start + params.Limit
			}
			var numbered []string
			for i := start; i < end && i < len(lines); i++ {
				numbered = append(numbered, fmt.Sprintf("%d|%s", i+1, lines[i]))
			}
			output := strings.Join(numbered, "\n")
			if end < len(lines) {
				output += fmt.Sprintf("\n\n[File truncated: showing lines %d-%d of %d total lines]", start+1, end, len(lines))
			}
			return &Result{Ok: true, Output: output}, nil
		},
	}
}
