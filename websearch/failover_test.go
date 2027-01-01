package websearch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func stubProviders(t *testing.T, stubs map[string]provider) *[]string {
	t.Helper()
	calls := new([]string)
	for name, stub := range stubs {
		original, existed := providers[name]
		providers[name] = func(ctx context.Context, req Request) ([]Result, error) {
			*calls = append(*calls, name)
			return stub(ctx, req)
		}
		t.Cleanup(func() {
			if existed {
				providers[name] = original
			} else {
				delete(providers, name)
			}
		})
	}
	return calls
}

func failing(message string) provider {
	return func(context.Context, Request) ([]Result, error) { return nil, errors.New(message) }
}

func succeeding(url string) provider {
	return func(context.Context, Request) ([]Result, error) {
		return []Result{{Title: "ok", URL: url}}, nil
	}
}

func TestSearchFailsOverInOrder(t *testing.T) {
	calls := stubProviders(t, map[string]provider{
		"tinyfish": failing("TinyFish search returned HTTP 429: rate limited"),
		"olostep":  succeeding("https://example.org/olostep"),
		"default":  succeeding("https://example.org/default"),
	})
	output, err := Search(t.Context(), " TinyFish, olostep ,default", Request{Query: "go"})
	require.NoError(t, err)
	require.Contains(t, output, "https://example.org/olostep")
	require.Equal(t, []string{"tinyfish", "olostep"}, *calls)
}

func TestSearchFallsBackWhenSerpAPIHasNoResults(t *testing.T) {
	t.Setenv("SERPAPI_API_KEY", "local-test")
	useSearchTransport(t, func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"error":"Google Light hasn't returned any results for this query."}`)),
		}, nil
	})
	calls := stubProviders(t, map[string]provider{
		"serpapi": serpAPI.search,
		"default": succeeding("https://example.org/default"),
	})
	output, err := Search(t.Context(), "serpapi,default", Request{Query: "go"})
	require.NoError(t, err)
	require.Contains(t, output, "https://example.org/default")
	require.Equal(t, []string{"serpapi", "default"}, *calls)
}

func TestSearchReportsEveryFailure(t *testing.T) {
	stubProviders(t, map[string]provider{
		"tinyfish": failing("TinyFish quota"),
		"olostep":  failing("Olostep down"),
	})
	_, err := Search(t.Context(), "tinyfish,olostep", Request{Query: "go"})
	require.ErrorContains(t, err, "all web search providers failed")
	require.ErrorContains(t, err, "tinyfish: TinyFish quota")
	require.ErrorContains(t, err, "olostep: Olostep down")

	_, err = Search(t.Context(), "tinyfish", Request{Query: "go"})
	require.EqualError(t, err, "TinyFish quota", "a single provider keeps its own error")
}

func TestSearchFailoverStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	calls := stubProviders(t, map[string]provider{
		"tinyfish": func(context.Context, Request) ([]Result, error) {
			cancel()
			return nil, context.Canceled
		},
		"olostep": succeeding("https://example.org/olostep"),
	})
	_, err := Search(ctx, "tinyfish,olostep", Request{Query: "go"})
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, []string{"tinyfish"}, *calls)
}

func TestParseProviders(t *testing.T) {
	for value, want := range map[string][]string{
		"":                           {"default"},
		"  ":                         {"default"},
		",,":                         {"default"},
		"Default":                    {"default"},
		"tinyfish, olostep,tinyfish": {"tinyfish", "olostep"},
	} {
		got, err := ParseProviders(value)
		require.NoError(t, err, value)
		require.Equal(t, want, got, value)
	}
	for value, reason := range map[string]string{
		"disabled":          "disabled",
		"tinyfish,unknown":  `unknown web search provider "unknown"`,
		"disabled,tinyfish": `unknown web search provider "disabled"`,
	} {
		_, err := ParseProviders(value)
		require.ErrorContains(t, err, reason, value)
	}
	calls := stubProviders(t, map[string]provider{"tinyfish": succeeding("https://example.org")})
	_, err := Search(t.Context(), "tinyfish,unknown", Request{Query: "go"})
	require.Error(t, err)
	require.Empty(t, *calls, "an invalid list must be rejected before any provider runs")
	require.False(t, strings.Contains(err.Error(), "all web search providers failed"))
}
