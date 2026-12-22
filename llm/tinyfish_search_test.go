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
func mockTinyFishSearch(t *testing.T, handle func(http.ResponseWriter, url.Values)) {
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
		if r.Method != http.MethodGet || endpoint.String() != "https://api.search.tinyfish.ai" || r.Body != nil && r.Body != http.NoBody {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if r.UserAgent() != "MuseBot/TinyFishSearch" || r.Header.Get("X-API-Key") != "tinyfish-test-key" ||
			r.Header.Get("X-TF-Client-Name") != "musebot" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected caller identity or authentication headers")
		}
		copy := r.Clone(r.Context())
		copy.URL.Scheme, copy.URL.Host = destination.Scheme, destination.Host
		return original.RoundTrip(copy)
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "tinyfish"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	t.Setenv("TINYFISH_API_KEY", "tinyfish-test-key")
}

const tinyFishResultsFixture = `{"query":"first run","results":[{"position":1,"site_name":"example.com","title":"MCP reference","url":"https://example.com/reference","snippet":"Useful current information","date":"2026-10-01"},{"position":2,"title":"","url":"http://example.org/","snippet":""},{"position":3,"title":"x","url":"javascript:alert(1)"},{"position":4,"title":"again","url":"https://example.com/reference"}],"total_results":4,"page":0}`

func TestTinyFishSearchTaskDispatcher(t *testing.T) {
	mockTinyFishSearch(t, func(w http.ResponseWriter, query url.Values) {
		if query.Get("query") != "first run" || len(query) != 1 {
			t.Errorf("request mapping: %v", query)
		}
		_, _ = w.Write([]byte(tinyFishResultsFixture))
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
	if result.Query != "first run" || len(result.Results) != 2 ||
		result.Results[0].URL != "https://example.com/reference" || result.Results[0].Snippet != "Useful current information" ||
		result.Results[0].Title != "MCP reference" ||
		result.Results[1].Title != "http://example.org/" {
		t.Fatalf("unusable downstream result: %+v", result)
	}
}

func TestTinyFishSearchEncodesReservedCharacters(t *testing.T) {
	mockTinyFishSearch(t, func(w http.ResponseWriter, query url.Values) {
		if query.Get("query") != "a b&c=d#e+f" || len(query) != 1 {
			t.Errorf("request mapping: %v", query)
		}
		_, _ = w.Write([]byte(tinyFishResultsFixture))
	})
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "a b&c=d#e+f")
	if err != nil || len(state.Results) != 1 || strings.Contains(state.Results[0].Content, "failed") {
		t.Fatalf("reserved characters broke the search: %v %+v", err, state)
	}
}

func TestTinyFishSearchKeepsTheFirstEightResults(t *testing.T) {
	mockTinyFishSearch(t, func(w http.ResponseWriter, query url.Values) {
		items := make([]string, 0, 10)
		for i := range 10 {
			items = append(items, fmt.Sprintf(`{"title":"R%d","url":"https://example.com/%d"}`, i, i))
		}
		_, _ = w.Write([]byte(`{"results":[` + strings.Join(items, ",") + `]}`))
	})
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "many")
	if err != nil {
		t.Fatal(err)
	}
	var result utils.WebSearchResponse
	if err := json.Unmarshal([]byte(state.Results[0].Content), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Results) != 8 || result.Results[7].URL != "https://example.com/7" {
		t.Fatalf("results not trimmed to eight: %+v", result.Results)
	}
}

func TestTinyFishSearchErrors(t *testing.T) {
	mockTinyFishSearch(t, func(w http.ResponseWriter, query url.Values) {
		switch query.Get("query") {
		case "invalid key":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`Unauthorized: tinyfish-test-key is invalid`))
		case "no credits":
			w.WriteHeader(http.StatusPaymentRequired)
		case "forbidden":
			w.WriteHeader(http.StatusForbidden)
		case "rate limited":
			w.WriteHeader(http.StatusTooManyRequests)
		case "http error":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"detail":"private-body-text"}`))
		case "empty":
			_, _ = w.Write([]byte(`{"results":[],"total_results":0}`))
		case "malformed":
			_, _ = w.Write([]byte("not JSON"))
		case "no URLs":
			_, _ = w.Write([]byte(`{"results":[{"url":"file:///etc/passwd"}]}`))
		case "large":
			_, _ = w.Write([]byte(strings.Repeat("x", 512*1024+1)))
		}
	})
	for query, reason := range map[string]string{
		"invalid key":  "check TINYFISH_API_KEY",
		"no credits":   "returned HTTP 402: no credits left",
		"forbidden":    "returned HTTP 403: search refused by the upstream service",
		"rate limited": "rate limited",
		"http error":   "returned HTTP 400",
		"empty":        "no usable results",
		"malformed":    "decode TinyFish search results",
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
		if strings.Contains(state.Results[0].Content, "tinyfish-test-key") || strings.Contains(state.Results[0].Content, "private-body-text") {
			t.Fatalf("%q leaked the API key or response body into the tool result", query)
		}
	}
}

func TestTinyFishSearchCancellation(t *testing.T) {
	mockTinyFishSearch(t, func(w http.ResponseWriter, query url.Values) {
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

func TestTinyFishSearchRejectsMissingKeyAndInvalidQueriesBeforeNetwork(t *testing.T) {
	previous := conf.ToolsConfInfo.WebSearchProvider
	original := http.DefaultTransport
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous; http.DefaultTransport = original })
	conf.ToolsConfInfo.WebSearchProvider = "tinyfish"
	http.DefaultTransport = searchRoundTripper(func(r *http.Request) (*http.Response, error) {
		t.Error("rejected search made a network request")
		return nil, fmt.Errorf("unexpected network")
	})
	t.Setenv("TINYFISH_API_KEY", "")
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "query")
	if err != nil || len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "TINYFISH_API_KEY") {
		t.Fatalf("missing key was not surfaced as tool result: %v %+v", err, state)
	}
	t.Setenv("TINYFISH_API_KEY", "tinyfish-test-key")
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

func TestTinyFishSearchLive(t *testing.T) {
	if os.Getenv("MUSEBOT_TINYFISH_LIVE_TEST") != "1" || os.Getenv("TINYFISH_API_KEY") == "" {
		t.Skip("set MUSEBOT_TINYFISH_LIVE_TEST=1 and TINYFISH_API_KEY for live validation")
	}
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "tinyfish"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "Go programming language documentation")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(state.Results[0].Content)
}
