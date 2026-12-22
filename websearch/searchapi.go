package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"net/http"
	"net/url"
	"strings"
)

const searchAPISearchURL = "https://www.searchapi.io/api/v1/search"

const searchAPINoResults = "Google didn't return any results."

const searchAPIRedirectPrefix = "https://www.google.com/goto?"

var searchAPI = httpProvider{
	name:      "SearchApi",
	bearerEnv: "SEARCHAPI_API_KEY",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		params := url.Values{"engine": {"google"}, "q": {query}}
		return http.NewRequestWithContext(ctx, http.MethodGet, searchAPISearchURL+"?"+params.Encode(), nil)
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Error          string `json:"error"`
			OrganicResults []struct {
				Title   string `json:"title"`
				Link    string `json:"link"`
				Domain  string `json:"domain"`
				Snippet string `json:"snippet"`
			} `json:"organic_results"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return nil, err
		}
		if response.Error != "" && response.Error != searchAPINoResults {
			return nil, errors.New(response.Error)
		}
		items := make([]Result, 0, len(response.OrganicResults))
		for _, item := range response.OrganicResults {
			title := item.Title
			if item.Domain != "" && strings.HasPrefix(item.Link, searchAPIRedirectPrefix) {
				if title == "" {
					title = item.Domain
				} else {
					title += " (" + item.Domain + ")"
				}
			}
			items = append(items, Result{Title: title, URL: item.Link, Snippet: item.Snippet})
		}
		return items, nil
	},
	statusError: searchAPISearchError,
}

func searchAPISearchError(_ *http.Request, status int, content []byte) error {
	var body struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(content, &body)
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("SearchApi search returned HTTP %d: check SEARCHAPI_API_KEY", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("SearchApi search returned HTTP %d: rate or usage limit reached", status)
	}
	if body.Error != "" {
		return fmt.Errorf("SearchApi search returned HTTP %d: %s", status, body.Error)
	}
	return fmt.Errorf("SearchApi search returned HTTP %d", status)
}
