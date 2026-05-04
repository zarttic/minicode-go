package workspace

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ResolvePath joins the tool context path with the target path and verifies
// that the resolved path does not escape the workspace root via ".." segments.
func ResolvePath(toolCtxPath, targetPath string) (string, error) {
	resolved := filepath.Join(toolCtxPath, targetPath)
	resolved = filepath.Clean(resolved)

	rel, err := filepath.Rel(toolCtxPath, resolved)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path escapes workspace: %s", targetPath)
	}
	return resolved, nil
}
