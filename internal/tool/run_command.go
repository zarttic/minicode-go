package tool

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

func RunCommandTool() Definition {
	return Definition{
		Name:        "run_command",
		Description: "Execute a shell command and return its output. Use yieldMs to wait for long-running commands.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"command": map[string]interface{}{"type": "string", "description": "Shell command to execute"},
				"workdir": map[string]interface{}{"type": "string", "description": "Working directory (defaults to cwd)"},
				"yieldMs": map[string]interface{}{"type": "integer", "description": "Milliseconds to wait before backgrounding (default 10000)"},
			},
			"required": []string{"command"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Command string `json:"command"`
				Workdir string `json:"workdir"`
				YieldMs int    `json:"yieldMs"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			workdir := params.Workdir
			if workdir == "" {
				workdir = toolCtx.Cwd
			}
			yieldMs := params.YieldMs
			if yieldMs <= 0 {
				yieldMs = 10000
			}
			cmd := exec.CommandContext(ctx, "sh", "-c", params.Command)
			cmd.Dir = workdir
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			done := make(chan error, 1)
			go func() { done <- cmd.Run() }()
			select {
			case err := <-done:
				output := stdout.String()
				if stderr.String() != "" {
					output += "\nSTDERR:\n" + stderr.String()
				}
				if err != nil {
					return &Result{Ok: false, Output: fmt.Sprintf("Command failed: %v\n%s", err, output)}, nil
				}
				return &Result{Ok: true, Output: output}, nil
			case <-time.After(time.Duration(yieldMs) * time.Millisecond):
				pid := 0
				if cmd.Process != nil {
					pid = cmd.Process.Pid
				}
				go func() { <-done }()
				return &Result{
					Ok:     true,
					Output: fmt.Sprintf("Command still running (PID %d). Output so far:\n%s", pid, stdout.String()),
					BackgroundTask: &BackgroundTaskResult{
						TaskID:    fmt.Sprintf("bg-%d", pid),
						Type:      "local_bash",
						Command:   params.Command,
						PID:       pid,
						Status:    "running",
						StartedAt: time.Now().UnixMilli(),
					},
				}, nil
			}
		},
	}
}
