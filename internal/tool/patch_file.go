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

func PatchFileTool() Definition {
	return Definition{
		Name:        "patch_file",
		Description: "Apply a unified diff patch to a file. Supports standard unified diff format.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":  map[string]interface{}{"type": "string", "description": "Path to the file to patch"},
				"patch": map[string]interface{}{"type": "string", "description": "Unified diff patch content"},
			},
			"required": []string{"path", "patch"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Path  string `json:"path"`
				Patch string `json:"patch"`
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

			// Simple patch application: search/replace pairs from unified diff
			hunkHeader := regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+\d+(?:,\d+)? @@`)
			lines := strings.Split(params.Patch, "\n")
			result := fileContent
			applied := 0

			var currentOld, currentNew []string
			for _, line := range lines {
				if hunkHeader.MatchString(line) {
					// Apply previous hunk
					if len(currentOld) > 0 || len(currentOld) == 0 && len(currentNew) > 0 {
						oldBlock := strings.Join(currentOld, "\n")
						newBlock := strings.Join(currentNew, "\n")
						if strings.Contains(result, oldBlock) {
							result = strings.Replace(result, oldBlock, newBlock, 1)
							applied++
						}
					}
					currentOld = nil
					currentNew = nil
					continue
				}
				if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
					currentOld = append(currentOld, line[1:])
				} else if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
					currentNew = append(currentNew, line[1:])
				} else if strings.HasPrefix(line, " ") {
					currentOld = append(currentOld, line[1:])
					currentNew = append(currentNew, line[1:])
				}
			}
			// Apply last hunk
			if len(currentOld) > 0 {
				oldBlock := strings.Join(currentOld, "\n")
				newBlock := strings.Join(currentNew, "\n")
				if strings.Contains(result, oldBlock) {
					result = strings.Replace(result, oldBlock, newBlock, 1)
					applied++
				}
			}

			if applied == 0 {
				return &Result{Ok: false, Output: "Could not apply patch - no matching hunks found"}, nil
			}

			if err := os.WriteFile(resolvedPath, []byte(result), 0o644); err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error writing file: %v", err)}, nil
			}
			return &Result{Ok: true, Output: fmt.Sprintf("Applied %d hunk(s) to %s", applied, params.Path)}, nil
		},
	}
}
