package utils

import (
	"context"

	"github.com/yincongcyincong/MuseBot/websearch"
)

type WebReadResponse = websearch.WebReadResponse

func WebRouterReadPage(ctx context.Context, pageURL string) (string, error) {
	return websearch.WebRouterReadPage(ctx, pageURL)
}
