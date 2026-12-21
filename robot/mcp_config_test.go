package robot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	mcpParam "github.com/yincongcyincong/MuseBot/mcpclient/param"
)

func TestConversationMCPConfigFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mcp.json")
	old := conf.ToolsConfInfo.McpConfPath
	conf.ToolsConfInfo.McpConfPath = &path
	t.Cleanup(func() { conf.ToolsConfInfo.McpConfPath = old })
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0600))
	config, err := readMCPConfig()
	require.NoError(t, err)
	require.NotNil(t, config.McpServers)
	config.McpServers["a"] = &mcpParam.MCPConfig{Command: "example", Description: "temp"}
	require.NoError(t, writeMCPConfig(config))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{\n  \"mcpServers\": {\n    \"a\": {\n      \"command\": \"example\",\n      \"description\": \"temp\"\n    }\n  }\n}", string(data))
}
