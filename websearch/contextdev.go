package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const contextDevSearchURL = "https://api.context.dev/v1/search"

func contextDevSearch(ctx context.Context, input Request) ([]Result, error) {
	key := strings.TrimSpace(os.Getenv("CONTEXT_DEV_API_KEY"))
	if key == "" {
		return nil, errors.New("CONTEXT_DEV_API_KEY is not set")
	}
	if strings.ContainsFunc(key, func(r rune) bool { return r <= ' ' || r >= 0x7f }) {
		return nil, errors.New("CONTEXT_DEV_API_KEY contains invalid characters")
	}

	req, err := postJSON(ctx, contextDevSearchURL, map[string]any{"query": input.Query, "limit": maxResults})
	if err != nil {
		return nil, err
	}
	req.GetBody = nil
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "MuseBot/ContextDevSearch")

	client := http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("Context.dev search request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, contextDevSearchError(resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("Context.dev search response could not be read")
	}
	if len(body) > maxBytes {
		return nil, fmt.Errorf("Context.dev search response exceeds %d bytes", maxBytes)
	}
	var response struct {
		Results []struct {
			URL         string `json:"url"`
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &response); err != nil || response.Results == nil {
		return nil, errors.New("invalid Context.dev search response")
	}
	items := make([]Result, 0, len(response.Results))
	for _, item := range response.Results {
		link, err := url.Parse(item.URL)
		if err != nil || link.Hostname() == "" || link.User != nil {
			continue
		}
		items = append(items, Result{Title: item.Title, URL: item.URL, Snippet: item.Description})
	}
	return apiResults("Context.dev", items)
}

func contextDevSearchError(status int) error {
	switch status {
	case http.StatusUnauthorized:
		return errors.New("Context.dev search returned HTTP 401: check CONTEXT_DEV_API_KEY")
	case http.StatusPaymentRequired:
		return errors.New("Context.dev search returned HTTP 402: insufficient search credits")
	case http.StatusTooManyRequests:
		return errors.New("Context.dev search returned HTTP 429: rate limited")
	default:
		return fmt.Errorf("Context.dev search returned HTTP %d", status)
	}
}
