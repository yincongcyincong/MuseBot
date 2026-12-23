package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type searchRoundTripper func(*http.Request) (*http.Response, error)

func (f searchRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func runSearchTool(ctx context.Context, l *LLM, query string) (*LLMToolState, error) {
	arguments, _ := json.Marshal(map[string]string{"query": query})
	state := &LLMToolState{Calls: []LLMToolCall{{ID: "search-1", Name: conf.BuiltinWebSearchTool, Arguments: string(arguments)}}}
	return state, state.execute(ctx, l)
}

func newSearchTask() *LLMTaskReq {
	ctx := context.WithValue(context.Background(), "user_info", &db.User{LLMConfigRaw: &param.LLMConfig{TxtType: param.OpenAi}})
	return &LLMTaskReq{Ctx: ctx, Cs: new(param.ContextState)}
}

func searchTaskAgent(d *LLMTaskReq) *LLM {
	return d.newTaskLLM("research", &conf.AgentInfo{IsBuiltin: true}, false)
}

func setSearchProvider(t *testing.T, provider string) {
	t.Helper()
	previous := conf.ToolsConfInfo.WebSearchProvider
	conf.ToolsConfInfo.WebSearchProvider = provider
	t.Cleanup(func() { conf.ToolsConfInfo.WebSearchProvider = previous })
}

func testLiveSearch(t *testing.T, provider string) {
	t.Helper()
	setSearchProvider(t, provider)
	requireSearchResults(t, "Go programming language documentation")
}

func requireSearchResults(t *testing.T, query string) utils.WebSearchResponse {
	t.Helper()
	state, err := runSearchTool(t.Context(), searchTaskAgent(newSearchTask()), query)
	if err != nil {
		t.Fatal(err)
	}
	result, err := decodeSearchResults(state.Results, query)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func decodeSearchResults(results []LLMToolResult, query string) (utils.WebSearchResponse, error) {
	var result utils.WebSearchResponse
	if len(results) != 1 || results[0].ID != "search-1" {
		return result, errors.New("expected one search tool result with ID search-1")
	}
	content := results[0].Content
	if strings.HasPrefix(content, "tool "+conf.BuiltinWebSearchTool+" failed:") {
		return result, errors.New(content)
	}
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return result, fmt.Errorf("invalid search response: %w", err)
	}
	if result.Query != query {
		return result, fmt.Errorf("got search query %q, want %q", result.Query, query)
	}
	if len(result.Results) == 0 {
		return result, errors.New("search returned no results")
	}
	for i, item := range result.Results {
		u, err := url.Parse(item.URL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return result, fmt.Errorf("search result %d has an invalid URL", i+1)
		}
	}
	return result, nil
}

func TestDecodeSearchResults(t *testing.T) {
	const valid = `{"query":"go","results":[{"title":"tool web_search failed: troubleshooting","url":"https://example.org"}]}`
	for _, tc := range []struct {
		name    string
		results []LLMToolResult
		wantErr string
	}{
		{"success", []LLMToolResult{{"search-1", valid}}, ""},
		{"missing", nil, "expected one"},
		{"multiple", []LLMToolResult{{"search-1", valid}, {"search-1", valid}}, "expected one"},
		{"wrong ID", []LLMToolResult{{"other", valid}}, "search-1"},
		{"tool failure", []LLMToolResult{{"search-1", "tool web_search failed: HTTP 401"}}, "HTTP 401"},
		{"malformed", []LLMToolResult{{"search-1", "{"}}, "invalid search response"},
		{"wrong query", []LLMToolResult{{"search-1", `{"query":"other","results":[{"url":"https://example.org"}]}`}}, "got search query"},
		{"empty", []LLMToolResult{{"search-1", `{"query":"go","results":[]}`}}, "no results"},
		{"missing URL", []LLMToolResult{{"search-1", `{"query":"go","results":[{}]}`}}, "invalid URL"},
		{"invalid URL", []LLMToolResult{{"search-1", `{"query":"go","results":[{"url":"https://example.org"},{"url":"ftp://example.org"}]}`}}, "invalid URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeSearchResults(tc.results, "go")
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}
