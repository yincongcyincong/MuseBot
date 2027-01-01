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
	"serpapi":    serpAPI.search,
	"tinyfish":   tinyFish.search,
	"contextdev": contextDev.search,
	"olostep":    olostep.search,
	"webrouter":  webRouterSearch,
}

func Providers() []string { return slices.Sorted(maps.Keys(providers)) }

func Search(ctx context.Context, name string, req Request) (string, error) {
	names, err := ParseProviders(name)
	if err != nil {
		return "", err
	}
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		return "", errors.New("query is required")
	}
	if utf8.RuneCountInString(req.Query) > maxQueryRunes {
		return "", fmt.Errorf("query exceeds %d characters", maxQueryRunes)
	}
	var failures []error
	for _, provider := range names {
		results, err := searchOne(ctx, provider, req)
		if err == nil {
			data, err := json.Marshal(Response{Query: req.Query, Results: results})
			return string(data), err
		}
		if ctx != nil && ctx.Err() != nil {
			return "", ctx.Err()
		}
		if len(names) == 1 {
			return "", err
		}
		failures = append(failures, fmt.Errorf("%s: %w", provider, err))
	}
	return "", fmt.Errorf("all web search providers failed: %w", errors.Join(failures...))
}

func ParseProviders(value string) ([]string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "":
		return []string{"default"}, nil
	case "disabled":
		return nil, errors.New("web search is disabled")
	}
	names := make([]string, 0, 4)
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if name == "" || slices.Contains(names, name) {
			continue
		}
		if _, ok := providers[name]; !ok {
			return nil, fmt.Errorf("unknown web search provider %q", name)
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return []string{"default"}, nil
	}
	return names, nil
}

func searchOne(ctx context.Context, name string, req Request) ([]Result, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	return providers[name](ctx, req)
}

func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, timeout)
}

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
