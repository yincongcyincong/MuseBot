package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/utils"
)

// The fixture replaces only the network transport. Production endpoint, headers,
// tool dispatcher and downstream result collection still run.
func mockSearchAPISearch(t *testing.T, handle func(http.ResponseWriter, url.Values)) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		handle(w, r.URL.Query())
	}))
	t.Cleanup(server.Close)
	original := http.DefaultTransport
	destination, _ := url.Parse(server.URL)
	http.DefaultTransport = searchRoundTripper(func(r *http.Request) (*http.Response, error) {
		endpoint := *r.URL
		endpoint.RawQuery = ""
		if r.Method != http.MethodGet || endpoint.String() != "https://www.searchapi.io/api/v1/search" || r.Body != nil && r.Body != http.NoBody {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if r.UserAgent() != "MuseBot/SearchApiSearch" || r.Header.Get("Authorization") != "Bearer searchapi-test-key" {
			t.Errorf("unexpected caller identity or authentication headers")
		}
		copy := r.Clone(r.Context())
		copy.URL.Scheme, copy.URL.Host = destination.Scheme, destination.Host
		return original.RoundTrip(copy)
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "searchapi"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	t.Setenv("SEARCHAPI_API_KEY", "searchapi-test-key")
}

const searchAPIResultsFixture = `{"search_metadata":{"id":"search_1","status":"Success"},"search_parameters":{"engine":"google","q":"first run"},"organic_results":[{"position":1,"title":"MCP reference","link":"https://example.com/reference","domain":"example.com","snippet":"Useful current information"},{"position":2,"title":"Redirected result","link":"https://www.google.com/goto?url=CAESabc","link_token":"token","domain":"publisher.example","snippet":"Opens the publisher page"},{"position":3,"title":"","link":"http://example.org/","domain":"example.org"},{"position":4,"title":"x","link":"javascript:alert(1)"},{"position":5,"title":"again","link":"https://example.com/reference"}]}`

func TestSearchAPISearchTaskDispatcher(t *testing.T) {
	mockSearchAPISearch(t, func(w http.ResponseWriter, query url.Values) {
		if query.Get("engine") != "google" || query.Get("q") != "first run" || query.Has("num") {
			t.Errorf("request mapping: %v", query)
		}
		_, _ = w.Write([]byte(searchAPIResultsFixture))
	})
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "first run")
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Results) != 1 || state.Results[0].ID != "search-1" {
		t.Fatalf("missing tool result: %+v", state.Results)
	}
	var result utils.WebSearchResponse
	if err := json.Unmarshal([]byte(state.Results[0].Content), &result); err != nil {
		t.Fatal(err)
	}
	if result.Query != "first run" || len(result.Results) != 3 ||
		result.Results[0].URL != "https://example.com/reference" || result.Results[0].Snippet != "Useful current information" ||
		result.Results[0].Title != "MCP reference" ||
		result.Results[1].URL != "https://www.google.com/goto?url=CAESabc" ||
		result.Results[1].Title != "Redirected result (publisher.example)" ||
		result.Results[2].Title != "http://example.org/" {
		t.Fatalf("unusable downstream result: %+v", result)
	}
}

func TestSearchAPISearchErrors(t *testing.T) {
	mockSearchAPISearch(t, func(w http.ResponseWriter, query url.Values) {
		switch query.Get("q") {
		case "invalid key":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Invalid API key."}`))
		case "rate limited":
			w.WriteHeader(http.StatusTooManyRequests)
		case "http error":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"Unsupported 'hl' parameter."}`))
		case "no results":
			_, _ = w.Write([]byte(`{"search_metadata":{"status":"Success"},"error":"Google didn't return any results."}`))
		case "empty":
			_, _ = w.Write([]byte(`{"search_metadata":{"status":"Success"}}`))
		case "search error":
			_, _ = w.Write([]byte(`{"search_metadata":{"status":"Error"},"error":"Search failed, please retry."}`))
		case "malformed":
			_, _ = w.Write([]byte("not JSON"))
		case "no URLs":
			_, _ = w.Write([]byte(`{"organic_results":[{"link":"file:///etc/passwd"}]}`))
		case "large":
			_, _ = w.Write([]byte(strings.Repeat("x", 512*1024+1)))
		}
	})
	for query, reason := range map[string]string{
		"invalid key":  "check SEARCHAPI_API_KEY",
		"rate limited": "rate or usage limit",
		"http error":   "Unsupported 'hl' parameter.",
		"no results":   "no usable results",
		"empty":        "no usable results",
		"search error": "Search failed, please retry.",
		"malformed":    "decode SearchApi search results",
		"no URLs":      "no usable results",
		"large":        "exceeds 524288 bytes",
	} {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		// search failures are fed back to the LLM as the tool result instead of
		// aborting the request, so the agent can adapt or report them
		if err != nil {
			t.Fatalf("%q returned unexpected error: %v", query, err)
		}
		if len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "failed") || !strings.Contains(state.Results[0].Content, reason) {
			t.Fatalf("%q did not surface %q as tool result: %+v", query, reason, state.Results)
		}
		if strings.Contains(state.Results[0].Content, "searchapi-test-key") {
			t.Fatalf("%q leaked the API key into the tool result", query)
		}
	}
}

func TestSearchAPISearchCancellation(t *testing.T) {
	mockSearchAPISearch(t, func(w http.ResponseWriter, query url.Values) {
		time.Sleep(200 * time.Millisecond)
	})
	for _, timeout := range []time.Duration{0, 30 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		started := time.Now()
		_, err := runSearchTool(ctx, searchTaskAgent(newSearchTask()), "cancel")
		cancel()
		if err == nil || time.Since(started) > time.Second {
			t.Fatalf("cancellation/timeout not propagated: %v", err)
		}
	}
}

func TestSearchAPISearchRejectsMissingKeyAndInvalidQueriesBeforeNetwork(t *testing.T) {
	previous := conf.ToolsConfInfo.WebSearchProvider
	original := http.DefaultTransport
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous; http.DefaultTransport = original })
	conf.ToolsConfInfo.WebSearchProvider = "searchapi"
	http.DefaultTransport = searchRoundTripper(func(r *http.Request) (*http.Response, error) {
		t.Error("rejected search made a network request")
		return nil, fmt.Errorf("unexpected network")
	})
	t.Setenv("SEARCHAPI_API_KEY", "")
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "query")
	if err != nil || !strings.Contains(state.Results[0].Content, "SEARCHAPI_API_KEY") {
		t.Fatalf("missing key was not surfaced as tool result: %v %+v", err, state)
	}
	t.Setenv("SEARCHAPI_API_KEY", "searchapi-test-key")
	for _, query := range []string{"", "  ", strings.Repeat("界", 257)} {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		if err != nil {
			t.Fatalf("invalid query %q returned unexpected error: %v", query, err)
		}
		if !strings.Contains(state.Results[0].Content, "failed") {
			t.Fatalf("invalid query %q did not surface failure as tool result: %+v", query, state.Results)
		}
	}
}

func TestSearchAPISearchLive(t *testing.T) {
	if os.Getenv("MUSEBOT_SEARCHAPI_LIVE_TEST") != "1" || os.Getenv("SEARCHAPI_API_KEY") == "" {
		t.Skip("set MUSEBOT_SEARCHAPI_LIVE_TEST=1 and SEARCHAPI_API_KEY for live validation")
	}
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "searchapi"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "Go programming language documentation")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(state.Results[0].Content)
}
