package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func ListFilesTool() Definition {
	return Definition{
		Name:        "list_files",
		Description: "List files and directories in a given path.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path": map[string]interface{}{"type": "string", "description": "Directory path to list"},
			},
			"required": []string{"path"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			dir := params.Path
			if !filepath.IsAbs(dir) {
				dir = filepath.Join(toolCtx.Cwd, params.Path)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error listing directory: %v", err)}, nil
			}
			sort.Slice(entries, func(i, j int) bool {
				if entries[i].IsDir() != entries[j].IsDir() {
					return entries[i].IsDir()
				}
				return entries[i].Name() < entries[j].Name()
			})
			var lines []string
			for _, entry := range entries {
				prefix := "[file]"
				if entry.IsDir() {
					prefix = "[dir]"
				}
				lines = append(lines, fmt.Sprintf("%s %s", prefix, entry.Name()))
			}
			if len(lines) == 0 {
				return &Result{Ok: true, Output: "(empty directory)"}, nil
			}
			return &Result{Ok: true, Output: strings.Join(lines, "\n")}, nil
		},
	}
}
