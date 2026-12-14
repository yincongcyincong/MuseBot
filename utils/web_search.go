package utils

import (
	"context"

	"github.com/yincongcyincong/MuseBot/websearch"
)

// Compatibility aliases for callers using the original utils API.
type WebSearchResult = websearch.Result
type WebSearchResponse = websearch.Response
type WebSearchSession = websearch.Session

func WebSearch(ctx context.Context, query string) (string, error) {
	return websearch.Search(ctx, "default", websearch.Request{Query: query})
}

func ParallelWebSearch(ctx context.Context, query, sessionID string) (string, error) {
	return websearch.Search(ctx, "parallel", websearch.Request{Query: query, Session: websearch.NewSession(sessionID)})
}

func OutcrawlWebSearch(ctx context.Context, query string) (string, error) {
	return websearch.Search(ctx, "outcrawl", websearch.Request{Query: query})
}

func SpecStreamWebSearch(ctx context.Context, query string) (string, error) {
	return websearch.Search(ctx, "specstream", websearch.Request{Query: query})
}

func KeenableWebSearch(ctx context.Context, query string) (string, error) {
	return websearch.Search(ctx, "keenable", websearch.Request{Query: query})
}

func SofyaWebSearch(ctx context.Context, query string) (string, error) {
	return websearch.Search(ctx, "sofya", websearch.Request{Query: query})
}
