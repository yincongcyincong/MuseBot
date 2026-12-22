// Package websearch implements the built-in web_search task tool.
package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxQueryRunes = 256
	maxResults    = 8
	maxBytes      = 512 * 1024
	timeout       = 45 * time.Second
)

type Request struct {
	Query   string
	Session *Session
}

type Result struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet,omitempty"`
}

type Response struct {
	Query   string   `json:"query"`
	Results []Result `json:"results"`
}

type provider func(context.Context, Request) ([]Result, error)

var providers = map[string]provider{
	"default":    defaultSearch,
	"parallel":   parallelSearch,
	"outcrawl":   outcrawl.search,
	"specstream": specstream.search,
	"keenable":   keenable.search,
	"sofya":      sofya.search,
	"searchapi":  searchAPI.search,
	"tinyfish":   tinyFish.search,
	"webrouter":  webRouterSearch,
}

// Providers returns the available search backends for configuration help.
func Providers() []string { return slices.Sorted(maps.Keys(providers)) }

// Search returns the JSON payload consumed by the task agent.
func Search(ctx context.Context, name string, req Request) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "":
		name = "default"
	case "disabled":
		return "", errors.New("web search is disabled")
	}
	run, ok := providers[name]
	if !ok {
		return "", errors.New("unknown web search provider")
	}
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		return "", errors.New("query is required")
	}
	if utf8.RuneCountInString(req.Query) > maxQueryRunes {
		return "", fmt.Errorf("query exceeds %d characters", maxQueryRunes)
	}
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	results, err := run(ctx, req)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(Response{Query: req.Query, Results: results})
	return string(data), err
}

func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, timeout)
}

// normalize filters each backend's results before deciding whether to fall back.
func normalize(items []Result) []Result {
	results := make([]Result, 0, maxResults)
	seen := make(map[string]bool)
	for _, item := range items {
		parsed, err := url.Parse(item.URL)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || seen[item.URL] {
			continue
		}
		seen[item.URL] = true
		if item.Title == "" {
			item.Title = item.URL
		}
		results = append(results, item)
		if len(results) == maxResults {
			break
		}
	}
	return results
}

func apiResults(name string, items []Result) ([]Result, error) {
	results := normalize(items)
	if len(results) == 0 {
		return nil, fmt.Errorf("%s web search returned no usable results", name)
	}
	return results, nil
}
