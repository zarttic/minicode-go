package tool

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/minicode/minicode-go/internal/permission"
)

// Context is passed to each tool execution
type Context struct {
	Cwd         string
	Permissions *permission.Manager
}

// BackgroundTaskResult holds info about a background task
type BackgroundTaskResult struct {
	TaskID    string `json:"taskId"`
	Type      string `json:"type"`
	Command   string `json:"command"`
	PID       int    `json:"pid"`
	Status    string `json:"status"`
	StartedAt int64  `json:"startedAt"`
}

// Result is returned by tool execution
type Result struct {
	Ok             bool                `json:"ok"`
	Output         string              `json:"output"`
	AwaitUser      bool                `json:"awaitUser,omitempty"`
	BackgroundTask *BackgroundTaskResult `json:"backgroundTask,omitempty"`
}

// Definition describes a tool's metadata and execution function
type Definition struct {
	Name        string
	Description string
	InputSchema map[string]interface{}
	Run         func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error)
}

// SkillSummary describes a skill available for loading.
type SkillSummary struct {
	Name        string
	Description string
}

// McpServerSummary describes a connected MCP server.
type McpServerSummary struct {
	Name          string
	Status        string
	ToolCount     int
	Error         string
	Protocol      string
	ResourceCount int
	PromptCount   int
}

// Registry holds all available tools with thread-safe access.
type Registry struct {
	mu         sync.RWMutex
	tools      map[string]Definition
	skills     []SkillSummary
	mcpServers []McpServerSummary
}

// NewRegistry creates an empty tool registry
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Definition)}
}

// Register adds a tool to the registry
func (r *Registry) Register(def Definition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[def.Name] = def
}

// Get returns a tool definition by name
func (r *Registry) Get(name string) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	def, ok := r.tools[name]
	return def, ok
}

// List returns all registered tool definitions
func (r *Registry) List() []Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	defs := make([]Definition, 0, len(r.tools))
	for _, d := range r.tools {
		defs = append(defs, d)
	}
	return defs
}

// Execute runs a tool by name with the given input
func (r *Registry) Execute(ctx context.Context, name string, input json.RawMessage, toolCtx Context) (*Result, error) {
	r.mu.RLock()
	def, ok := r.tools[name]
	r.mu.RUnlock()
	if !ok {
		return &Result{
			Ok:     false,
			Output: "unknown tool: " + name,
		}, nil
	}
	return def.Run(ctx, input, toolCtx)
}

// AddTools registers multiple definitions at once, skipping duplicates
func (r *Registry) AddTools(defs []Definition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing := make(map[string]bool)
	for name := range r.tools {
		existing[name] = true
	}
	for _, def := range defs {
		if !existing[def.Name] {
			r.tools[def.Name] = def
			existing[def.Name] = true
		}
	}
}

// GetSkills returns the current skill summaries
func (r *Registry) GetSkills() []SkillSummary {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.skills
}

// GetMcpServers returns the current MCP server summaries
func (r *Registry) GetMcpServers() []McpServerSummary {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.mcpServers
}

// SetMcpServers updates the MCP server summaries
func (r *Registry) SetMcpServers(servers []McpServerSummary) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mcpServers = servers
}
