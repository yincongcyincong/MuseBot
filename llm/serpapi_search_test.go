package llm

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/yincongcyincong/MuseBot/utils"
)

const serpAPITestKey = "serpapi-test-key+&"

func mockSerpAPISearch(t *testing.T, handle func(http.ResponseWriter, url.Values)) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		query := r.URL.Query()
		if query.Get("engine") != "google_light" || query.Get("api_key") != serpAPITestKey || len(query) != 3 {
			t.Error("unexpected SerpApi query parameters")
		}
		handle(w, query)
	}))
	t.Cleanup(server.Close)
	original := http.DefaultTransport
	destination, _ := url.Parse(server.URL)
	http.DefaultTransport = searchRoundTripper(func(r *http.Request) (*http.Response, error) {
		endpoint := *r.URL
		endpoint.RawQuery = ""
		if r.Method != http.MethodGet || endpoint.String() != "https://serpapi.com/search.json" || r.Body != nil {
			t.Error("unexpected SerpApi request method, endpoint or body")
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("SerpApi credentials should only be sent in the query")
		}
		request := r.Clone(r.Context())
		request.URL.Scheme, request.URL.Host = destination.Scheme, destination.Host
		return original.RoundTrip(request)
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	setSearchProvider(t, "serpapi")
	t.Setenv("SERPAPI_API_KEY", serpAPITestKey)
}

func TestSerpAPISearchTaskDispatcher(t *testing.T) {
	const query = "go & 中文 + docs?"
	mockSerpAPISearch(t, func(w http.ResponseWriter, params url.Values) {
		if params.Get("q") != query {
			t.Error("SerpApi search query was not preserved")
		}
		_, _ = fmt.Fprint(w, `{"organic_results":[{"link":"javascript:alert(1)"},`+
			`{"position":1,"title":"Go reference","link":"https://example.com/0","snippet":"Go documentation"},`+
			`{"title":"Duplicate","link":"https://example.com/0"},`+
			`{"position":2,"title":"Go tutorial","link":"https://example.com/1"}`)
		for i := 2; i < 10; i++ {
			_, _ = fmt.Fprintf(w, `,{"title":"Reference %d","link":"https://example.com/%d"}`, i, i)
		}
		_, _ = fmt.Fprint(w, `]}`)
	})
	result := requireSearchResults(t, query)
	if len(result.Results) != 8 || result.Results[0] != (utils.WebSearchResult{
		Title: "Go reference", URL: "https://example.com/0", Snippet: "Go documentation",
	}) || result.Results[1] != (utils.WebSearchResult{
		Title: "Go tutorial", URL: "https://example.com/1",
	}) || result.Results[7].URL != "https://example.com/7" {
		t.Fatalf("unexpected SerpApi results: %+v", result.Results)
	}
}

func TestSerpAPISearchEmptyResults(t *testing.T) {
	for _, tc := range []struct{ query, body string }{
		{"no Google Light matches", `{"error":"Google Light hasn't returned any results for this query."}`},
		{"no Google matches", `{"error":"Google hasn't returned any results for this query."}`},
		{"empty organic results", `{"organic_results":[]}`},
	} {
		t.Run(tc.query, func(t *testing.T) {
			mockSerpAPISearch(t, func(w http.ResponseWriter, _ url.Values) {
				_, _ = fmt.Fprint(w, tc.body)
			})
			requireSerpAPIEmptySearch(t, tc.query)
		})
	}
}

func requireSerpAPIEmptySearch(t *testing.T, query string) {
	t.Helper()
	state, err := runSearchTool(t.Context(), searchTaskAgent(newSearchTask()), query)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "SerpApi web search returned no usable results") {
		t.Fatalf("expected no usable results, got %+v", state.Results)
	}
}

func TestSerpAPISearchErrors(t *testing.T) {
	tests := []struct {
		query  string
		status int
		reason string
	}{
		{"invalid key", http.StatusUnauthorized, "HTTP 401: check SERPAPI_API_KEY"},
		{"forbidden", http.StatusForbidden, "HTTP 403: account not allowed"},
		{"rate limited", http.StatusTooManyRequests, "HTTP 429: rate or usage limit reached"},
		{"upstream unavailable", http.StatusBadGateway, "HTTP 502"},
		{"search error", http.StatusOK, "upstream reported a search error"},
	}
	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			mockSerpAPISearch(t, func(w http.ResponseWriter, query url.Values) {
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprintf(w, `{"error":%q}`, "Request refused: https://serpapi.com/search.json?"+query.Encode()+" key "+serpAPITestKey)
			})
			state, err := runSearchTool(t.Context(), searchTaskAgent(newSearchTask()), tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if len(state.Results) != 1 {
				t.Fatal("expected one search tool result")
			}
			content := state.Results[0].Content
			if strings.Contains(content, "serpapi.com/search.json") || strings.Contains(content, serpAPITestKey) ||
				strings.Contains(content, url.QueryEscape(serpAPITestKey)) {
				t.Fatal("search failure exposed the request URL or API key")
			}
			if !strings.HasPrefix(content, "tool web_search failed:") || !strings.Contains(content, tc.reason) {
				t.Fatalf("expected tool error containing %q, got %q", tc.reason, content)
			}
		})
	}
}

func TestSerpAPISearchLive(t *testing.T) {
	if os.Getenv("MUSEBOT_SERPAPI_LIVE_TEST") != "1" || os.Getenv("SERPAPI_API_KEY") == "" {
		t.Skip("set MUSEBOT_SERPAPI_LIVE_TEST=1 and SERPAPI_API_KEY for live validation")
	}
	setSearchProvider(t, "serpapi")
	t.Run("results", func(t *testing.T) {
		result := requireSearchResults(t, "Go programming language documentation")
		t.Logf("SerpApi returned %d usable results", len(result.Results))
	})
	t.Run("empty", func(t *testing.T) {
		requireSerpAPIEmptySearch(t, `site:example.invalid zxqvkjw8842 "qpwoeiruty 99817"`)
	})
}
