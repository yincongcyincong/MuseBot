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
	"unicode/utf8"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/utils"
)

func mockOlostepSearch(t *testing.T, handle func(http.ResponseWriter, map[string]interface{})) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		handle(w, request)
	}))
	t.Cleanup(server.Close)
	original := http.DefaultTransport
	destination, _ := url.Parse(server.URL)
	http.DefaultTransport = searchRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.String() != "https://api.olostep.com/v1/searches" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if r.UserAgent() != "MuseBot/OlostepSearch" || r.Header.Get("Authorization") != "Bearer olostep-test-key" ||
			r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected caller identity or authentication headers")
		}
		copy := r.Clone(r.Context())
		copy.URL.Scheme, copy.URL.Host = destination.Scheme, destination.Host
		return original.RoundTrip(copy)
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "olostep"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	t.Setenv("OLOSTEP_API_KEY", "olostep-test-key")
}

const olostepResultsFixture = `{"id":"search_1","object":"search","created":1766400000,"metadata":{},"query":"first run","credits_consumed":15,"result":{"json_content":"","json_hosted_url":"","size_exceeded":false,"credits_consumed":15,"links":[{"url":"https://example.com/reference","title":"MCP reference","description":" Useful current information "},{"url":"http://example.org/","title":"","description":""},{"url":"javascript:alert(1)","title":"x","description":"x"},{"url":"https://example.com/reference","title":"again","description":"again"}]}}`

func requireOlostepResults(t *testing.T, query string) utils.WebSearchResponse {
	t.Helper()
	state, err := runSearchTool(t.Context(), searchTaskAgent(newSearchTask()), query)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Results) != 1 || state.Results[0].ID != "search-1" {
		t.Fatal("expected one Olostep search tool result")
	}
	content := state.Results[0].Content
	if strings.HasPrefix(content, "tool "+conf.BuiltinWebSearchTool+" failed:") {
		t.Fatal(content)
	}
	var result utils.WebSearchResponse
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		t.Fatalf("expected a successful Olostep search response: %v", err)
	}
	if result.Query != query || len(result.Results) == 0 || result.Results[0].URL == "" {
		t.Fatal("Olostep search returned no usable results for the requested query")
	}
	return result
}

func TestOlostepSearchTaskDispatcher(t *testing.T) {
	mockOlostepSearch(t, func(w http.ResponseWriter, request map[string]interface{}) {
		if request["query"] != "first run" || request["limit"] != float64(8) || len(request) != 2 {
			t.Errorf("request mapping: %v", request)
		}
		_, _ = w.Write([]byte(olostepResultsFixture))
	})
	result := requireOlostepResults(t, "first run")
	if len(result.Results) != 2 ||
		result.Results[0].URL != "https://example.com/reference" || result.Results[0].Snippet != "Useful current information" ||
		result.Results[0].Title != "MCP reference" ||
		result.Results[1].Title != "http://example.org/" {
		t.Fatalf("unusable downstream result: %+v", result)
	}
}

func TestOlostepSearchKeepsTheFirstEightResultsAndShortSnippets(t *testing.T) {
	mockOlostepSearch(t, func(w http.ResponseWriter, request map[string]interface{}) {
		items := make([]string, 0, 10)
		for i := range 10 {
			items = append(items, fmt.Sprintf(`{"title":"R%d","url":"https://example.com/%d","description":"%s"}`, i, i, strings.Repeat("页", 1500)))
		}
		_, _ = w.Write([]byte(`{"result":{"links":[` + strings.Join(items, ",") + `]}}`))
	})
	result := requireOlostepResults(t, "many")
	if len(result.Results) != 8 || result.Results[7].URL != "https://example.com/7" {
		t.Fatalf("results not trimmed to eight: %+v", result.Results)
	}
	if snippet := result.Results[0].Snippet; utf8.RuneCountInString(snippet) != 1000 || !utf8.ValidString(snippet) {
		t.Fatalf("snippet not trimmed to 1000 runes: %d", utf8.RuneCountInString(snippet))
	}
}

func TestOlostepSearchErrors(t *testing.T) {
	mockOlostepSearch(t, func(w http.ResponseWriter, request map[string]interface{}) {
		switch request["query"] {
		case "invalid key":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"object":"error","code":"invalid_api_key","status":401,"title":"Invalid or missing API key","detail":"Your API key is invalid."}`))
		case "no credits":
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte(`{"object":"error","code":"credits_exhausted","status":402}`))
		case "rate limited":
			w.WriteHeader(http.StatusTooManyRequests)
		case "http error":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"object":"error","code":"validation_error","status":400,"detail":"limit must be between 1 and 25"}`))
		case "upstream":
			w.WriteHeader(http.StatusBadGateway)
		case "empty":
			_, _ = w.Write([]byte(`{"result":{"links":[]}}`))
		case "malformed":
			_, _ = w.Write([]byte("not JSON"))
		case "no URLs":
			_, _ = w.Write([]byte(`{"result":{"links":[{"url":"file:///etc/passwd"}]}}`))
		case "large":
			_, _ = w.Write([]byte(strings.Repeat("x", 512*1024+1)))
		}
	})
	for query, reason := range map[string]string{
		"invalid key":  "check OLOSTEP_API_KEY",
		"no credits":   "returned HTTP 402: no credits left",
		"rate limited": "rate limited",
		"http error":   "limit must be between 1 and 25",
		"upstream":     "returned HTTP 502",
		"empty":        "no usable results",
		"malformed":    "decode Olostep search results",
		"no URLs":      "no usable results",
		"large":        "exceeds 524288 bytes",
	} {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		if err != nil {
			t.Fatalf("%q returned unexpected error: %v", query, err)
		}
		if len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "failed") || !strings.Contains(state.Results[0].Content, reason) {
			t.Fatalf("%q did not surface %q as tool result: %+v", query, reason, state.Results)
		}
		if strings.Contains(state.Results[0].Content, "olostep-test-key") {
			t.Fatalf("%q leaked the API key into the tool result", query)
		}
	}
}

func TestOlostepSearchCancellation(t *testing.T) {
	mockOlostepSearch(t, func(w http.ResponseWriter, request map[string]interface{}) {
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

func TestOlostepSearchRejectsMissingKeyAndInvalidQueriesBeforeNetwork(t *testing.T) {
	previous := conf.ToolsConfInfo.WebSearchProvider
	original := http.DefaultTransport
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous; http.DefaultTransport = original })
	conf.ToolsConfInfo.WebSearchProvider = "olostep"
	http.DefaultTransport = searchRoundTripper(func(r *http.Request) (*http.Response, error) {
		t.Error("rejected search made a network request")
		return nil, fmt.Errorf("unexpected network")
	})
	t.Setenv("OLOSTEP_API_KEY", "")
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "query")
	if err != nil || len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "OLOSTEP_API_KEY") {
		t.Fatalf("missing key was not surfaced as tool result: %v %+v", err, state)
	}
	t.Setenv("OLOSTEP_API_KEY", "olostep-test-key")
	for _, query := range []string{"", "  ", strings.Repeat("界", 257)} {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		if err != nil {
			t.Fatalf("invalid query %q returned unexpected error: %v", query, err)
		}
		if len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "failed") {
			t.Fatalf("invalid query %q did not surface failure as tool result: %+v", query, state.Results)
		}
	}
}

func TestOlostepSearchLive(t *testing.T) {
	if os.Getenv("MUSEBOT_OLOSTEP_LIVE_TEST") != "1" || os.Getenv("OLOSTEP_API_KEY") == "" {
		t.Skip("set MUSEBOT_OLOSTEP_LIVE_TEST=1 and OLOSTEP_API_KEY for live validation")
	}
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "olostep"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	requireOlostepResults(t, "Go programming language documentation")
}
