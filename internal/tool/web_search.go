package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func WebSearchTool() Definition {
	return Definition{
		Name:        "web_search",
		Description: "Search the web for information. Returns titles, URLs, and snippets for fast research.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query":      map[string]interface{}{"type": "string", "description": "Search query string"},
				"maxResults": map[string]interface{}{"type": "integer", "description": "Maximum number of results (default 5, max 10)"},
			},
			"required": []string{"query"},
		},
		Run: func(ctx context.Context, input json.RawMessage, toolCtx Context) (*Result, error) {
			var params struct {
				Query      string `json:"query"`
				MaxResults int    `json:"maxResults"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return &Result{Ok: false, Output: err.Error()}, nil
			}
			maxResults := params.MaxResults
			if maxResults <= 0 {
				maxResults = 5
			}
			if maxResults > 10 {
				maxResults = 10
			}

			// Use DuckDuckGo HTML search as a simple default
			searchURL := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(params.Query)
			client := &http.Client{Timeout: 15 * time.Second}
			req, err := http.NewRequestWithContext(ctx, "POST", searchURL, strings.NewReader(""))
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error creating search request: %v", err)}, nil
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

			resp, err := client.Do(req)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error searching: %v", err)}, nil
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return &Result{Ok: false, Output: fmt.Sprintf("Error reading search response: %v", err)}, nil
			}
			html := string(body)

			// Simple extraction of result titles and snippets
			type searchResult struct {
				Title string
				URL   string
				Snippet string
			}
			var results []searchResult

			// Extract links from result blocks
			resultBlockStart := `<a rel="nofollow" class="result__a" href="`
			for i := 0; i < maxResults; i++ {
				idx := strings.Index(html, resultBlockStart)
				if idx == -1 {
					break
				}
				html = html[idx+len(resultBlockStart):]
				// Extract URL
				urlEnd := strings.Index(html, `"`)
				if urlEnd == -1 {
					break
				}
				resultURL := html[:urlEnd]
				html = html[urlEnd:]
				// Extract title (between > and <)
				titleStart := strings.Index(html, ">")
				if titleStart == -1 {
					break
				}
				titleEnd := strings.Index(html[titleStart:], "</a>")
				if titleEnd == -1 {
					break
				}
				title := html[titleStart+1 : titleStart+titleEnd]
				title = stripHTML(title)

				// Extract snippet
				snippet := ""
				snippetIdx := strings.Index(html, `class="result__snippet"`)
				if snippetIdx != -1 {
					snippetStart := strings.Index(html[snippetIdx:], ">")
					if snippetStart != -1 {
						snippetEnd := strings.Index(html[snippetIdx+snippetStart:], "<")
						if snippetEnd != -1 {
							snippet = stripHTML(html[snippetIdx+snippetStart+1 : snippetIdx+snippetStart+snippetEnd])
						}
					}
				}

				if title != "" {
					results = append(results, searchResult{Title: title, URL: resultURL, Snippet: snippet})
				}
			}

			if len(results) == 0 {
				return &Result{Ok: true, Output: fmt.Sprintf("No search results found for: %s", params.Query)}, nil
			}

			var lines []string
			for i, r := range results {
				lines = append(lines, fmt.Sprintf("%d. %s", i+1, r.Title))
				lines = append(lines, fmt.Sprintf("   URL: %s", r.URL))
				if r.Snippet != "" {
					lines = append(lines, fmt.Sprintf("   %s", r.Snippet))
				}
				lines = append(lines, "")
			}
			return &Result{Ok: true, Output: strings.Join(lines, "\n")}, nil
		},
	}
}
