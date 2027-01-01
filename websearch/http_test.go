package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

type searchTransport func(*http.Request) (*http.Response, error)

func (f searchTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func useSearchTransport(t *testing.T, transport searchTransport) {
	t.Helper()
	previous := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = previous })
}

func TestSearchHTTPResponseBoundary(t *testing.T) {
	const limit = 512 * 1024
	const item = `{"url":"https://example.org","title":"result","snippet":"text","description":"text"}`
	query := strings.Repeat("搜", 256)
	for _, tc := range []struct{ provider, key, body string }{
		{"outcrawl", "OUTCRAWL_API_KEY", `{"hits":[` + item + `]}`},
		{"sofya", "SOFYA_API_KEY", `{"results":[` + item + `]}`},
		{"keenable", "KEENABLE_API_KEY", `{"results":[` + item + `]}`},
		{"specstream", "SPECSTREAM_API_KEY", `{"data":{"sources":[` + item + `]}}`},
		{"searchapi", "SEARCHAPI_API_KEY", `{"organic_results":[{"link":"https://example.org","title":"result","snippet":"text"}]}`},
		{"serpapi", "SERPAPI_API_KEY", `{"organic_results":[{"link":"https://example.org","title":"result","snippet":"text"}]}`},
		{"tinyfish", "TINYFISH_API_KEY", `{"results":[` + item + `]}`},
		{"contextdev", "CONTEXT_DEV_API_KEY", `{"results":[` + item + `]}`},
		{"olostep", "OLOSTEP_API_KEY", `{"result":{"links":[` + item + `]}}`},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			t.Setenv(tc.key, "local-test")
			body := tc.body + strings.Repeat(" ", limit-len(tc.body))
			requests := 0
			useSearchTransport(t, func(r *http.Request) (*http.Response, error) {
				requests++
				if r.Body != nil {
					defer r.Body.Close()
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			run := func() (string, error) {
				return Search(t.Context(), " "+strings.ToUpper(tc.provider)+" ", Request{Query: " " + query + " "})
			}
			output, err := run()
			require.NoError(t, err)
			var response Response
			require.NoError(t, json.Unmarshal([]byte(output), &response))
			require.Equal(t, query, response.Query)
			require.Equal(t, []Result{{URL: "https://example.org", Title: "result", Snippet: "text"}}, response.Results)
			body += " "
			output, err = run()
			require.ErrorContains(t, err, "exceeds 524288 bytes")
			require.Empty(t, output)
			require.Equal(t, 2, requests, "oversized responses must not trigger a provider switch")
		})
	}
}

func TestSearchRejectsBeforeTransport(t *testing.T) {
	t.Setenv("OUTCRAWL_API_KEY", "  ")
	t.Setenv("SERPAPI_API_KEY", " ")
	t.Setenv("TINYFISH_API_KEY", " ")
	t.Setenv("CONTEXT_DEV_API_KEY", " ")
	t.Setenv("OLOSTEP_API_KEY", " ")
	useSearchTransport(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid search reached transport")
		return nil, nil
	})
	for _, tc := range []struct{ provider, query, reason string }{
		{"disabled", "example", "disabled"},
		{"unknown", "example", "unknown"},
		{"outcrawl", "example", "OUTCRAWL_API_KEY"},
		{"serpapi", "example", "SERPAPI_API_KEY"},
		{"tinyfish", "example", "TINYFISH_API_KEY"},
		{"contextdev", "example", "CONTEXT_DEV_API_KEY"},
		{"olostep", "example", "OLOSTEP_API_KEY"},
		{"outcrawl", " ", "query is required"},
		{"keenable", strings.Repeat("文", 257), "256"},
	} {
		output, err := Search(context.Background(), tc.provider, Request{Query: tc.query})
		require.ErrorContains(t, err, tc.reason)
		require.Empty(t, output)
	}
}

func TestSearchHTTPRedirects(t *testing.T) {
	t.Setenv("SERPAPI_API_KEY", "local-test")
	t.Setenv("TINYFISH_API_KEY", "local-test")
	t.Setenv("KEENABLE_API_KEY", "local-test")
	for _, tc := range []struct {
		name, provider, location string
		requests                 int
		allowed                  bool
	}{
		{"same origin", "tinyfish", "/next", 2, true},
		{"different host", "tinyfish", "https://other.example/next", 1, false},
		{"different port", "tinyfish", "https://api.search.tinyfish.ai:8443/next", 1, false},
		{"downgrade", "tinyfish", "http://api.search.tinyfish.ai/next", 1, false},
		{"redirect limit", "tinyfish", "/loop", 10, false},
		{"other provider", "keenable", "https://other.example/next", 1, false},
		{"query key same origin", "serpapi", "/next", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			useSearchTransport(t, func(r *http.Request) (*http.Response, error) {
				requests++
				if r.Body != nil {
					defer r.Body.Close()
				}
				require.LessOrEqual(t, requests, tc.requests)
				if tc.provider != "serpapi" {
					require.Equal(t, "local-test", r.Header.Get("X-API-Key"))
				}
				if r.URL.Path == "/next" {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"results":[{"url":"https://example.org"}]}`)),
					}, nil
				}
				return &http.Response{
					StatusCode: http.StatusTemporaryRedirect,
					Header:     http.Header{"Location": {tc.location}},
					Body:       io.NopCloser(strings.NewReader(`{"message":"private response"}`)),
				}, nil
			})
			output, err := Search(t.Context(), tc.provider, Request{Query: "example"})
			require.Equal(t, tc.requests, requests)
			if tc.allowed {
				require.NoError(t, err)
				require.Contains(t, output, "https://example.org")
				return
			}
			require.Empty(t, output)
			require.ErrorContains(t, err, "redirect refused")
			require.NotContains(t, err.Error(), "private response")
		})
	}
}

func TestSerpAPISearchRedactsTransportErrors(t *testing.T) {
	const key = "serpapi-test-key+&"
	t.Setenv("SERPAPI_API_KEY", key)
	for _, stage := range []string{"request", "response read"} {
		t.Run(stage, func(t *testing.T) {
			useSearchTransport(t, func(r *http.Request) (*http.Response, error) {
				err := fmt.Errorf("failed to fetch %s using key %s", r.URL, key)
				if stage == "request" {
					return nil, err
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(iotest.ErrReader(err))}, nil
			})
			output, err := Search(t.Context(), "serpapi", Request{Query: "go"})
			require.Empty(t, output)
			require.Error(t, err)
			require.NotContains(t, err.Error(), "serpapi.com/search.json")
			require.NotContains(t, err.Error(), key)
			require.NotContains(t, err.Error(), url.QueryEscape(key))
			require.Nil(t, errors.Unwrap(err))
			require.ErrorContains(t, err, "SerpApi search "+stage+" failed")
		})
	}
}
