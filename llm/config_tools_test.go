package llm

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestExecuteTaskConfigToolSurfacesActionFailure(t *testing.T) {
	asShellAdmin(t, "owner")
	l := &LLM{UserId: "owner", ConfigExecutor: func(action *param.ConversationConfigAction,
		approve TaskApprovalFunc) (string, error) {
		return "", fmt.Errorf("configuration actions require an administrator user")
	}}

	content, err := l.executeTaskConfigTool(context.Background(), map[string]interface{}{
		"action": map[string]interface{}{"type": "skill", "operation": "list"},
	})
	assert.Error(t, err)
	assert.Empty(t, content)
	assert.Contains(t, err.Error(), "❌ skill list")
	assert.Contains(t, err.Error(), "administrator user")
}

func TestExecuteTaskConfigToolMixedActions(t *testing.T) {
	asShellAdmin(t, "owner")
	l := &LLM{UserId: "owner", ConfigExecutor: func(action *param.ConversationConfigAction,
		approve TaskApprovalFunc) (string, error) {
		if action.Operation == "delete" {
			return "", fmt.Errorf("not found")
		}
		return "done " + action.Operation, nil
	}}

	_, err := l.executeTaskConfigTool(context.Background(), map[string]interface{}{
		"actions": []interface{}{
			map[string]interface{}{"type": "config", "operation": "get"},
			map[string]interface{}{"type": "skill", "operation": "delete"},
		},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "✅ done get")
	assert.Contains(t, err.Error(), "❌ skill delete: not found")
}

func TestExecuteTaskConfigToolAllActionsSucceed(t *testing.T) {
	asShellAdmin(t, "owner")
	l := &LLM{UserId: "owner", ConfigExecutor: func(action *param.ConversationConfigAction,
		approve TaskApprovalFunc) (string, error) {
		return "ok", nil
	}}

	content, err := l.executeTaskConfigTool(context.Background(), map[string]interface{}{
		"action": map[string]interface{}{"type": "config", "operation": "get"},
	})
	assert.NoError(t, err)
	assert.Equal(t, "✅ ok", content)
}
