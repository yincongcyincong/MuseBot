package websearch

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
)

const outcrawlSearchURL = "https://api.outcrawl.ai/v1/search"

var outcrawl = httpProvider{
	name:      "Outcrawl",
	bearerEnv: "OUTCRAWL_API_KEY",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		return postJSON(ctx, outcrawlSearchURL, map[string]any{"query": query, "limit": maxResults})
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Hits []Result `json:"hits"`
		}
		err := json.Unmarshal(data, &response)
		return response.Hits, err
	},
	statusError: outcrawlSearchError,
}

// outcrawlSearchError names the common failures (401 invalid key, 402 out of
// credits, 429 rate limited) and keeps the API's own message for the rest.
func outcrawlSearchError(_ *http.Request, status int, content []byte) error {
	var body struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(content, &body)
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("Outcrawl search returned HTTP %d: check OUTCRAWL_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("Outcrawl search returned HTTP %d: no credits left", status)
	case http.StatusTooManyRequests:
		return fmt.Errorf("Outcrawl search returned HTTP %d: rate limited", status)
	}
	if body.Message != "" {
		return fmt.Errorf("Outcrawl search returned HTTP %d: %s", status, body.Message)
	}
	return fmt.Errorf("Outcrawl search returned HTTP %d", status)
}
