package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func WebFetchTool() Definition {
	return Definition{
		Name:        "web_fetch",
		Description: "Fetch the content of a URL and return it as text.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"url":     map[string]interface{}{"type": "string", "description": "URL to fetch"},
				"extract": map[string]interface{}{"type": "string", "description": "Extraction mode: 'text' (default) or 'raw'"},
				"maxChars": map[string]interface{}{"type": "integer", "description": "Maximum characters to return (default 10000)"},
			},
			"required": []string{"url"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				URL      string `json:"url"`
				Extract  string `json:"extract"`
				MaxChars int    `json:"maxChars"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			if params.Extract == "" {
				params.Extract = "text"
			}
			if params.MaxChars <= 0 {
				params.MaxChars = 10000
			}
			client := &http.Client{Timeout: 15 * time.Second}
			req, err := http.NewRequestWithContext(ctx, "GET", params.URL, nil)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error creating request: %v", err)}, nil
			}
			req.Header.Set("User-Agent", "MiniCode-Go/1.0")
			resp, err := client.Do(req)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error fetching URL: %v", err)}, nil
			}
			defer resp.Body.Close()
			if resp.StatusCode >= 400 {
				return &Result{Ok: false, Output: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status)}, nil
			}
			body, err := io.ReadAll(io.LimitReader(resp.Body, int64(params.MaxChars+1)))
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error reading response: %v", err)}, nil
			}
			content := string(body)
			truncated := false
			if len(content) > params.MaxChars {
				content = content[:params.MaxChars]
				truncated = true
			}
			if params.Extract == "text" {
				// Strip HTML tags for text mode
				content = stripHTML(content)
			}
			output := fmt.Sprintf("URL: %s\nStatus: %d\n\n%s", params.URL, resp.StatusCode, content)
			if truncated {
				output += fmt.Sprintf("\n\n[Content truncated at %d characters]", params.MaxChars)
			}
			return &Result{Ok: true, Output: output}, nil
		},
	}
}

// stripHTML removes simple HTML tags from text
func stripHTML(input string) string {
	var result strings.Builder
	inTag := false
	for _, r := range input {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}
	return result.String()
}
