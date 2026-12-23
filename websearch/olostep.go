package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const (
	olostepSearchURL       = "https://api.olostep.com/v1/searches"
	olostepSnippetMaxRunes = 1000
)

var olostep = httpProvider{
	name:      "Olostep",
	bearerEnv: "OLOSTEP_API_KEY",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		return postJSON(ctx, olostepSearchURL, map[string]any{"query": query, "limit": maxResults})
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Result struct {
				Links []struct {
					URL         string `json:"url"`
					Title       string `json:"title"`
					Description string `json:"description"`
				} `json:"links"`
			} `json:"result"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return nil, err
		}
		items := make([]Result, 0, len(response.Result.Links))
		for _, link := range response.Result.Links {
			snippet := strings.TrimSpace(link.Description)
			if runes := []rune(snippet); len(runes) > olostepSnippetMaxRunes {
				snippet = string(runes[:olostepSnippetMaxRunes])
			}
			items = append(items, Result{Title: strings.TrimSpace(link.Title), URL: link.URL, Snippet: snippet})
		}
		return items, nil
	},
	statusError: olostepSearchError,
}

func olostepSearchError(_ *http.Request, status int, content []byte) error {
	var body struct {
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal(content, &body)
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("Olostep search returned HTTP %d: check OLOSTEP_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("Olostep search returned HTTP %d: no credits left", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("Olostep search returned HTTP %d: rate limited", status)
	}
	if body.Detail != "" {
		return fmt.Errorf("Olostep search returned HTTP %d: %s", status, body.Detail)
	}
	return fmt.Errorf("Olostep search returned HTTP %d", status)
}
