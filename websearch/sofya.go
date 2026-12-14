package websearch

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
)

const sofyaSearchURL = "https://sofya.co/v1/search"

var sofya = httpProvider{
	name:      "Sofya",
	bearerEnv: "SOFYA_API_KEY",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		return postJSON(ctx, sofyaSearchURL, map[string]any{"query": query, "max_results": maxResults, "search_depth": "snippets"})
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Results []struct {
				URL         string `json:"url"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Content     string `json:"content"`
			} `json:"results"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return nil, err
		}
		items := make([]Result, 0, len(response.Results))
		for _, item := range response.Results {
			snippet := item.Description
			if snippet == "" {
				snippet = item.Content
			}
			items = append(items, Result{Title: item.Title, URL: item.URL, Snippet: snippet})
		}
		return items, nil
	},
	statusError: sofyaSearchError,
}

// sofyaSearchError names the common failures (401 invalid key, 402 out of
// credits or over the key's limit, 429 rate limited) and keeps the API's own
// message for the rest. Sofya does not charge for a failed request.
func sofyaSearchError(_ *http.Request, status int, content []byte) error {
	var body struct {
		Detail interface{} `json:"detail"`
	}
	_ = json.Unmarshal(content, &body)
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("Sofya search returned HTTP %d: check SOFYA_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("Sofya search returned HTTP %d: no credits left, or the key reached its limit", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("Sofya search returned HTTP %d: rate limited", status)
	}
	if detail, ok := body.Detail.(string); ok && detail != "" {
		return fmt.Errorf("Sofya search returned HTTP %d: %s", status, detail)
	}
	return fmt.Errorf("Sofya search returned HTTP %d", status)
}
