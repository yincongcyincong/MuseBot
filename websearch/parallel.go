package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const parallelSearchURL = "https://search.parallel.ai/mcp"

// Session belongs to one research run, independently of MCP connections.
// Sharing it between the run's agents keeps retries and follow-up searches together.
type Session struct {
	once sync.Once
	id   string
}

// NewSession reuses an existing research identifier. A zero-value Session
// generates its own ID on first use.
func NewSession(id string) *Session {
	s := new(Session)
	s.once.Do(func() { s.id = id })
	return s
}

func (s *Session) ID() string {
	s.once.Do(func() { s.id = uuid.NewString() })
	return s.id
}

// parallelSearchTransport attaches the identifying User-Agent to every request;
// the search endpoint is a plain anonymous MCP server, no auth headers needed.
type parallelSearchTransport struct {
	base http.RoundTripper
}

func (t parallelSearchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("User-Agent", "MuseBot/ParallelSearch")
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(clone)
}

func parallelSearch(ctx context.Context, req Request) ([]Result, error) {
	if req.Session == nil {
		return nil, fmt.Errorf("web search session is not initialized")
	}
	query, sessionID := req.Query, req.Session.ID()
	if sessionID == "" {
		return nil, fmt.Errorf("web search session is required")
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "MuseBot", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: parallelSearchURL,
		HTTPClient: &http.Client{
			Timeout:   timeout,
			Transport: parallelSearchTransport{},
		},
		// one-shot tool call: no server-initiated messages are wanted, and
		// skipping the standalone SSE stream avoids a dangling GET per search
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("initialize Parallel search: %w", err)
	}
	defer session.Close()

	found, err := parallelSearchExposes(ctx, session, "web_search")
	if err != nil {
		return nil, fmt.Errorf("discover Parallel search: %w", err)
	}
	if !found {
		return nil, fmt.Errorf("Parallel MCP server does not expose web_search")
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "web_search",
		Arguments: map[string]interface{}{
			"objective": query, "search_queries": []string{query}, "session_id": sessionID,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("Parallel web search: %w", err)
	}
	if result.IsError {
		return nil, fmt.Errorf("Parallel web search returned an error: %s", parallelSearchText(result))
	}
	return parseParallelSearch(parallelSearchText(result))
}

// parallelSearchExposes walks the server's tool list (with pagination) looking
// for the given tool name.
func parallelSearchExposes(ctx context.Context, session *mcp.ClientSession, name string) (bool, error) {
	found := false
	for cursor := ""; ; {
		tools, err := session.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			return false, err
		}
		for _, tool := range tools.Tools {
			if tool.Name == name {
				found = true
			}
		}
		if tools.NextCursor == "" {
			return found, nil
		}
		cursor = tools.NextCursor
	}
}

func parallelSearchText(result *mcp.CallToolResult) string {
	var text strings.Builder
	if result == nil {
		return ""
	}
	for _, content := range result.Content {
		if part, ok := content.(*mcp.TextContent); ok {
			text.WriteString(part.Text)
		}
	}
	return text.String()
}

func parseParallelSearch(content string) ([]Result, error) {
	if len(content) > maxBytes {
		return nil, fmt.Errorf("Parallel search response exceeds %d bytes", maxBytes)
	}
	var response struct {
		Results []struct {
			Title    string   `json:"title"`
			URL      string   `json:"url"`
			Excerpts []string `json:"excerpts"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(content), &response); err != nil {
		return nil, fmt.Errorf("decode Parallel search results: %w", err)
	}
	items := make([]Result, 0, len(response.Results))
	for _, item := range response.Results {
		items = append(items, Result{Title: item.Title, URL: item.URL, Snippet: strings.Join(item.Excerpts, "\n\n")})
	}
	return apiResults("Parallel", items)
}
