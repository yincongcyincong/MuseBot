package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

var serpAPI = httpProvider{
	name:      "SerpApi",
	secretURL: true,
	build: func(ctx context.Context, query string) (*http.Request, error) {
		key := strings.TrimSpace(os.Getenv("SERPAPI_API_KEY"))
		if key == "" {
			return nil, errors.New("SERPAPI_API_KEY is not set")
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://serpapi.com/search.json", nil)
		if err != nil {
			return nil, err
		}
		req.URL.RawQuery = url.Values{"engine": {"google_light"}, "q": {query}, "api_key": {key}}.Encode()
		return req, nil
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Error          string `json:"error"`
			OrganicResults []struct {
				Title   string `json:"title"`
				Link    string `json:"link"`
				Snippet string `json:"snippet"`
			} `json:"organic_results"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return nil, errors.New("invalid SerpApi response")
		}
		if response.Error != "" {
			if strings.Contains(response.Error, "hasn't returned any results") {
				return nil, nil
			}
			return nil, errors.New("upstream reported a search error")
		}
		items := make([]Result, 0, len(response.OrganicResults))
		for _, item := range response.OrganicResults {
			items = append(items, Result{Title: item.Title, URL: item.Link, Snippet: item.Snippet})
		}
		return items, nil
	},
	statusError: serpAPISearchError,
}

func serpAPISearchError(_ *http.Request, status int, _ []byte) error {
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("SerpApi search returned HTTP %d: check SERPAPI_API_KEY", status)
	case http.StatusForbidden:
		return fmt.Errorf("SerpApi search returned HTTP %d: account not allowed to search", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("SerpApi search returned HTTP %d: rate or usage limit reached", status)
	}
	return fmt.Errorf("SerpApi search returned HTTP %d", status)
}
