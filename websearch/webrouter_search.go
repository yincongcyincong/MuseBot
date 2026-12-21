package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const webRouterSnippetMaxRunes = 1000

// The CLI gets only keyless backends and a zero cost budget.
func webRouterSearch(ctx context.Context, req Request) ([]Result, error) {
	data, err := runWebRouter(ctx, "search", req.Query, maxBytes,
		"-n", strconv.Itoa(maxResults), "--max-cost", "0", "--no-data-apis")
	if err != nil {
		return nil, err
	}
	return parseWebRouterSearch(data)
}

func parseWebRouterSearch(content []byte) ([]Result, error) {
	var response struct {
		Results []struct {
			URL         string `json:"url"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Content     string `json:"content"`
		} `json:"results"`
	}
	if err := json.Unmarshal(content, &response); err != nil {
		return nil, fmt.Errorf("decode WebRouter search results: %w", err)
	}
	items := make([]Result, 0, len(response.Results))
	for _, item := range response.Results {
		snippet := strings.TrimSpace(item.Description)
		if snippet == "" {
			snippet = strings.TrimSpace(item.Content)
		}
		if runes := []rune(snippet); len(runes) > webRouterSnippetMaxRunes {
			snippet = string(runes[:webRouterSnippetMaxRunes])
		}
		items = append(items, Result{Title: strings.TrimSpace(item.Title), URL: item.URL, Snippet: snippet})
	}
	return apiResults("WebRouter", items)
}
