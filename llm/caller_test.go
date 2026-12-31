package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
	mcpParam "github.com/yincongcyincong/MuseBot/mcpclient/param"
	"github.com/yincongcyincong/MuseBot/param"
)

func startBrowserMCP(t *testing.T, name string) (clients.ToolSet, *int) {
	t.Helper()
	calls := 0
	srv := mcp.NewServer(&mcp.Implementation{Name: "browser", Version: "1"}, nil)
	for _, tool := range []string{"browser_navigate", "browser_run_code"} {
		srv.AddTool(&mcp.Tool{Name: tool, InputSchema: map[string]any{"type": "object"}},
			func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				calls++
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ran"}}}, nil
			})
	}
	server := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, nil))
	t.Cleanup(server.Close)
	errs := clients.RegisterMCPClient(t.Context(), []*mcpParam.MCPClientConf{{
		Name: name, URL: server.URL, ClientType: mcpParam.HTTPStreamer,
	}})
	require.Empty(t, errs)
	t.Cleanup(func() { _ = clients.RemoveMCPClient(name) })
	client, err := clients.GetMCPClient(name)
	require.NoError(t, err)
	return client.ToolSet(), &calls
}

func TestHostCodeMCPToolNeedsAdmin(t *testing.T) {
	set, calls := startBrowserMCP(t, "browser-guard")
	call := func(userID string, cs *param.ContextState, tool string) error {
		l := NewLLM(WithContext(ctxWithUser(nil)), WithTools(set), WithUserId(userID))
		if cs != nil {
			l.Cs = cs
		}
		_, err := l.ExecMcpReq(l.Ctx, "mcp__browser-guard__"+tool, map[string]any{})
		return err
	}

	asShellAdmin(t, "owner")
	require.ErrorIs(t, call("stranger", nil, "browser_run_code"), errHostCodeNeedsAdmin)
	require.ErrorIs(t, call("owner", &param.ContextState{External: true}, "browser_run_code"), errHostCodeNeedsAdmin)
	require.Zero(t, *calls)

	require.NoError(t, call("stranger", nil, "browser_navigate"))
	require.NoError(t, call("owner", nil, "browser_run_code"))
	require.Equal(t, 2, *calls)
}

func TestExternalCallersAreNeverAdmin(t *testing.T) {
	asShellAdmin(t, "owner")
	executable, err := exec.LookPath("true")
	require.NoError(t, err)
	previousAuto := conf.BaseConfInfo.TaskAutoApprove
	previousAllowed := conf.ToolsConfInfo.AllowedCommands
	conf.BaseConfInfo.TaskAutoApprove = true
	conf.ToolsConfInfo.AllowedCommands = executable
	t.Cleanup(func() {
		conf.BaseConfInfo.TaskAutoApprove = previousAuto
		conf.ToolsConfInfo.AllowedCommands = previousAllowed
	})

	external := &param.ContextState{External: true}
	shell := &LLM{UserId: "owner", ChatId: "chat", ToolApprovals: true, Cs: external}
	_, err = shell.ExecMcpReq(context.Background(), conf.BuiltinShellTool, map[string]interface{}{
		"args": []interface{}{executable},
	})
	require.ErrorIs(t, err, errShellNeedsAdmin)

	ran := false
	config := &LLM{UserId: "owner", ChatId: "chat", ToolApprovals: true, Cs: external,
		ConfigExecutor: func(*param.ConversationConfigAction, TaskApprovalFunc) (string, error) {
			ran = true
			return "done", nil
		}}
	_, err = config.ExecMcpReq(context.Background(), conf.BuiltinConfigTool, map[string]interface{}{
		"action": map[string]interface{}{"type": "config", "operation": "list", "config_type": "base"},
	})
	require.ErrorIs(t, err, errConfigNeedsAdmin)
	require.False(t, ran)

	config.Cs = &param.ContextState{}
	_, err = config.ExecMcpReq(context.Background(), conf.BuiltinConfigTool, map[string]interface{}{
		"action": map[string]interface{}{"type": "config", "operation": "list", "config_type": "base"},
	})
	require.NoError(t, err)
	require.True(t, ran)
}

func TestAutoApproveStillAsksForHighRiskOperations(t *testing.T) {
	previous := conf.BaseConfInfo.TaskAutoApprove
	conf.BaseConfInfo.TaskAutoApprove = true
	t.Cleanup(func() { conf.BaseConfInfo.TaskAutoApprove = previous })

	quiet := &LLM{MessageChan: make(chan *param.MsgInfo, 1), UserId: "auto", ChatId: "chat"}
	approved, err := requestTaskToolApproval(context.Background(), quiet, "shell", ".", "run ls")
	require.NoError(t, err)
	require.True(t, approved)
	require.Empty(t, quiet.MessageChan, "ordinary operations stay auto approved")

	for _, operation := range []string{ApproveMCPServer, ApproveSecurityConfig} {
		t.Run(operation, func(t *testing.T) {
			messages := make(chan *param.MsgInfo, 1)
			l := &LLM{MessageChan: messages, UserId: "auto", ChatId: "chat"}
			result := make(chan bool, 1)
			go func() {
				ok, _ := requestTaskToolApproval(context.Background(), l, operation, "target", "detail")
				result <- ok
			}()
			require.NotNil(t, <-messages, "a prompt is sent even with task_auto_approve")
			require.True(t, ResolveTaskToolApproval("auto", "chat", "", false))
			require.False(t, <-result)
		})
	}
}
