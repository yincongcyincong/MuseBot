package websearch

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
	"os"
	"strings"
)

// Keenable Search API: https://docs.keenable.ai/api-reference/search
const (
	keenableSearchURL       = "https://api.keenable.ai/v1/search"
	keenablePublicSearchURL = "https://api.keenable.ai/v1/search/public"
	keenableAppTitle        = "MuseBot"
	keenableSnippetMaxChars = 1000
)

var keenable = httpProvider{
	name: "Keenable",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		apiKey := strings.TrimSpace(os.Getenv("KEENABLE_API_KEY"))
		endpoint := keenablePublicSearchURL
		if apiKey != "" {
			endpoint = keenableSearchURL
		}
		request, err := postJSON(ctx, endpoint, map[string]any{"query": query, "max_results": maxResults, "snippet_max_length": keenableSnippetMaxChars})
		if err != nil {
			return nil, err
		}
		if apiKey != "" {
			request.Header.Set("X-API-Key", apiKey)
		} else {
			request.Header.Set("X-Keenable-Title", keenableAppTitle)
		}
		return request, nil
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Results []Result `json:"results"`
		}
		err := json.Unmarshal(data, &response)
		return response.Results, err
	},
	statusError: keenableSearchError,
}

// keenableSearchError names the documented failures (https://docs.keenable.ai/errors)
// and keeps the API's own message for the rest.
func keenableSearchError(req *http.Request, status int, content []byte) error {
	var body struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(content, &body)
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("Keenable search returned HTTP %d: check KEENABLE_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("Keenable search returned HTTP %d: no credits left", status)
	case http.StatusTooManyRequests:
		if req.Header.Get("X-API-Key") == "" {
			return fmt.Errorf("Keenable search returned HTTP %d: keyless rate limit reached; set KEENABLE_API_KEY for higher limits", status)
		}
		return fmt.Errorf("Keenable search returned HTTP %d: rate limited", status)
	}
	if body.Message != "" {
		return fmt.Errorf("Keenable search returned HTTP %d: %s", status, body.Message)
	}
	return fmt.Errorf("Keenable search returned HTTP %d", status)
}
