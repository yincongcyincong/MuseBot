package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

const contextDevSearchURL = "https://api.context.dev/v1/search"

var contextDev = httpProvider{
	name:      "Context.dev",
	bearerEnv: "CONTEXT_DEV_API_KEY",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		return postJSON(ctx, contextDevSearchURL, map[string]any{"query": query, "limit": maxResults})
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Results []struct {
				URL         string `json:"url"`
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"results"`
		}
		if err := json.Unmarshal(data, &response); err != nil || response.Results == nil {
			return nil, errors.New("invalid response")
		}
		items := make([]Result, 0, len(response.Results))
		for _, item := range response.Results {
			if link, err := url.Parse(item.URL); err != nil || link.User != nil {
				continue
			}
			items = append(items, Result{Title: item.Title, URL: item.URL, Snippet: item.Description})
		}
		return items, nil
	},
	statusError: contextDevSearchError,
}

func contextDevSearchError(_ *http.Request, status int, _ []byte) error {
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("Context.dev search returned HTTP %d: check CONTEXT_DEV_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("Context.dev search returned HTTP %d: insufficient search credits", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("Context.dev search returned HTTP %d: rate limited", status)
	}
	return fmt.Errorf("Context.dev search returned HTTP %d", status)
}
