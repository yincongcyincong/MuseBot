package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
)

var errConfigNeedsAdmin = errors.New("the bot_config tool is limited to admin_user_ids")

func (l *LLM) executeTaskConfigTool(ctx context.Context, property map[string]interface{}) (string, error) {
	if l.ConfigExecutor == nil {
		return "", fmt.Errorf("config executor is unavailable in this context")
	}
	if !l.adminCaller() {
		logger.WarnCtx(ctx, "bot_config tool refused for non-admin caller", "userID", l.UserId)
		return "", errConfigNeedsAdmin
	}

	rawActions, ok := configToolActions(property)
	if !ok {
		return "", fmt.Errorf("bot_config requires an action object or an actions array")
	}

	plan, err := param.ParseConversationConfigPlan(string(rawActions))
	if err != nil {
		return "", fmt.Errorf("invalid bot_config action: %w", err)
	}

	results := make([]string, 0, len(plan.Actions))
	failed := false
	approve := func(operation, target, detail string) (bool, error) {
		return requestTaskToolApproval(ctx, l, operation, target, detail)
	}
	for _, action := range plan.Actions {
		logger.InfoCtx(ctx, "task config action", "type", action.Type, "operation", action.Operation,
			"key", action.Key, "path", action.Path)
		result, err := l.ConfigExecutor(action, approve)
		if err != nil {
			logger.ErrorCtx(ctx, "task config action fail", "type", action.Type,
				"operation", action.Operation, "err", err)
			message := fmt.Sprintf("❌ %s %s: %s", action.Type, action.Operation, err.Error())
			if result != "" {
				message += "\n" + result
			}
			results = append(results, message)
			failed = true
			continue
		}
		results = append(results, "✅ "+result)
	}

	joined := strings.Join(results, "\n")
	if failed {
		return "", errors.New(joined)
	}
	return joined, nil
}

func configToolActions(property map[string]interface{}) (json.RawMessage, bool) {
	if actions, ok := property["actions"].([]interface{}); ok {
		data, err := json.Marshal(map[string]interface{}{"actions": actions})
		if err != nil {
			return nil, false
		}
		return data, true
	}
	if action, ok := property["action"].(map[string]interface{}); ok {
		data, err := json.Marshal(map[string]interface{}{"actions": []interface{}{action}})
		if err != nil {
			return nil, false
		}
		return data, true
	}
	if t, _ := property["type"].(string); t != "" {
		if _, operation := property["operation"].(string); operation {
			data, err := json.Marshal(map[string]interface{}{"actions": []interface{}{property}})
			if err != nil {
				return nil, false
			}
			return data, true
		}
	}
	return nil, false
}
