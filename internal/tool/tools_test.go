package tool

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// helper to create a temp directory for tests
func testCwd(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return dir
}

// helper to make a tool context
func testCtx(cwd string) Context {
	return Context{Cwd: cwd}
}

// ============================================================
// Registry tests
// ============================================================

func TestRegistry_RegisterAndList(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Definition{Name: "t1", Description: "first"})
	reg.Register(Definition{Name: "t2", Description: "second"})

	list := reg.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(list))
	}
}

func TestRegistry_Get(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Definition{Name: "existing", Description: "exists"})

	def, ok := reg.Get("existing")
	if !ok {
		t.Fatal("expected to find tool")
	}
	if def.Name != "existing" {
		t.Errorf("got name %q, want %q", def.Name, "existing")
	}

	_, ok = reg.Get("missing")
	if ok {
		t.Error("did not expect to find missing tool")
	}
}

func TestRegistry_ExecuteUnknown(t *testing.T) {
	reg := NewRegistry()
	result, err := reg.Execute(context.Background(), "nonexistent", nil, testCtx(testCwd(t)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for unknown tool")
	}
	if !strings.Contains(result.Output, "unknown tool") {
		t.Errorf("expected unknown tool message, got: %s", result.Output)
	}
}

func TestRegistry_ExecuteKnown(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Definition{
		Name:        "echo",
		Description: "echoes input",
		InputSchema: map[string]interface{}{},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			return &Result{Ok: true, Output: "echo: " + string(input)}, nil
		},
	})

	result, err := reg.Execute(context.Background(), "echo", json.RawMessage(`"hello"`), testCtx(testCwd(t)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Error("expected ok=true")
	}
	if result.Output != `echo: "hello"` {
		t.Errorf("unexpected output: %s", result.Output)
	}
}

func TestRegistry_AddTools(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Definition{Name: "existing", Description: "already here"})

	reg.AddTools([]Definition{
		{Name: "existing", Description: "duplicate"},
		{Name: "new_tool", Description: "brand new"},
	})

	list := reg.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(list))
	}

	// Original should not be overwritten
	def, _ := reg.Get("existing")
	if def.Description != "already here" {
		t.Errorf("original tool was overwritten: %s", def.Description)
	}
}

func TestRegistry_ConcurrentAccess(t *testing.T) {
	reg := NewRegistry()
	reg.Register(Definition{Name: "tool1", Description: "first"})

	done := make(chan struct{})
	go func() {
		for i := 0; i < 100; i++ {
			reg.Register(Definition{Name: "tool2", Description: "second"})
		}
		done <- struct{}{}
	}()
	go func() {
		for i := 0; i < 100; i++ {
			reg.List()
		}
		done <- struct{}{}
	}()
	go func() {
		for i := 0; i < 100; i++ {
			reg.Get("tool1")
		}
		done <- struct{}{}
	}()

	for i := 0; i < 3; i++ {
		<-done
	}
}

func TestNewRegistry(t *testing.T) {
	reg := NewRegistry()
	if reg == nil {
		t.Fatal("NewRegistry returned nil")
	}
	if len(reg.List()) != 0 {
		t.Error("expected empty registry")
	}
}

func TestCreateDefaultToolRegistry(t *testing.T) {
	reg := CreateDefaultToolRegistry()
	list := reg.List()
	if len(list) != 12 {
		t.Fatalf("expected 12 default tools, got %d", len(list))
	}

	expectedTools := []string{
		"read_file", "write_file", "list_files", "grep_files",
		"run_command", "ask_user", "load_skill", "edit_file",
		"patch_file", "modify_file", "web_fetch", "web_search",
	}
	for _, name := range expectedTools {
		if _, ok := reg.Get(name); !ok {
			t.Errorf("expected tool %q not found", name)
		}
	}
}

// ============================================================
// read_file tests
// ============================================================

func TestReadFileTool_Basic(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("line1\nline2\nline3\n"), 0o644)

	tool := ReadFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"test.txt"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "1|line1") {
		t.Errorf("expected line 1, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "2|line2") {
		t.Errorf("expected line 2, got: %s", result.Output)
	}
}

func TestReadFileTool_OffsetLimit(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "long.txt"), []byte("a\nb\nc\nd\ne\n"), 0o644)

	tool := ReadFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"long.txt","offset":2,"limit":2}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "2|") {
		t.Errorf("expected to start from line 2, got: %s", result.Output)
	}
}

func TestReadFileTool_FileNotFound(t *testing.T) {
	cwd := testCwd(t)

	tool := ReadFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"missing.txt"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for missing file")
	}
	if !strings.Contains(result.Output, "Error reading file") {
		t.Errorf("expected error message, got: %s", result.Output)
	}
}

// ============================================================
// write_file tests
// ============================================================

func TestWriteFileTool_Basic(t *testing.T) {
	cwd := testCwd(t)

	tool := WriteFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"output.txt","content":"hello world"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "Wrote") {
		t.Errorf("expected write confirmation, got: %s", result.Output)
	}

	// Verify file content
	content, err := os.ReadFile(filepath.Join(cwd, "output.txt"))
	if err != nil {
		t.Fatalf("file not written: %v", err)
	}
	if string(content) != "hello world" {
		t.Errorf("unexpected content: %s", string(content))
	}
}

func TestWriteFileTool_Overwrite(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "existing.txt"), []byte("old"), 0o644)

	tool := WriteFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"existing.txt","content":"new content"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "existing.txt"))
	if string(content) != "new content" {
		t.Errorf("file not overwritten, got: %s", string(content))
	}
}

func TestWriteFileTool_CreatesSubdir(t *testing.T) {
	cwd := testCwd(t)

	tool := WriteFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"sub/dir/file.txt","content":"nested"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "sub", "dir", "file.txt"))
	if string(content) != "nested" {
		t.Errorf("unexpected content: %s", string(content))
	}
}

// ============================================================
// list_files tests
// ============================================================

func TestListFilesTool_Basic(t *testing.T) {
	cwd := testCwd(t)
	os.MkdirAll(filepath.Join(cwd, "subdir"), 0o755)
	os.WriteFile(filepath.Join(cwd, "file1.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(cwd, "file2.txt"), []byte("b"), 0o644)

	tool := ListFilesTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"."}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "subdir") {
		t.Errorf("expected subdir in output, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "file1.txt") {
		t.Errorf("expected file1.txt in output, got: %s", result.Output)
	}
}

func TestListFilesTool_EmptyDir(t *testing.T) {
	cwd := testCwd(t)

	tool := ListFilesTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"."}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "empty") {
		t.Errorf("expected empty dir message, got: %s", result.Output)
	}
}

func TestListFilesTool_DirNotFound(t *testing.T) {
	cwd := testCwd(t)

	tool := ListFilesTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"nope"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for missing dir")
	}
}

// ============================================================
// grep tests
// ============================================================

func TestGrepTool_Basic(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "a.txt"), []byte("hello world\nfoo bar\n"), 0o644)
	os.WriteFile(filepath.Join(cwd, "b.txt"), []byte("hello again\nbaz\n"), 0o644)

	tool := GrepTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern":"hello"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "a.txt:1:") {
		t.Errorf("expected a.txt match, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "b.txt:1:") {
		t.Errorf("expected b.txt match, got: %s", result.Output)
	}
}

func TestGrepTool_NoMatches(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "a.txt"), []byte("nothing here\n"), 0o644)

	tool := GrepTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern":"xyznotfound"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "No matches") {
		t.Errorf("expected no matches message, got: %s", result.Output)
	}
}

func TestGrepTool_InvalidRegex(t *testing.T) {
	cwd := testCwd(t)

	tool := GrepTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern":"[invalid"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for invalid regex")
	}
	if !strings.Contains(result.Output, "Invalid regex") {
		t.Errorf("expected invalid regex message, got: %s", result.Output)
	}
}

func TestGrepTool_FileTypeFilter(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "a.go"), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(cwd, "b.txt"), []byte("package main\n"), 0o644)

	tool := GrepTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern":"package","file_type":".go"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if strings.Contains(result.Output, "b.txt") {
		t.Errorf("should not match .txt file, got: %s", result.Output)
	}
}

// ============================================================
// run_command tests
// ============================================================

func TestRunCommandTool_Basic(t *testing.T) {
	cwd := testCwd(t)

	tool := RunCommandTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"command":"echo hello"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "hello") {
		t.Errorf("expected 'hello' in output, got: %s", result.Output)
	}
}

func TestRunCommandTool_Failure(t *testing.T) {
	cwd := testCwd(t)

	tool := RunCommandTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"command":"exit 1"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for failing command")
	}
}

func TestRunCommandTool_Stderr(t *testing.T) {
	cwd := testCwd(t)

	tool := RunCommandTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"command":"echo errmsg >&2"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "STDERR") {
		t.Errorf("expected STDERR in output, got: %s", result.Output)
	}
}

// ============================================================
// ask_user tests
// ============================================================

func TestAskUserTool_Basic(t *testing.T) {
	tool := AskUserTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"question":"Is this ok?"}`), testCtx(testCwd(t)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !result.AwaitUser {
		t.Error("expected awaitUser=true")
	}
	if !strings.Contains(result.Output, "Is this ok?") {
		t.Errorf("expected question in output, got: %s", result.Output)
	}
}

func TestAskUserTool_EmptyQuestion(t *testing.T) {
	tool := AskUserTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"question":"  "}`), testCtx(testCwd(t)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for empty question")
	}
}

// ============================================================
// edit_file tests
// ============================================================

func TestEditFileTool_Basic(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("hello world\nfoo bar\n"), 0o644)

	tool := EditFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"test.txt","oldText":"hello world","newText":"goodbye world"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "test.txt"))
	if !strings.Contains(string(content), "goodbye world") {
		t.Errorf("expected replaced content, got: %s", string(content))
	}
}

func TestEditFileTool_TextNotFound(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("hello world\n"), 0o644)

	tool := EditFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"test.txt","oldText":"not there","newText":"new"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for missing text")
	}
}

func TestEditFileTool_DuplicateMatch(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("dup\ndup\n"), 0o644)

	tool := EditFileTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"path":"test.txt","oldText":"dup","newText":"unique"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for duplicate text")
	}
}

// ============================================================
// patch_file tests
// ============================================================

func TestPatchFileTool_Basic(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.go"), []byte("line A\nline B\nline C\n"), 0o644)

	type patchInput struct {
		Path  string `json:"path"`
		Patch string `json:"patch"`
	}
	input := patchInput{
		Path:  "test.go",
		Patch: "@@ -1,3 +1,3 @@\n line A\n-line B\n+line B modified\n line C\n",
	}
	inputJSON, _ := json.Marshal(input)

	tool := PatchFileTool()
	result, err := tool.Run(context.Background(), inputJSON, testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "test.go"))
	if !strings.Contains(string(content), "line B modified") {
		t.Errorf("expected patched content, got: %s", string(content))
	}
}

func TestPatchFileTool_NoMatch(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("unchanged\n"), 0o644)

	type patchInput struct {
		Path  string `json:"path"`
		Patch string `json:"patch"`
	}
	input := patchInput{
		Path:  "test.txt",
		Patch: "@@ -1,1 +1,1 @@\n-nonexistent\n+new\n",
	}
	inputJSON, _ := json.Marshal(input)

	tool := PatchFileTool()
	result, err := tool.Run(context.Background(), inputJSON, testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for unmatched patch")
	}
}

// ============================================================
// modify_file tests
// ============================================================

func TestModifyFileTool_Insert(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("line1\nline3\n"), 0o644)

	type modifyInput struct {
		Path  string `json:"path"`
		Edits []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		} `json:"edits"`
	}
	input := modifyInput{
		Path: "test.txt",
		Edits: []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		}{
			{Action: "insert", Line: 2, Content: "line2"},
		},
	}
	inputJSON, _ := json.Marshal(input)

	tool := ModifyFileTool()
	result, err := tool.Run(context.Background(), inputJSON, testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "test.txt"))
	lines := strings.Split(string(content), "\n")
	if len(lines) < 3 || lines[1] != "line2" {
		t.Errorf("expected inserted line, got: %s", string(content))
	}
}

func TestModifyFileTool_Replace(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("line1\nold\nline3\n"), 0o644)

	type modifyInput struct {
		Path  string `json:"path"`
		Edits []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		} `json:"edits"`
	}
	input := modifyInput{
		Path: "test.txt",
		Edits: []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		}{
			{Action: "replace", Line: 2, Content: "new"},
		},
	}
	inputJSON, _ := json.Marshal(input)

	tool := ModifyFileTool()
	result, err := tool.Run(context.Background(), inputJSON, testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "test.txt"))
	if !strings.Contains(string(content), "new\n") {
		t.Errorf("expected replaced content, got: %s", string(content))
	}
}

func TestModifyFileTool_Delete(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("keep\nremove\nkeep\n"), 0o644)

	type modifyInput struct {
		Path  string `json:"path"`
		Edits []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		} `json:"edits"`
	}
	input := modifyInput{
		Path: "test.txt",
		Edits: []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		}{
			{Action: "delete", Line: 2},
		},
	}
	inputJSON, _ := json.Marshal(input)

	tool := ModifyFileTool()
	result, err := tool.Run(context.Background(), inputJSON, testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "test.txt"))
	if strings.Contains(string(content), "remove") {
		t.Errorf("expected deleted content, got: %s", string(content))
	}
}

func TestModifyFileTool_OutOfRange(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "test.txt"), []byte("only one line\n"), 0o644)

	type modifyInput struct {
		Path  string `json:"path"`
		Edits []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		} `json:"edits"`
	}
	input := modifyInput{
		Path: "test.txt",
		Edits: []struct {
			Action  string `json:"action"`
			Line    int    `json:"line"`
			Content string `json:"content"`
		}{
			{Action: "replace", Line: 99, Content: "x"},
		},
	}
	inputJSON, _ := json.Marshal(input)

	tool := ModifyFileTool()
	result, err := tool.Run(context.Background(), inputJSON, testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Ok {
		t.Error("expected ok=false for out-of-range line")
	}
}

// ============================================================
// web_fetch tests
// ============================================================

func TestStripHTML(t *testing.T) {
	input := "<p>Hello <b>world</b></p>"
	got := stripHTML(input)
	if got != "Hello world" {
		t.Errorf("stripHTML: got %q, want %q", got, "Hello world")
	}
}

// ============================================================
// Registry metadata tests
// ============================================================

func TestRegistry_McpServers(t *testing.T) {
	reg := NewRegistry()
	servers := []McpServerSummary{
		{Name: "test-server", Status: "connected", ToolCount: 5},
	}
	reg.SetMcpServers(servers)

	got := reg.GetMcpServers()
	if len(got) != 1 {
		t.Fatalf("expected 1 server, got %d", len(got))
	}
	if got[0].Name != "test-server" {
		t.Errorf("expected name test-server, got %s", got[0].Name)
	}
}

func TestRegistry_GetSkills(t *testing.T) {
	reg := NewRegistry()
	skills := reg.GetSkills()
	// Initially empty
	if len(skills) != 0 {
		t.Errorf("expected 0 skills, got %d", len(skills))
	}
}

// ============================================================
// Integration: agent loop with real tools
// ============================================================

func TestReadFileViaRegistry(t *testing.T) {
	cwd := testCwd(t)
	os.WriteFile(filepath.Join(cwd, "data.txt"), []byte("hello\nworld\n"), 0o644)

	reg := NewRegistry()
	reg.Register(ReadFileTool())

	result, err := reg.Execute(context.Background(), "read_file", json.RawMessage(`{"path":"data.txt"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}
	if !strings.Contains(result.Output, "1|hello") {
		t.Errorf("expected first line, got: %s", result.Output)
	}
}

func TestWriteFileViaRegistry(t *testing.T) {
	cwd := testCwd(t)

	reg := NewRegistry()
	reg.Register(WriteFileTool())

	result, err := reg.Execute(context.Background(), "write_file", json.RawMessage(`{"path":"new.txt","content":"test data"}`), testCtx(cwd))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Ok {
		t.Fatalf("expected ok=true, got: %s", result.Output)
	}

	content, _ := os.ReadFile(filepath.Join(cwd, "new.txt"))
	if string(content) != "test data" {
		t.Errorf("expected file content, got: %s", string(content))
	}
}
