package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

func TestMCPServerMutation(t *testing.T) {
	const initial = `{"mcpServers":{"target":{"command":"example","args":["--test"]},"other":{"command":"other","env":{"MODE":"demo"}}}}`
	const disabled = `{"mcpServers":{"target":{"command":"example","args":["--test"],"disabled":true},"other":{"command":"other","env":{"MODE":"demo"}}}}`
	const deleted = `{"mcpServers":{"other":{"command":"other","env":{"MODE":"demo"}}}}`
	for _, tc := range []struct {
		name       string
		handler    http.HandlerFunc
		path, body string
		code       int
		want       string
	}{
		{"disable", DisableMCPConf, "/mcp/disable?name=target&disable=1", "", param.CodeSuccess, disabled},
		{"delete", DeleteMCPConf, "/mcp/delete?name=target", "", param.CodeSuccess, deleted},
		{"bad JSON", UpdateMCPConf, "/mcp/update?name=target", "{", param.CodeParamError, initial},
		{"unknown transport", UpdateMCPConf, "/mcp/update?name=target", `{"type":"unsupported"}`, param.CodeConfigError, initial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "mcp.json")
			require.NoError(t, os.WriteFile(path, []byte(initial), 0600))
			oldPath, oldUse := conf.ToolsConfInfo.McpConfPath, conf.BaseConfInfo.UseTools
			conf.ToolsConfInfo.McpConfPath, conf.BaseConfInfo.UseTools = &path, true
			t.Cleanup(func() {
				conf.ToolsConfInfo.McpConfPath, conf.BaseConfInfo.UseTools = oldPath, oldUse
				conf.RebuildChatToolSets()
			})
			for _, name := range []string{"target", "other"} {
				agent := &conf.AgentInfo{Tools: clients.CompileTools([]*mcp.Tool{{Name: name}})}
				prev, existed := conf.TaskTools.Swap(name, agent)
				t.Cleanup(func() {
					if existed {
						conf.TaskTools.Store(name, prev)
					} else {
						conf.TaskTools.Delete(name)
					}
				})
			}
			conf.RebuildChatToolSets()
			before := conf.ChatTools()
			method := http.MethodGet
			if tc.body != "" {
				method = http.MethodPost
			}
			req := httptest.NewRequestWithContext(context.WithValue(t.Context(), "start_time", time.Now()), method, tc.path, strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			tc.handler(w, req)
			var response utils.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			require.Equal(t, tc.code, response.Code)
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(data))
			_, hasTarget := conf.TaskTools.Load("target")
			require.Equal(t, tc.code != param.CodeSuccess, hasTarget)
			_, hasOther := conf.TaskTools.Load("other")
			require.True(t, hasOther)
			// In-flight model requests retain the original tools while new requests see the change.
			names := func(set clients.ToolSet) []string {
				var result []string
				for _, tool := range set.OpenAITools {
					result = append(result, tool.Function.Name)
				}
				return result
			}
			require.Contains(t, names(before), "target")
			after := names(conf.ChatTools())
			require.Contains(t, after, "other")
			if tc.code == param.CodeSuccess {
				require.NotContains(t, after, "target")
			} else {
				require.Contains(t, after, "target")
			}
		})
	}
}
