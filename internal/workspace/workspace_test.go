package workspace

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func pathContains(haystack, needle string) bool {
	// Handle both forward and backslashes on Windows
	return strings.Contains(haystack, needle) ||
		strings.Contains(haystack, strings.ReplaceAll(needle, "/", string(filepath.Separator)))
}

func TestResolvePath_Simple(t *testing.T) {
	resolved, err := ResolvePath("/home/user/project", "src/main.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(resolved, string(filepath.Separator)+"src"+string(filepath.Separator)+"main.go") &&
		!strings.HasSuffix(resolved, "/src/main.go") {
		t.Errorf("expected suffix containing 'src/main.go', got: %s", resolved)
	}
}

func TestResolvePath_Subdir(t *testing.T) {
	resolved, err := ResolvePath("/home/user/project", "a/b/c/file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !pathContains(resolved, "a/b/c/file.txt") {
		t.Errorf("unexpected resolved path: %s", resolved)
	}
}

func TestResolvePath_DotDot_Escapes(t *testing.T) {
	_, err := ResolvePath("/home/user/project", "../secret")
	if err == nil {
		t.Fatal("expected error for path traversal")
	}
	if !strings.Contains(err.Error(), "escapes workspace") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResolvePath_DotDotNested(t *testing.T) {
	_, err := ResolvePath("/home/user/project", "docs/../../etc/passwd")
	if err == nil {
		t.Fatal("expected error for nested path traversal")
	}
}

func TestResolvePath_AbsoluteInside(t *testing.T) {
	resolved, err := ResolvePath("/home/user/project", "/home/user/project/file.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(resolved, string(filepath.Separator)+"file.go") {
		t.Errorf("unexpected resolved path: %s", resolved)
	}
}

func TestResolvePath_Clean(t *testing.T) {
	resolved, err := ResolvePath("/home/user/project", "./src/./main.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !pathContains(resolved, "src/main.go") {
		t.Errorf("unexpected resolved path: %s", resolved)
	}
}

func TestResolvePath_Empty(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows-specific path behavior")
	}
	resolved, err := ResolvePath("/home/user/project", ".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved != "/home/user/project" {
		t.Errorf("expected '/home/user/project', got: %s", resolved)
	}
}
