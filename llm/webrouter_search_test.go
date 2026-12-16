package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/utils"
)

const webRouterResultsFixture = `{"provider":"you-mcp","query":"first run","results":[{"url":"https://example.com/reference","title":"MCP reference","description":"Useful current information","content":"Longer page text","score":null,"published_date":null},{"url":"http://example.org/","title":"","description":"","content":"Page text only"},{"url":"javascript:alert(1)","title":"x"},{"url":"https://example.com/reference","title":"again"}],"answer":null,"cost_usd":0.0}`

// TestWebRouterHelperProcess stands in for the webrouter command. It only acts
// when the provider runs the test binary with the fake-webrouter marker.
func TestWebRouterHelperProcess(t *testing.T) {
	args := os.Args
	for len(args) > 0 && args[0] != "fake-webrouter" {
		args = args[1:]
	}
	if len(args) == 0 {
		return
	}
	args = args[1:]
	want := []string{"search", "-n", "8", "--max-cost", "0", "--no-data-apis", "--timeout", "40", "--"}
	if len(args) != len(want)+1 || strings.Join(args[:len(want)], " ") != strings.Join(want, " ") {
		fmt.Fprintf(os.Stderr, `{"error":{"type":"UsageError","message":"unexpected arguments %q"}}`, args)
		os.Exit(2)
	}
	if os.Getenv("OPENAI_API_KEY") != "" || os.Getenv("TAVILY_API_KEY") != "" {
		fmt.Fprint(os.Stderr, `{"error":{"type":"LeakError","message":"API key reached the command"}}`)
		os.Exit(1)
	}
	switch query := args[len(want)]; query {
	case "first run", "-starts with a dash":
		fmt.Print(strings.Replace(webRouterResultsFixture, `"query":"first run"`, `"query":`+fmt.Sprintf("%q", query), 1))
	case "backend error":
		fmt.Fprint(os.Stderr, `{"error":{"type":"ProviderError","message":"every keyless backend failed"}}`)
		os.Exit(1)
	case "refused":
		fmt.Fprint(os.Stderr, `{"error":{"type":"BudgetExceededError","message":"nothing fits --max-cost"}}`)
		os.Exit(2)
	case "not set up":
		fmt.Fprint(os.Stderr, `{"error":{"type":"ConfigurationError","message":"No search backend is configured."}}`)
		os.Exit(3)
	case "malformed":
		fmt.Print("not JSON")
	case "no URLs":
		fmt.Print(`{"results":[{"url":"file:///etc/passwd"}]}`)
	case "large":
		fmt.Print(strings.Repeat("x", 512*1024+1))
	case "cancel":
		time.Sleep(5 * time.Second)
	}
	os.Exit(0)
}

func useFakeWebRouter(t *testing.T) {
	t.Helper()
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "webrouter"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	t.Setenv("WEBROUTER_COMMAND", os.Args[0]+" -test.run=^TestWebRouterHelperProcess$ fake-webrouter")
	t.Setenv("OPENAI_API_KEY", "openai-test-key")
	t.Setenv("TAVILY_API_KEY", "tavily-test-key")
}

func TestWebRouterSearchTaskDispatcher(t *testing.T) {
	useFakeWebRouter(t)
	for _, query := range []string{"first run", "-starts with a dash"} {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		if err != nil {
			t.Fatal(err)
		}
		if len(state.Results) != 1 || state.Results[0].ID != "search-1" {
			t.Fatalf("missing tool result: %+v", state.Results)
		}
		var result utils.WebSearchResponse
		if err := json.Unmarshal([]byte(state.Results[0].Content), &result); err != nil {
			t.Fatalf("%q: %v: %s", query, err, state.Results[0].Content)
		}
		if result.Query != query || len(result.Results) != 2 ||
			result.Results[0].URL != "https://example.com/reference" || result.Results[0].Snippet != "Useful current information" ||
			result.Results[1].Title != "http://example.org/" || result.Results[1].Snippet != "Page text only" {
			t.Fatalf("unusable downstream result: %+v", result)
		}
	}
}

func TestWebRouterSearchErrors(t *testing.T) {
	useFakeWebRouter(t)
	expected := map[string]string{
		"backend error": "every keyless backend failed",
		"refused":       "was refused",
		"not set up":    "not set up for search",
		"malformed":     "decode WebRouter search results",
		"no URLs":       "no usable results",
		"large":         "exceeds",
	}
	for query, detail := range expected {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		// search failures are fed back to the LLM as the tool result instead of
		// aborting the request, so the agent can adapt or report them
		if err != nil {
			t.Fatalf("%q returned unexpected error: %v", query, err)
		}
		if len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "failed") ||
			!strings.Contains(state.Results[0].Content, detail) {
			t.Fatalf("%q did not surface failure as tool result: %+v", query, state.Results)
		}
		if strings.Contains(state.Results[0].Content, "test-key") {
			t.Fatalf("%q leaked an API key into the tool result", query)
		}
	}
}

func TestWebRouterSearchMissingCommand(t *testing.T) {
	useFakeWebRouter(t)
	t.Setenv("WEBROUTER_COMMAND", "musebot-webrouter-command-that-does-not-exist")
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "query")
	if err != nil || !strings.Contains(state.Results[0].Content, "pip install webrouter") {
		t.Fatalf("missing command was not surfaced as tool result: %v %+v", err, state)
	}
}

func TestWebRouterSearchCancellation(t *testing.T) {
	useFakeWebRouter(t)
	for _, timeout := range []time.Duration{0, 30 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		started := time.Now()
		_, err := runSearchTool(ctx, searchTaskAgent(newSearchTask()), "cancel")
		cancel()
		if err == nil || time.Since(started) > 2*time.Second {
			t.Fatalf("cancellation/timeout not propagated: %v", err)
		}
	}
}

func TestWebRouterSearchRejectsInvalidQueriesBeforeRunning(t *testing.T) {
	useFakeWebRouter(t)
	t.Setenv("WEBROUTER_COMMAND", "musebot-webrouter-command-that-does-not-exist")
	for _, query := range []string{"", "  ", strings.Repeat("界", 257)} {
		state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), query)
		if err != nil {
			t.Fatalf("invalid query %q returned unexpected error: %v", query, err)
		}
		if !strings.Contains(state.Results[0].Content, "failed") || strings.Contains(state.Results[0].Content, "pip install") {
			t.Fatalf("invalid query %q did not fail before running the command: %+v", query, state.Results)
		}
	}
}

func TestWebRouterSearchLive(t *testing.T) {
	if os.Getenv("MUSEBOT_WEBROUTER_LIVE_TEST") != "1" {
		t.Skip("set MUSEBOT_WEBROUTER_LIVE_TEST=1 (and WEBROUTER_COMMAND if webrouter is not on PATH) for live validation")
	}
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "webrouter"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	state, err := runSearchTool(context.Background(), searchTaskAgent(newSearchTask()), "Go programming language documentation")
	if err != nil {
		t.Fatal(err)
	}
	var result utils.WebSearchResponse
	if err := json.Unmarshal([]byte(state.Results[0].Content), &result); err != nil || len(result.Results) == 0 {
		t.Fatalf("live search returned no results: %v %s", err, state.Results[0].Content)
	}
	t.Log(state.Results[0].Content)
}
