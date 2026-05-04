package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSettingsFile_Nonexistent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.json")
	s, err := readSettingsFile(path)
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if s.Model != "" || len(s.Env) > 0 || len(s.McpServers) > 0 {
		t.Fatal("expected empty settings for missing file")
	}
}

func TestReadSettingsFile_ValidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	content := `{"model": "claude-sonnet-4", "env": {"FOO": "bar"}}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := readSettingsFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Model != "claude-sonnet-4" {
		t.Fatalf("expected model 'claude-sonnet-4', got %q", s.Model)
	}
	if s.Env["FOO"] != "bar" {
		t.Fatalf("expected env FOO=bar, got %q", s.Env["FOO"])
	}
}

func TestReadSettingsFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := readSettingsFile(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestReadMCPConfigFile_NoMcpServersKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp.json")
	if err := os.WriteFile(path, []byte(`{"something": "else"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	servers, err := readMCPConfigFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected no servers, got %d", len(servers))
	}
}

func TestReadMCPConfigFile_Valid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp.json")
	content := `{
		"mcpServers": {
			"my-server": {"command": "npx", "args": ["-y", "server-pkg"], "env": {"TOKEN": "abc"}}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	servers, err := readMCPConfigFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	srv, ok := servers["my-server"]
	if !ok {
		t.Fatal("expected 'my-server' key")
	}
	if srv.Command != "npx" {
		t.Fatalf("expected command 'npx', got %q", srv.Command)
	}
	if len(srv.Args) != 2 || srv.Args[0] != "-y" {
		t.Fatalf("unexpected args: %v", srv.Args)
	}
	if srv.Env["TOKEN"] != "abc" {
		t.Fatalf("expected env TOKEN=abc, got %q", srv.Env["TOKEN"])
	}
}

func TestMergeSettings_Scalars(t *testing.T) {
	base := MiniCodeSettings{
		Model:           "base-model",
		MaxOutputTokens: 100,
	}
	override := MiniCodeSettings{
		Model: "override-model",
	}
	merged := mergeSettings(base, override)
	if merged.Model != "override-model" {
		t.Fatalf("expected 'override-model', got %q", merged.Model)
	}
	if merged.MaxOutputTokens != 100 {
		t.Fatalf("expected MaxOutputTokens=100, got %d", merged.MaxOutputTokens)
	}
}

func TestMergeSettings_Env(t *testing.T) {
	base := MiniCodeSettings{
		Env: map[string]string{"A": "1", "B": "2"},
	}
	override := MiniCodeSettings{
		Env: map[string]string{"B": "3", "C": "4"},
	}
	merged := mergeSettings(base, override)
	if merged.Env["A"] != "1" || merged.Env["B"] != "3" || merged.Env["C"] != "4" {
		t.Fatalf("unexpected env merge: %v", merged.Env)
	}
}

func TestMergeSettings_McpServers(t *testing.T) {
	base := MiniCodeSettings{
		McpServers: map[string]McpServerConfig{
			"srv1": {Command: "cmd1", Args: []string{"a"}, Env: map[string]string{"K": "v1"}},
		},
	}
	override := MiniCodeSettings{
		McpServers: map[string]McpServerConfig{
			"srv1": {Args: []string{"b"}, Env: map[string]string{"K2": "v2"}},
			"srv2": {Command: "cmd2"},
		},
	}
	merged := mergeSettings(base, override)
	srv1 := merged.McpServers["srv1"]
	if srv1.Command != "cmd1" {
		t.Fatalf("expected command preserved, got %q", srv1.Command)
	}
	// Args from override should take precedence
	if len(srv1.Args) != 1 || srv1.Args[0] != "b" {
		t.Fatalf("expected overridden args, got %v", srv1.Args)
	}
	// Env deep-merge
	if srv1.Env["K"] != "v1" || srv1.Env["K2"] != "v2" {
		t.Fatalf("expected merged env, got %v", srv1.Env)
	}
	srv2 := merged.McpServers["srv2"]
	if srv2.Command != "cmd2" {
		t.Fatal("expected srv2 to be added")
	}
}

func TestSaveMiniCodeSettings(t *testing.T) {
	dir := t.TempDir()
	origPath := MiniCodeSettingsPath
	// Write initial
	initialPath := filepath.Join(dir, "settings.json")
	MiniCodeSettingsPath = initialPath
	defer func() { MiniCodeSettingsPath = origPath }()

	if err := SaveMiniCodeSettings(&MiniCodeSettings{
		Model:   "model-v1",
		Env:     map[string]string{"X": "1"},
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back
	s, err := readSettingsFile(initialPath)
	if err != nil {
		t.Fatal(err)
	}
	if s.Model != "model-v1" {
		t.Fatalf("expected model-v1 after save, got %q", s.Model)
	}

	// Save again with updates
	if err := SaveMiniCodeSettings(&MiniCodeSettings{
		Env: map[string]string{"X": "2", "Y": "3"},
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, err = readSettingsFile(initialPath)
	if err != nil {
		t.Fatal(err)
	}
	if s.Model != "model-v1" {
		t.Fatalf("expected model preserved, got %q", s.Model)
	}
	if s.Env["X"] != "2" || s.Env["Y"] != "3" {
		t.Fatalf("unexpected env: %v", s.Env)
	}
}

func TestLoadRuntimeConfig_NoModel(t *testing.T) {
	dir := t.TempDir()
	// Create empty settings file
	settingsPath := filepath.Join(dir, "settings.json")
	os.MkdirAll(filepath.Dir(settingsPath), 0o755)
	os.WriteFile(settingsPath, []byte(`{}`), 0o644)

	origSettingsPath := MiniCodeSettingsPath
	origClaudePath := ClaudeSettingsPath
	defer func() {
		MiniCodeSettingsPath = origSettingsPath
		ClaudeSettingsPath = origClaudePath
		os.Unsetenv("MINI_CODE_MODEL")
		os.Unsetenv("ANTHROPIC_AUTH_TOKEN")
	}()

	MiniCodeSettingsPath = settingsPath
	ClaudeSettingsPath = filepath.Join(dir, "claude", "settings.json")
	os.MkdirAll(filepath.Dir(ClaudeSettingsPath), 0o755)
	os.WriteFile(ClaudeSettingsPath, []byte(`{}`), 0o644)

	os.Unsetenv("ANTHROPIC_MODEL")

	_, err := LoadRuntimeConfig()
	if err == nil {
		t.Fatal("expected error for no model configured")
	}
}

func TestLoadRuntimeConfig_ModelAndAuth(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	os.WriteFile(settingsPath, []byte(`{"model": "test-model"}`), 0o644)

	origSettingsPath := MiniCodeSettingsPath
	origClaude := ClaudeSettingsPath
	origMCP := MiniCodeMCPPath
	origBaseURL := os.Getenv("ANTHROPIC_BASE_URL")
	defer func() {
		MiniCodeSettingsPath = origSettingsPath
		ClaudeSettingsPath = origClaude
		MiniCodeMCPPath = origMCP
		os.Setenv("ANTHROPIC_BASE_URL", origBaseURL)
		os.Unsetenv("MINI_CODE_MODEL")
		os.Unsetenv("ANTHROPIC_AUTH_TOKEN")
		os.Unsetenv("ANTHROPIC_API_KEY")
	}()

	MiniCodeSettingsPath = settingsPath
	ClaudeSettingsPath = filepath.Join(dir, "claude", "settings.json")
	os.MkdirAll(filepath.Dir(ClaudeSettingsPath), 0o755)
	os.WriteFile(ClaudeSettingsPath, []byte(`{}`), 0o644)
	MiniCodeMCPPath = filepath.Join(dir, "mcp.json")

	os.Unsetenv("ANTHROPIC_BASE_URL")
	os.Setenv("ANTHROPIC_AUTH_TOKEN", "test-token")

	cfg, err := LoadRuntimeConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Model != "test-model" {
		t.Fatalf("expected model 'test-model', got %q", cfg.Model)
	}
	if cfg.AuthToken != "test-token" {
		t.Fatalf("expected auth token 'test-token', got %q", cfg.AuthToken)
	}
	if cfg.BaseURL != defaultBaseURL {
		t.Fatalf("expected default base URL, got %q", cfg.BaseURL)
	}
}

func TestLoadEffectiveSettings_Priority(t *testing.T) {
	dir := t.TempDir()

	claudeSettings := filepath.Join(dir, "claude", "settings.json")
	os.MkdirAll(filepath.Dir(claudeSettings), 0o755)
	os.WriteFile(claudeSettings, []byte(`{"model": "from-claude", "env": {"A": "1"}}`), 0o644)

	globalMCP := filepath.Join(dir, "mcp.json")
	os.WriteFile(globalMCP, []byte(`{"mcpServers": {"g": {"command": "gc"}}}`), 0o644)

	projectMCP := filepath.Join(dir, "project-mcp.json")
	os.WriteFile(projectMCP, []byte(`{"mcpServers": {"p": {"command": "pc"}}}`), 0o644)

	miniCodeSettings := filepath.Join(dir, "mini-code-settings.json")
	os.WriteFile(miniCodeSettings, []byte(`{"model": "from-minicode", "env": {"B": "2"}}`), 0o644)

	origClaude := ClaudeSettingsPath
	origMCP := MiniCodeMCPPath
	origSettings := MiniCodeSettingsPath
	origProjectMCP := ProjectMCPPath
	defer func() {
		ClaudeSettingsPath = origClaude
		MiniCodeMCPPath = origMCP
		MiniCodeSettingsPath = origSettings
		ProjectMCPPath = origProjectMCP
	}()

	ClaudeSettingsPath = claudeSettings
	MiniCodeMCPPath = globalMCP
	MiniCodeSettingsPath = miniCodeSettings
	ProjectMCPPath = projectMCP

	s, err := LoadEffectiveSettings()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Highest priority is minicode settings
	if s.Model != "from-minicode" {
		t.Fatalf("expected model 'from-minicode', got %q", s.Model)
	}

	// Env should be merged from all sources
	if s.Env["A"] != "1" || s.Env["B"] != "2" {
		t.Fatalf("expected merged env, got %v", s.Env)
	}

	// MCP servers from all sources
	if _, ok := s.McpServers["g"]; !ok {
		t.Fatal("expected global MCP server 'g'")
	}
	if _, ok := s.McpServers["p"]; !ok {
		t.Fatal("expected project MCP server 'p'")
	}
}

func TestMergeServerConfig(t *testing.T) {
	base := McpServerConfig{
		Command: "cmd",
		Args:    []string{"a"},
		Env:     map[string]string{"K": "v"},
		Headers: map[string]string{"H": "1"},
	}
	over := McpServerConfig{
		URL:     "http://example.com",
		Args:    []string{"b"},
		Env:     map[string]string{"K2": "v2"},
	}
	result := mergeServerConfig(base, over)
	if result.Command != "cmd" {
		t.Fatal("command should be preserved")
	}
	if result.URL != "http://example.com" {
		t.Fatal("URL should be set")
	}
	if len(result.Args) != 1 || result.Args[0] != "b" {
		t.Fatal("args should be overridden")
	}
	if result.Env["K"] != "v" || result.Env["K2"] != "v2" {
		t.Fatalf("env not deep-merged: %v", result.Env)
	}
	if result.Headers["H"] != "1" {
		t.Fatal("headers from base should be preserved")
	}
}
