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

const webRouterExtractFixture = `{"provider":"jina","documents":[{"url":"https://example.com/article","title":"Example article","content":"# Example article\n\nThe full page text.","format":"markdown","status_code":200}],"failures":[],"cost_usd":0.0}`

// TestWebRouterExtractHelperProcess stands in for `webrouter extract`. It only
// acts when the reader runs the test binary with the fake-webrouter-extract
// marker.
func TestWebRouterExtractHelperProcess(t *testing.T) {
	args := os.Args
	for len(args) > 0 && args[0] != "fake-webrouter-extract" {
		args = args[1:]
	}
	if len(args) == 0 {
		return
	}
	args = args[1:]
	want := []string{"extract", "--format", "markdown", "--timeout", "40", "--"}
	if len(args) != len(want)+1 || strings.Join(args[:len(want)], " ") != strings.Join(want, " ") {
		fmt.Fprintf(os.Stderr, `{"error":{"type":"UsageError","message":"unexpected arguments %q"}}`, args)
		os.Exit(2)
	}
	if os.Getenv("OPENAI_API_KEY") != "" || os.Getenv("TAVILY_API_KEY") != "" {
		fmt.Fprint(os.Stderr, `{"error":{"type":"LeakError","message":"API key reached the command"}}`)
		os.Exit(1)
	}
	switch page := args[len(want)]; page {
	case "https://example.com/article":
		fmt.Print(webRouterExtractFixture)
	case "https://example.com/long":
		fmt.Print(strings.Replace(webRouterExtractFixture, "The full page text.", strings.Repeat("界", 20001), 1))
	case "https://example.com/untitled":
		fmt.Print(`{"documents":[{"url":"https://example.com/untitled","title":"","content":"Text"}],"failures":[]}`)
	case "https://example.com/backend-error":
		fmt.Fprint(os.Stderr, `{"error":{"type":"ProviderError","message":"every keyless backend failed"}}`)
		os.Exit(1)
	case "https://example.com/refused":
		fmt.Fprint(os.Stderr, `{"error":{"type":"UsageError","message":"bad flag"}}`)
		os.Exit(2)
	case "https://example.com/not-set-up":
		fmt.Fprint(os.Stderr, `{"error":{"type":"ConfigurationError","message":"No extract backend is configured."}}`)
		os.Exit(3)
	case "https://example.com/malformed":
		fmt.Print("not JSON")
	case "https://example.com/failure":
		fmt.Print(`{"documents":[],"failures":[{"url":"https://example.com/failure","error":"page blocked"}]}`)
	case "https://example.com/empty":
		fmt.Print(`{"documents":[{"url":"https://example.com/empty","title":"x","content":"  "}],"failures":[]}`)
	case "https://example.com/large":
		fmt.Print(strings.Repeat("x", 4*1024*1024+1))
	case "https://example.com/cancel":
		time.Sleep(5 * time.Second)
	}
	os.Exit(0)
}

func useFakeWebRouterExtract(t *testing.T) {
	t.Helper()
	useFakeWebRouter(t)
	t.Setenv("WEBROUTER_COMMAND", os.Args[0]+" -test.run=^TestWebRouterExtractHelperProcess$ fake-webrouter-extract")
}

func runReadTool(ctx context.Context, l *LLM, pageURL string) (*LLMToolState, error) {
	arguments, _ := json.Marshal(map[string]string{"url": pageURL})
	state := &LLMToolState{Calls: []LLMToolCall{{ID: "read-1", Name: conf.BuiltinWebReadTool, Arguments: string(arguments)}}}
	return state, state.execute(ctx, l)
}

func TestWebRouterReadTaskDispatcher(t *testing.T) {
	useFakeWebRouterExtract(t)
	state, err := runReadTool(context.Background(), searchTaskAgent(newSearchTask()), " https://example.com/article ")
	if err != nil {
		t.Fatal(err)
	}
	var page utils.WebReadResponse
	if len(state.Results) != 1 || json.Unmarshal([]byte(state.Results[0].Content), &page) != nil {
		t.Fatalf("missing tool result: %+v", state.Results)
	}
	if page.URL != "https://example.com/article" || page.Title != "Example article" ||
		page.Content != "# Example article\n\nThe full page text." || page.Truncated {
		t.Fatalf("unusable page: %+v", page)
	}

	state, _ = runReadTool(context.Background(), searchTaskAgent(newSearchTask()), "https://example.com/long")
	if err := json.Unmarshal([]byte(state.Results[0].Content), &page); err != nil {
		t.Fatal(err)
	}
	if !page.Truncated || len([]rune(page.Content)) != 20000 || !strings.HasPrefix(page.Content, "# Example article") {
		t.Fatalf("long page was not capped: %d runes, truncated %v", len([]rune(page.Content)), page.Truncated)
	}

	state, _ = runReadTool(context.Background(), searchTaskAgent(newSearchTask()), "https://example.com/untitled")
	if err := json.Unmarshal([]byte(state.Results[0].Content), &page); err != nil || page.Title != "https://example.com/untitled" {
		t.Fatalf("untitled page: %v %+v", err, page)
	}
}

func TestWebRouterReadErrors(t *testing.T) {
	useFakeWebRouterExtract(t)
	expected := map[string]string{
		"https://example.com/backend-error": "every keyless backend failed",
		"https://example.com/refused":       "was refused",
		"https://example.com/not-set-up":    "not set up for extract",
		"https://example.com/malformed":     "decode WebRouter extract result",
		"https://example.com/failure":       "page blocked",
		"https://example.com/empty":         "no page text",
		"https://example.com/large":         "exceeds",
	}
	for pageURL, detail := range expected {
		state, err := runReadTool(context.Background(), searchTaskAgent(newSearchTask()), pageURL)
		// a failed read is fed back to the model, which still has the snippets
		if err != nil {
			t.Fatalf("%q returned unexpected error: %v", pageURL, err)
		}
		if len(state.Results) != 1 || !strings.Contains(state.Results[0].Content, "failed") ||
			!strings.Contains(state.Results[0].Content, detail) {
			t.Fatalf("%q did not surface failure as tool result: %+v", pageURL, state.Results)
		}
		if strings.Contains(state.Results[0].Content, "test-key") {
			t.Fatalf("%q leaked an API key into the tool result", pageURL)
		}
	}
}

func TestWebRouterReadRejectsURLsBeforeRunning(t *testing.T) {
	useFakeWebRouterExtract(t)
	t.Setenv("WEBROUTER_COMMAND", "musebot-webrouter-command-that-does-not-exist")
	for _, pageURL := range []string{
		"", "example.com/page", "ftp://example.com/file", "file:///etc/passwd", "javascript:alert(1)",
		"http://localhost:8080/", "http://app.localhost/", "http://printer.local/", "http://metadata.google.internal/",
		"http://intranet/", "http://127.0.0.1/", "http://10.0.0.5/", "http://192.168.1.1/", "http://169.254.169.254/latest",
		"http://[::1]/", "http://0.0.0.0/", "https://user:secret@example.com/", "https://example.com/" + strings.Repeat("a", 2048),
	} {
		state, err := runReadTool(context.Background(), searchTaskAgent(newSearchTask()), pageURL)
		if err != nil {
			t.Fatalf("%q returned unexpected error: %v", pageURL, err)
		}
		if !strings.Contains(state.Results[0].Content, "failed") || strings.Contains(state.Results[0].Content, "pip install") {
			t.Fatalf("%q was not refused before running the command: %+v", pageURL, state.Results)
		}
	}
	// a public URL does reach the command
	state, _ := runReadTool(context.Background(), searchTaskAgent(newSearchTask()), "https://example.com/page")
	if !strings.Contains(state.Results[0].Content, "pip install webrouter") {
		t.Fatalf("public URL did not reach the command: %+v", state.Results)
	}
}

func TestWebReadNeedsWebRouterProvider(t *testing.T) {
	useFakeWebRouterExtract(t)
	for _, provider := range []string{"", "default", "parallel", "sofya", "disabled"} {
		conf.ToolsConfInfo.WebSearchProvider = provider
		state, err := runReadTool(context.Background(), searchTaskAgent(newSearchTask()), "https://example.com/article")
		if err != nil || !strings.Contains(state.Results[0].Content, "needs the webrouter web search provider") {
			t.Fatalf("provider %q ran web_read: %v %+v", provider, err, state.Results)
		}
	}
}

func TestWebSearchAgentGetsWebReadWithWebRouter(t *testing.T) {
	useFakeWebRouterExtract(t)
	conf.RegisterBuiltinTools()
	value, _ := conf.TaskTools.Load(conf.BuiltinWebSearchTool)
	tools := func() []string {
		names := make([]string, 0)
		for _, tool := range newSearchTask().newTaskLLM("research", value.(*conf.AgentInfo), false).OpenAITools {
			names = append(names, tool.Function.Name)
		}
		return names
	}
	if got := tools(); len(got) != 2 || got[1] != conf.BuiltinWebReadTool {
		t.Fatalf("webrouter search agent tools = %v", got)
	}
	conf.ToolsConfInfo.WebSearchProvider = "default"
	if got := tools(); len(got) != 1 || got[0] != conf.BuiltinWebSearchTool {
		t.Fatalf("default search agent tools = %v", got)
	}
}

func TestWebRouterReadCancellation(t *testing.T) {
	useFakeWebRouterExtract(t)
	for _, timeout := range []time.Duration{0, 30 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		started := time.Now()
		_, err := runReadTool(ctx, searchTaskAgent(newSearchTask()), "https://example.com/cancel")
		cancel()
		if err == nil || time.Since(started) > 2*time.Second {
			t.Fatalf("cancellation/timeout not propagated: %v", err)
		}
	}
}

func TestWebRouterReadLive(t *testing.T) {
	if os.Getenv("MUSEBOT_WEBROUTER_LIVE_TEST") != "1" {
		t.Skip("set MUSEBOT_WEBROUTER_LIVE_TEST=1 (and WEBROUTER_COMMAND if webrouter is not on PATH) for live validation")
	}
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = "webrouter"
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
	state, err := runReadTool(context.Background(), searchTaskAgent(newSearchTask()), "https://go.dev/doc/")
	if err != nil {
		t.Fatal(err)
	}
	var page utils.WebReadResponse
	if err := json.Unmarshal([]byte(state.Results[0].Content), &page); err != nil || page.Content == "" {
		t.Fatalf("live read returned no page text: %v %s", err, state.Results[0].Content)
	}
	t.Logf("%s: %d runes, truncated %v", page.Title, len([]rune(page.Content)), page.Truncated)
}
