package utils

import (
	"context"

	"github.com/yincongcyincong/MuseBot/websearch"
)

func WebRouterWebSearch(ctx context.Context, query string) (string, error) {
	return websearch.Search(ctx, "webrouter", websearch.Request{Query: query})
}
