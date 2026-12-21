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

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

func TestMCPConfigHTTPFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	old := conf.ToolsConfInfo.McpConfPath
	conf.ToolsConfInfo.McpConfPath = &path
	t.Cleanup(func() { conf.ToolsConfInfo.McpConfPath = old })
	run := func(handler http.HandlerFunc, code int) any {
		req := httptest.NewRequestWithContext(context.WithValue(t.Context(), "start_time", time.Now()), "GET", "/?name=absent&disable=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		var result utils.Response
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
		require.Equal(t, code, result.Code)
		return result.Data
	}
	run(GetMCPConf, param.CodeConfigError)
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	run(GetMCPConf, param.CodeConfigError)
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0600))
	require.Equal(t, map[string]any{"mcpServers": nil}, run(GetMCPConf, param.CodeSuccess))
	require.NoError(t, os.WriteFile(path, []byte(`{"mcpServers":{"a":{"command":"example","description":"temp"}}}`), 0600))
	run(DisableMCPConf, param.CodeSuccess)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{\n  \"mcpServers\": {\n    \"a\": {\n      \"command\": \"example\",\n      \"description\": \"temp\"\n    }\n  }\n}\n", string(data))
}

func TestUpdateMCPEmptyConfigRejectsInvalidServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	old := conf.ToolsConfInfo.McpConfPath
	conf.ToolsConfInfo.McpConfPath = &path
	t.Cleanup(func() { conf.ToolsConfInfo.McpConfPath = old })
	for _, initial := range []string{"{}", `{"mcpServers":null}`, `{"mcpServers":{}}`} {
		require.NoError(t, os.WriteFile(path, []byte(initial), 0600))
		ctx := context.WithValue(t.Context(), "start_time", time.Now())
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/mcp/update?name=missing", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		UpdateMCPConf(w, req)
		var response utils.Response
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.Equal(t, param.CodeConfigError, response.Code)
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, initial, string(data))
	}
}
