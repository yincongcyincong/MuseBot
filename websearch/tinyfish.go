package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// TinyFish Search API: https://docs.tinyfish.ai/tinysearch/api/search
const (
	tinyFishSearchURL  = "https://api.search.tinyfish.ai"
	tinyFishClientName = "musebot"
)

var tinyFish = httpProvider{
	name: "TinyFish",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		// TinyFish takes X-API-Key, so bearerEnv stays empty.
		apiKey := strings.TrimSpace(os.Getenv("TINYFISH_API_KEY"))
		if apiKey == "" {
			return nil, fmt.Errorf("TINYFISH_API_KEY is not set")
		}
		// The API has no result-count parameter; normalize keeps the first maxResults.
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, tinyFishSearchURL+"?"+url.Values{"query": {query}}.Encode(), nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("X-API-Key", apiKey)
		request.Header.Set("X-TF-Client-Name", tinyFishClientName)
		return request, nil
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Results []Result `json:"results"`
		}
		err := json.Unmarshal(data, &response)
		return response.Results, err
	},
	statusError: tinyFishSearchError,
}

// tinyFishSearchError names the common failures and leaves the response body out.
func tinyFishSearchError(_ *http.Request, status int, _ []byte) error {
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("TinyFish search returned HTTP %d: check TINYFISH_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("TinyFish search returned HTTP %d: no credits left", status)
	case http.StatusForbidden:
		return fmt.Errorf("TinyFish search returned HTTP %d: search refused by the upstream service", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("TinyFish search returned HTTP %d: rate limited", status)
	}
	return fmt.Errorf("TinyFish search returned HTTP %d", status)
}
