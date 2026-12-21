package clients

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/mcpclient/param"
)

func TestMCPAliasBoundaries(t *testing.T) {
	seen := map[string]bool{}
	for _, tc := range []struct{ server, tool string }{
		{"grafana-one", "search"},
		{"grafana.one", "search"},
		{"grafana__one", "search"},
		{"grafana", "one__search"},
		{"环境一", "dashboard.search"},
		{"环境二", "dashboard.search"},
		{"long", strings.Repeat("x", 70) + "a"},
		{"long", strings.Repeat("x", 70) + "b"},
	} {
		original := &mcp.Tool{Name: tc.tool, Description: "query"}
		client := &MCPClient{Conf: &param.MCPClientConf{Name: tc.server, Headers: map[string]string{"Authorization": "secret"}}, tools: []*mcp.Tool{original}}
		set := client.ToolSet()
		fn := set.OpenAITools[0].Function
		require.Regexp(t, "^[a-zA-Z0-9_-]{1,64}$", fn.Name)
		require.NotContains(t, seen, fn.Name)
		seen[fn.Name] = true
		require.Equal(t, fn.Name, client.ToolSet().OpenAITools[0].Function.Name)
		require.NotContains(t, fn.Description, "secret")
		require.Equal(t, tc.tool, original.Name)
		require.Equal(t, "query", original.Description)
		got, name, err := set.ResolveMCPTool(fn.Name)
		require.NoError(t, err)
		require.Same(t, client, got)
		require.Equal(t, tc.tool, name)
	}
}

func TestMCPDuplicateToolCannotFallBackToAnotherServer(t *testing.T) {
	first := registerInMemoryClient(t, "first")
	registerInMemoryClient(t, "second")
	_, err := GetMCPClientByToolName("echo")
	require.ErrorContains(t, err, "ambiguous")
	set := first.ToolSet()
	require.NoError(t, RemoveMCPClient("first"))
	client, name, err := set.ResolveMCPTool("mcp__first__echo")
	require.NoError(t, err)
	require.Same(t, first, client)
	_, err = client.ExecTools(t.Context(), name, map[string]any{"msg": "test"})
	require.Error(t, err)
}
