package llm

import (
	"errors"
	"slices"

	"github.com/yincongcyincong/MuseBot/conf"
)

var hostCodeMCPTools = []string{"browser_run_code", "browser_run_code_unsafe"}

var errHostCodeNeedsAdmin = errors.New("this MCP tool runs code on the bot host and is limited to admin_user_ids")

func (l *LLM) adminCaller() bool {
	if l.Cs != nil && l.Cs.External {
		return false
	}
	return conf.IsAdminUser(l.UserId)
}

func isHostCodeMCPTool(name string) bool {
	return slices.Contains(hostCodeMCPTools, name)
}
