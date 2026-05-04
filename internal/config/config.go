// Package config provides configuration management for MiniCode.
// It handles loading, merging, and saving settings from multiple sources
// including Claude settings, project MCP config, global MCP config,
// and MiniCode-specific settings.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// MiniCodeSettings represents the user-configurable settings for MiniCode.
type MiniCodeSettings struct {
	Env             map[string]string      `json:"env,omitempty"`
	Model           string                 `json:"model,omitempty"`
	MaxOutputTokens int                    `json:"maxOutputTokens,omitempty"`
	McpServers      map[string]McpServerConfig `json:"mcpServers,omitempty"`
}

// McpServerConfig defines the configuration for a single MCP server.
type McpServerConfig struct {
	Command  string            `json:"command,omitempty"`
	Args     []string          `json:"args,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
	URL      string            `json:"url,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Cwd      string            `json:"cwd,omitempty"`
	Enabled  *bool             `json:"enabled,omitempty"`
	Protocol string            `json:"protocol,omitempty"`
}

// RuntimeConfig is the resolved runtime configuration used by the agent.
type RuntimeConfig struct {
	Model           string
	BaseURL         string
	AuthToken       string
	APIKey          string
	MaxOutputTokens int
	McpServers      map[string]McpServerConfig
	SourceSummary   string
}

const (
	defaultBaseURL = "https://api.anthropic.com"
)

// directory paths

func getMiniCodeDir() string {
	if home := os.Getenv("MINI_CODE_HOME"); home != "" {
		return home
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".mini-code")
}

// MiniCodeSettingsPath returns the path to the MiniCode settings file.
var MiniCodeSettingsPath = filepath.Join(getMiniCodeDir(), "settings.json")

// MiniCodeMCPPath returns the path to the global MCP config file.
var MiniCodeMCPPath = filepath.Join(getMiniCodeDir(), "mcp.json")

// MiniCodeHistoryPath returns the path to the history file.
var MiniCodeHistoryPath = filepath.Join(getMiniCodeDir(), "history.jsonl")

// MiniCodePermissionsPath returns the path to the permissions file.
var MiniCodePermissionsPath = filepath.Join(getMiniCodeDir(), "permissions.json")

// MiniCodeProjectsDir returns the path to the projects directory.
var MiniCodeProjectsDir = filepath.Join(getMiniCodeDir(), "projects")

// ClaudeSettingsPath returns the path to the Claude settings file.
var ClaudeSettingsPath string

// ProjectMCPPath returns the path to the project-level MCP config file.
var ProjectMCPPath = filepath.Join(".mcp.json")

func init() {
	home, _ := os.UserHomeDir()
	ClaudeSettingsPath = filepath.Join(home, ".claude", "settings.json")
}

// resolveProjectMCPPath returns the absolute path to the project MCP config.
func resolveProjectMCPPath() string {
	if filepath.IsAbs(ProjectMCPPath) {
		return ProjectMCPPath
	}
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, ProjectMCPPath)
}

// --- file readers ---

// readSettingsFile reads a JSON file and unmarshals it into MiniCodeSettings.
// If the file does not exist, it returns an empty settings object.
func readSettingsFile(path string) (MiniCodeSettings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return MiniCodeSettings{}, nil
		}
		return MiniCodeSettings{}, fmt.Errorf("reading settings file %s: %w", path, err)
	}
	var s MiniCodeSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return MiniCodeSettings{}, fmt.Errorf("parsing settings file %s: %w", path, err)
	}
	return s, nil
}

// readMCPConfigFile reads an MCP config file (which has a top-level "mcpServers" key)
// and returns the map of server configs.
func readMCPConfigFile(path string) (map[string]McpServerConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading MCP config file %s: %w", path, err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing MCP config file %s: %w", path, err)
	}

	rawServers, ok := raw["mcpServers"]
	if !ok || rawServers == nil {
		return nil, nil
	}

	var servers map[string]McpServerConfig
	if err := json.Unmarshal(rawServers, &servers); err != nil {
		return nil, fmt.Errorf("parsing mcpServers in %s: %w", path, err)
	}
	return servers, nil
}

// --- merge ---

// mergeSettings merges override into base with proper deep-merge for nested maps.
func mergeSettings(base, override MiniCodeSettings) MiniCodeSettings {
	merged := MiniCodeSettings{}

	// Start with base scalar fields
	merged.Model = base.Model
	merged.MaxOutputTokens = base.MaxOutputTokens

	// Merge env maps
	if len(base.Env) > 0 || len(override.Env) > 0 {
		merged.Env = make(map[string]string)
		for k, v := range base.Env {
			merged.Env[k] = v
		}
		for k, v := range override.Env {
			merged.Env[k] = v
		}
	}

	// Override scalar fields if present
	if override.Model != "" {
		merged.Model = override.Model
	}
	if override.MaxOutputTokens != 0 {
		merged.MaxOutputTokens = override.MaxOutputTokens
	}

	// Deep-merge MCP servers
	merged.McpServers = make(map[string]McpServerConfig)
	for name, srv := range base.McpServers {
		merged.McpServers[name] = srv
	}
	for name, overrideSrv := range override.McpServers {
		existing, exists := merged.McpServers[name]
		if !exists {
			merged.McpServers[name] = overrideSrv
			continue
		}
		merged.McpServers[name] = mergeServerConfig(existing, overrideSrv)
	}

	return merged
}

// mergeServerConfig merges two McpServerConfig values, with override taking precedence.
func mergeServerConfig(base, override McpServerConfig) McpServerConfig {
	result := base

	if override.Command != "" {
		result.Command = override.Command
	}
	if len(override.Args) > 0 {
		result.Args = append([]string{}, override.Args...)
	}
	if override.URL != "" {
		result.URL = override.URL
	}
	if override.Cwd != "" {
		result.Cwd = override.Cwd
	}
	if override.Enabled != nil {
		result.Enabled = override.Enabled
	}
	if override.Protocol != "" {
		result.Protocol = override.Protocol
	}

	// Merge env and headers maps
	if len(override.Env) > 0 {
		result.Env = mergeStringMap(base.Env, override.Env)
	}
	if len(override.Headers) > 0 {
		result.Headers = mergeStringMap(base.Headers, override.Headers)
	}

	return result
}

func mergeStringMap(base, override map[string]string) map[string]string {
	out := make(map[string]string)
	for k, v := range base {
		out[k] = v
	}
	for k, v := range override {
		out[k] = v
	}
	return out
}

// --- public API ---

// LoadEffectiveSettings loads and merges settings from all sources in priority order:
// 1. ~/.claude/settings.json
// 2. ~/.mini-code/mcp.json (global MCP)
// 3. ./.mcp.json (project MCP)
// 4. ~/.mini-code/settings.json
func LoadEffectiveSettings() (*MiniCodeSettings, error) {
	claudeSettings, err := readSettingsFile(ClaudeSettingsPath)
	if err != nil {
		return nil, err
	}

	globalMCP, err := readMCPConfigFile(MiniCodeMCPPath)
	if err != nil {
		return nil, err
	}

	projectMCP, err := readMCPConfigFile(resolveProjectMCPPath())
	if err != nil {
		return nil, err
	}

	miniCodeSettings, err := readSettingsFile(MiniCodeSettingsPath)
	if err != nil {
		return nil, err
	}

	merged := mergeSettings(claudeSettings, MiniCodeSettings{McpServers: globalMCP})
	merged = mergeSettings(merged, MiniCodeSettings{McpServers: projectMCP})
	merged = mergeSettings(merged, miniCodeSettings)

	return &merged, nil
}

// SaveMiniCodeSettings merges updates with the existing ~/.mini-code/settings.json
// and writes the result.
func SaveMiniCodeSettings(updates *MiniCodeSettings) error {
	existing, err := readSettingsFile(MiniCodeSettingsPath)
	if err != nil {
		return err
	}
	merged := mergeSettings(existing, *updates)

	dir := filepath.Dir(MiniCodeSettingsPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling settings: %w", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(MiniCodeSettingsPath, data, 0o644); err != nil {
		return fmt.Errorf("writing settings file: %w", err)
	}
	return nil
}

// LoadRuntimeConfig builds a RuntimeConfig from effective settings and environment variables.
func LoadRuntimeConfig() (*RuntimeConfig, error) {
	settings, err := LoadEffectiveSettings()
	if err != nil {
		return nil, err
	}

	// Build effective env: process env takes priority, then settings.Env as fallback
	getenv := func(key string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		if settings.Env != nil {
			return settings.Env[key]
		}
		return ""
	}

	// Model
	model := getenv("MINI_CODE_MODEL")
	if model == "" {
		model = settings.Model
	}

	// BaseURL
	baseURL := getenv("ANTHROPIC_BASE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	// Auth
	authToken := getenv("ANTHROPIC_AUTH_TOKEN")
	apiKey := getenv("ANTHROPIC_API_KEY")

	// MaxOutputTokens
	maxTokens := 0
	if raw := os.Getenv("MINI_CODE_MAX_OUTPUT_TOKENS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			maxTokens = n
		}
	}
	if maxTokens == 0 && settings.MaxOutputTokens > 0 {
		maxTokens = settings.MaxOutputTokens
	}

	if model == "" {
		return nil, fmt.Errorf("no model configured. Set ~/.mini-code/settings.json or env ANTHROPIC_MODEL")
	}
	if authToken == "" && apiKey == "" {
		return nil, fmt.Errorf("no auth configured. Set ANTHROPIC_AUTH_TOKEN or ANTHROPIC_API_KEY")
	}

	mcpServers := settings.McpServers
	if mcpServers == nil {
		mcpServers = make(map[string]McpServerConfig)
	}

	return &RuntimeConfig{
		Model:           model,
		BaseURL:         baseURL,
		AuthToken:       authToken,
		APIKey:          apiKey,
		MaxOutputTokens: maxTokens,
		McpServers:      mcpServers,
		SourceSummary:   fmt.Sprintf("config: %s > %s > process.env", MiniCodeSettingsPath, ClaudeSettingsPath),
	}, nil
}
