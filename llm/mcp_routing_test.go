package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
	mcpParam "github.com/yincongcyincong/MuseBot/mcpclient/param"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestMCPRoutesSameToolToSelectedServer(t *testing.T) {
	old := conf.BaseConfInfo.UseTools
	t.Cleanup(func() {
		conf.BaseConfInfo.UseTools = old
		conf.RebuildChatToolSets()
	})
	conf.BaseConfInfo.UseTools = true
	for _, name := range []string{"grafana-one", "grafana-two"} {
		srv := mcp.NewServer(&mcp.Implementation{Name: "grafana", Version: "1"}, nil)
		srv.AddTool(&mcp.Tool{Name: "lookup", Description: "Search dashboards", InputSchema: map[string]any{"type": "object"}},
			func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: name}}}, nil
			})
		server := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, nil))
		t.Cleanup(server.Close)
		errs := clients.RegisterMCPClient(t.Context(), []*mcpParam.MCPClientConf{{
			Name: name, Description: "environment for " + name, URL: server.URL, ClientType: mcpParam.HTTPStreamer,
		}})
		require.Empty(t, errs)
		t.Cleanup(func() {
			conf.TaskTools.Delete(name)
			_ = clients.RemoveMCPClient(name)
		})
		conf.InsertTools(name)
	}
	call := func(set clients.ToolSet, key, want string) {
		t.Helper()
		l := NewLLM(WithContext(ctxWithUser(nil)), WithTools(set))
		got, err := l.ExecMcpReq(l.Ctx, key, map[string]any{})
		if want == "" {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
	all := conf.ChatTools()
	require.Len(t, all.OpenAITools, 2)
	for i, tool := range all.OpenAITools {
		key := tool.Function.Name
		require.Equal(t, key, all.DeepseekTools[i].Function.Name)
		require.Equal(t, key, all.VolTools[i].Function.Name)
		require.Equal(t, key, all.GeminiTools[i].FunctionDeclarations[0].Name)
		require.Contains(t, tool.Function.Description, "environment for grafana-")
		require.Contains(t, tool.Function.Description, "Search dashboards")
	}
	call(all, "mcp__grafana-one__lookup", "grafana-one")
	call(all, "mcp__grafana-two__lookup", "grafana-two")
	call(all, "lookup", "")
	call(all, "mcp__missing__lookup", "")

	conf.BaseConfInfo.UseTools = false
	conf.RebuildChatToolSets()
	require.Empty(t, conf.ChatTools().OpenAITools)
	call(all, "mcp__grafana-two__lookup", "grafana-two")
	agent, ok := conf.TaskTools.Load("grafana-one")
	require.True(t, ok)
	selected := agent.(*conf.AgentInfo)
	require.Contains(t, selected.Description, "environment for grafana-one")
	call(selected.ToolSet(), "lookup", "grafana-one")
	call(selected.ToolSet(), "mcp__grafana-two__lookup", "")
}

// Exercise the path shared by /task and /mcp through planning, execution,
// summary and recording. The next planner must see the original question.
func TestTaskFollowUpUsesUserQuestion(t *testing.T) {
	patchConf(t, false, "", 1)
	prev, oldDB := conf.BaseConfInfo, db.DB
	cfg := *prev
	cfg.DBType, cfg.DBConf = "sqlite3", ":memory:"
	cfg.ContextExpireTime = 3600
	conf.BaseConfInfo = &cfg
	db.InitTable()
	db.DB.SetMaxOpenConns(1)
	const user = "mcp-history-test"
	t.Cleanup(func() {
		db.MsgRecord.Delete(user)
		db.DB.Close()
		db.DB, conf.BaseConfInfo = oldDB, prev
	})
	requests := 0
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 3 {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"which dashboard?\"}}]}\n\ndata: [DONE]\n\n")
			return
		}
		content := "need more details"
		if requests == 1 {
			content = `{"plan":[{"name":"grafana-one","description":"list dashboards"}]}`
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, content)
	}))
	defer mock.Close()
	routeProvider(t, param.OpenAi, &fakeProvider{server: mock})
	task := &LLMTaskReq{
		UserId: user, Content: "check grafana-one", Cs: &param.ContextState{UseRecord: true, RecordID: 1},
		Ctx: ctxWithUser(&param.LLMConfig{TxtType: param.OpenAi}),
	}
	require.NoError(t, task.ExecuteTask())
	require.Equal(t, 3, requests)
	next := task.newTaskLLM("payments", nil, false)
	messages := next.LLMClient.(*OpenAIReq).OpenAIMsgs
	require.Len(t, messages, 3)
	require.Equal(t, "check grafana-one", messages[0].Content)
	require.Equal(t, "which dashboard?", messages[1].Content)
	require.Equal(t, "payments", messages[2].Content)
}
