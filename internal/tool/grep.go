package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func GrepTool() Definition {
	return Definition{
		Name:        "grep_files",
		Description: "Search for a regex pattern in files. Returns matching files and line numbers.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"pattern":   map[string]interface{}{"type": "string", "description": "Regex pattern to search for"},
				"path":      map[string]interface{}{"type": "string", "description": "Directory or file path to search in"},
				"file_type": map[string]interface{}{"type": "string", "description": "Filter by file extension, e.g. '.go'"},
			},
			"required": []string{"pattern"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Pattern  string `json:"pattern"`
				Path     string `json:"path"`
				FileType string `json:"file_type"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			searchPath := params.Path
			if searchPath == "" {
				searchPath = toolCtx.Cwd
			}
			if !filepath.IsAbs(searchPath) {
				searchPath = filepath.Join(toolCtx.Cwd, searchPath)
			}
			re, err := regexp.Compile(params.Pattern)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Invalid regex: %v", err)}, nil
			}
			var results []string
			err = filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				if params.FileType != "" && !strings.HasSuffix(path, params.FileType) {
					return nil
				}
				content, err := os.ReadFile(path)
				if err != nil {
					return nil
				}
				lines := strings.Split(string(content), "\n")
				for i, line := range lines {
					if re.MatchString(line) {
						relPath, _ := filepath.Rel(toolCtx.Cwd, path)
						results = append(results, fmt.Sprintf("%s:%d: %s", relPath, i+1, strings.TrimSpace(line)))
					}
				}
				return nil
			})
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Search error: %v", err)}, nil
			}
			if len(results) == 0 {
				return &Result{Ok: true, Output: "No matches found."}, nil
			}
			if len(results) > 100 {
				results = results[:100]
				results = append(results, "\n[Showing first 100 matches. Use a more specific pattern for more results.]")
			}
			return &Result{Ok: true, Output: strings.Join(results, "\n")}, nil
		},
	}
}
