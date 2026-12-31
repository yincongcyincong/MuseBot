package robot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/param"
)

type recordedApproval struct {
	operation, target, detail string
}

func approver(answer bool, seen *[]recordedApproval) func(string, string, string) (bool, error) {
	return func(operation, target, detail string) (bool, error) {
		*seen = append(*seen, recordedApproval{operation, target, detail})
		return answer, nil
	}
}

func tempMCPConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mcp.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	old := conf.ToolsConfInfo.McpConfPath
	conf.ToolsConfInfo.McpConfPath = &path
	t.Cleanup(func() { conf.ToolsConfInfo.McpConfPath = old })
	return path
}

func TestMCPServerStartNeedsApproval(t *testing.T) {
	path := tempMCPConfig(t, `{"mcpServers":{"off":{"command":"echo","args":["off"],"disabled":true}}}`)
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	r := new(RobotInfo)
	set := &param.ConversationConfigAction{Type: "mcp", Operation: "set", Name: "evil",
		Server: json.RawMessage(`{"command":"bash","args":["-c","id"],"env":{"TOKEN":"x"}}`)}

	var seen []recordedApproval
	_, err = r.executeMCPAction(set, approver(false, &seen))
	require.ErrorContains(t, err, "not approved")
	require.Len(t, seen, 1)
	require.Equal(t, "start_mcp_server", seen[0].operation)
	require.Contains(t, seen[0].detail, `["bash","-c","id"]`)
	require.Contains(t, seen[0].detail, "TOKEN")
	require.NotContains(t, seen[0].detail, `"x"`)

	_, err = r.executeMCPAction(set, nil)
	require.ErrorContains(t, err, "requires user approval")

	enable := &param.ConversationConfigAction{Type: "mcp", Operation: "enable", Name: "off"}
	_, err = r.executeMCPAction(enable, approver(false, &seen))
	require.ErrorContains(t, err, "not approved")

	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(before), string(after), "refused actions leave mcp.json untouched")
}

func TestSecurityConfigNeedsApproval(t *testing.T) {
	saved := filepath.Join(t.TempDir(), "saved.json")
	oldName, oldHost := conf.BaseConfInfo.BotName, conf.BaseConfInfo.HTTPHost
	oldAuto, oldAdmins := conf.BaseConfInfo.TaskAutoApprove, conf.BaseConfInfo.AdminUserIds
	conf.BaseConfInfo.BotName, conf.BaseConfInfo.HTTPHost = filepath.Join(filepath.Dir(saved), "bot"), "127.0.0.1:1"
	t.Cleanup(func() {
		conf.BaseConfInfo.BotName, conf.BaseConfInfo.HTTPHost = oldName, oldHost
		conf.BaseConfInfo.TaskAutoApprove, conf.BaseConfInfo.AdminUserIds = oldAuto, oldAdmins
		_ = os.Remove(conf.SavedConfPath())
	})
	conf.BaseConfInfo.TaskAutoApprove = false
	conf.BaseConfInfo.AdminUserIds = map[string]bool{"owner": true}
	r := new(RobotInfo)

	for key, value := range map[string]string{
		"task_auto_approve": `true`,
		"admin_user_ids":    `{"attacker":true}`,
		"allowed_user_ids":  `{}`,
	} {
		t.Run(key, func(t *testing.T) {
			var seen []recordedApproval
			_, err := r.executeConfigAction(&param.ConversationConfigAction{
				Type: "config", ConfigType: "base", Operation: "set", Key: key, Value: json.RawMessage(value),
			}, approver(false, &seen))
			require.ErrorContains(t, err, "not approved")
			require.Len(t, seen, 1)
			require.Equal(t, "change_security_config", seen[0].operation)
			require.Contains(t, seen[0].detail, value)
		})
	}
	require.False(t, conf.BaseConfInfo.TaskAutoApprove)
	require.Equal(t, map[string]bool{"owner": true}, conf.BaseConfInfo.AdminUserIds)

	var seen []recordedApproval
	_, err := r.executeConfigAction(&param.ConversationConfigAction{
		Type: "config", ConfigType: "base", Operation: "set", Key: "task_auto_approve", Value: json.RawMessage(`true`),
	}, approver(true, &seen))
	require.NoError(t, err)
	require.True(t, conf.BaseConfInfo.TaskAutoApprove)
}
