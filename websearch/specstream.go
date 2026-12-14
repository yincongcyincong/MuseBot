package websearch

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
	"net/url"
	"strconv"
)

const specstreamSearchURL = "https://api.specstream.ai/v1/web-search"

var specstream = httpProvider{
	name:      "SpecStream",
	bearerEnv: "SPECSTREAM_API_KEY",
	build: func(ctx context.Context, query string) (*http.Request, error) {
		params := url.Values{"q": {query}, "num": {strconv.Itoa(maxResults)}}
		return http.NewRequestWithContext(ctx, http.MethodGet, specstreamSearchURL+"?"+params.Encode(), nil)
	},
	decode: func(data []byte) ([]Result, error) {
		var response struct {
			Data struct {
				Sources []Result `json:"sources"`
			} `json:"data"`
		}
		err := json.Unmarshal(data, &response)
		return response.Data.Sources, err
	},
	statusError: specstreamSearchError,
}

// specstreamSearchError names the common failures (401 invalid key, 402 no
// balance left, 403 over the key's spending limit, 503 busy or rate limited)
// and keeps the API's own message for the rest.
func specstreamSearchError(_ *http.Request, status int, content []byte) error {
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(content, &body)
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("SpecStream search returned HTTP %d: check SPECSTREAM_API_KEY", status)
	case http.StatusPaymentRequired:
		return fmt.Errorf("SpecStream search returned HTTP %d: no balance left", status)
	case http.StatusForbidden:
		return fmt.Errorf("SpecStream search returned HTTP %d: over the key's spending limit", status)
	case http.StatusServiceUnavailable:
		return fmt.Errorf("SpecStream search returned HTTP %d: busy or rate limited, try again later", status)
	}
	if body.Error.Message != "" {
		return fmt.Errorf("SpecStream search returned HTTP %d: %s", status, body.Error.Message)
	}
	return fmt.Errorf("SpecStream search returned HTTP %d", status)
}
