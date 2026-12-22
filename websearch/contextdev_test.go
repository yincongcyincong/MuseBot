package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const contextDevFixtureKey = "offline-fixture-not-a-key"

func contextDevFixtureResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestContextDevSearch(t *testing.T) {
	t.Setenv("CONTEXT_DEV_API_KEY", "  "+contextDevFixtureKey+"  ")
	require.Contains(t, Providers(), "contextdev")
	var requests int
	useSearchTransport(t, func(req *http.Request) (*http.Response, error) {
		requests++
		defer req.Body.Close()
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "https://api.context.dev/v1/search", req.URL.String())
		require.Equal(t, "Bearer "+contextDevFixtureKey, req.Header.Get("Authorization"))
		require.Equal(t, "application/json", req.Header.Get("Content-Type"))
		var body map[string]any
		require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
		require.Equal(t, map[string]any{"query": "SQLite WAL", "limit": float64(8)}, body)
		return contextDevFixtureResponse(http.StatusOK, `{"results":[
			{"url":"https://example.org/sqlite","title":"SQLite WAL","description":"Fixture article summary"},
			{"url":"javascript:skip","title":"Invalid scheme"},
			{"url":"https://user:fixture@example.org/skip","title":"Credentials in URL"},
			{"url":"https://example.org/sqlite","title":"Duplicate"},
			{"url":"https://example.org/reference","title":null,"description":null}
		]}`), nil
	})

	output, err := Search(t.Context(), " ContextDev ", Request{Query: " SQLite WAL "})
	require.NoError(t, err)
	require.Equal(t, 1, requests)
	require.JSONEq(t, `{"query":"SQLite WAL","results":[
		{"title":"SQLite WAL","url":"https://example.org/sqlite","snippet":"Fixture article summary"},
		{"title":"https://example.org/reference","url":"https://example.org/reference"}
	]}`, output)
	t.Logf("Offline fixture, %d request to the mock transport: %s", requests, output)
}

func TestContextDevSearchUsesDefaultOnlyWhenNotSelected(t *testing.T) {
	t.Setenv("CONTEXT_DEV_API_KEY", contextDevFixtureKey)
	original := providers["default"]
	defaultCalls := 0
	providers["default"] = func(_ context.Context, _ Request) ([]Result, error) {
		defaultCalls++
		return []Result{{Title: "Default fixture", URL: "https://example.org/default"}}, nil
	}
	t.Cleanup(func() { providers["default"] = original })
	requests := 0
	useSearchTransport(t, func(*http.Request) (*http.Response, error) {
		requests++
		return contextDevFixtureResponse(http.StatusPaymentRequired, ""), nil
	})
	output, err := Search(t.Context(), "", Request{Query: "fixture"})
	require.NoError(t, err)
	require.Contains(t, output, "Default fixture")
	require.Equal(t, 1, defaultCalls)
	require.Zero(t, requests)

	output, err = Search(t.Context(), "contextdev", Request{Query: "fixture"})
	require.ErrorContains(t, err, "insufficient search credits")
	require.Empty(t, output)
	require.Equal(t, 1, defaultCalls)
	require.Equal(t, 1, requests)
}

func TestContextDevSearchRejectsInvalidKeysBeforeTransport(t *testing.T) {
	useSearchTransport(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid input reached the transport")
		return nil, nil
	})
	for _, c := range []struct{ key, reason string }{
		{"  ", "CONTEXT_DEV_API_KEY is not set"},
		{"bad\r\nkey", "contains invalid characters"},
		{"bad key", "contains invalid characters"},
	} {
		t.Setenv("CONTEXT_DEV_API_KEY", c.key)
		output, err := Search(t.Context(), "contextdev", Request{Query: "fixture"})
		require.ErrorContains(t, err, c.reason)
		require.Empty(t, output)
	}
}

func TestContextDevSearchDoesNotFollowRedirects(t *testing.T) {
	t.Setenv("CONTEXT_DEV_API_KEY", contextDevFixtureKey)
	for _, status := range []int{301, 302, 303, 307, 308} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var destinations []string
			useSearchTransport(t, func(req *http.Request) (*http.Response, error) {
				destinations = append(destinations, req.URL.String())
				resp := contextDevFixtureResponse(status, "body or location must not appear in errors")
				resp.Header.Set("Location", "https://api.context.dev/another-endpoint?token="+contextDevFixtureKey)
				return resp, nil
			})
			output, err := Search(t.Context(), "contextdev", Request{Query: "fixture"})
			require.EqualError(t, err, fmt.Sprintf("Context.dev search returned HTTP %d", status))
			require.Empty(t, output)
			require.Equal(t, []string{"https://api.context.dev/v1/search"}, destinations)
		})
	}
}

func TestContextDevSearchErrorsDoNotExposeUpstreamDetails(t *testing.T) {
	t.Setenv("CONTEXT_DEV_API_KEY", contextDevFixtureKey)
	for _, c := range []struct {
		name   string
		status int
		body   string
		reason string
	}{
		{"unauthorized", 401, contextDevFixtureKey, "check CONTEXT_DEV_API_KEY"},
		{"credits", 402, contextDevFixtureKey, "insufficient search credits"},
		{"limited", 429, contextDevFixtureKey, "rate limited"},
		{"upstream", 500, contextDevFixtureKey, "HTTP 500"},
		{"missing results", 200, `{"message":"` + contextDevFixtureKey + `"}`, "invalid Context.dev search response"},
		{"wrong type", 200, `{"results":"` + contextDevFixtureKey + `"}`, "invalid Context.dev search response"},
		{"malformed", 200, contextDevFixtureKey, "invalid Context.dev search response"},
		{"empty", 200, `{"results":[]}`, "no usable results"},
	} {
		t.Run(c.name, func(t *testing.T) {
			requests := 0
			useSearchTransport(t, func(*http.Request) (*http.Response, error) {
				requests++
				return contextDevFixtureResponse(c.status, c.body), nil
			})
			output, err := Search(t.Context(), "contextdev", Request{Query: "fixture"})
			require.ErrorContains(t, err, c.reason)
			require.NotContains(t, err.Error(), contextDevFixtureKey)
			require.Empty(t, output)
			require.Equal(t, 1, requests)
		})
	}
}

func TestContextDevSearchTransportAndCancellation(t *testing.T) {
	t.Setenv("CONTEXT_DEV_API_KEY", contextDevFixtureKey)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var requestContext context.Context
	useSearchTransport(t, func(req *http.Request) (*http.Response, error) {
		requestContext = req.Context()
		return nil, errors.New(contextDevFixtureKey)
	})

	_, err := Search(ctx, "contextdev", Request{Query: "fixture"})
	require.EqualError(t, err, "Context.dev search request failed")
	require.NotNil(t, requestContext)
	_, hasDeadline := requestContext.Deadline()
	require.True(t, hasDeadline)

	cancel()
	_, err = Search(ctx, "contextdev", Request{Query: "fixture"})
	require.ErrorIs(t, err, context.Canceled)
}
