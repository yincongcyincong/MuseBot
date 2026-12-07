package conf

import (
	"flag"
	"testing"

	"github.com/sashabaranov/go-openai"
)

func TestApplyParsedToolsFlags(t *testing.T) {
	oldToolsConf := ToolsConfInfo
	ToolsConfInfo = new(ToolsConf)
	defer func() {
		ToolsConfInfo = oldToolsConf
	}()

	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.String("allowed_commands", "", "comma-separated executable allowlist")
	flags.Int("command_timeout_sec", 60, "built-in command timeout in seconds")
	if err := flags.Parse([]string{"-allowed_commands", " git,ls ", "-command_timeout_sec", "30"}); err != nil {
		t.Fatal(err)
	}

	applyParsedToolsFlags(flags)

	if ToolsConfInfo.AllowedCommands != "git,ls" {
		t.Errorf("AllowedCommands = %q", ToolsConfInfo.AllowedCommands)
	}
	if ToolsConfInfo.CommandTimeoutSec != 30 {
		t.Errorf("CommandTimeoutSec = %d", ToolsConfInfo.CommandTimeoutSec)
	}
}

func TestWebSearchProviderConfiguration(t *testing.T) {
	previous := ToolsConfInfo
	t.Cleanup(func() { ToolsConfInfo = previous })
	for _, provider := range []string{"", "default", "parallel", "outcrawl", "specstream", "keenable", "sofya", "webrouter", "disabled"} {
		ToolsConfInfo = &ToolsConf{WebSearchProvider: provider}
		t.Setenv("WEB_SEARCH_PROVIDER", "")
		EnvToolsConf()
		if ToolsConfInfo.WebSearchProvider != provider {
			t.Fatalf("saved provider %q changed to %q", provider, ToolsConfInfo.WebSearchProvider)
		}
	}
	t.Setenv("WEB_SEARCH_PROVIDER", "parallel")
	EnvToolsConf()
	if ToolsConfInfo.WebSearchProvider != "parallel" {
		t.Fatal("environment did not override saved provider")
	}
	previousFlags := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet("search", flag.ContinueOnError)
	t.Cleanup(func() { flag.CommandLine = previousFlags })
	InitToolsConf()
	if err := flag.CommandLine.Parse([]string{"-web_search_provider=disabled"}); err != nil {
		t.Fatal(err)
	}
	if ToolsConfInfo.WebSearchProvider != "disabled" {
		t.Fatal("provider flag was not applied")
	}
}

func TestEnvToolsConfAppliesDefaultsAndEnvironment(t *testing.T) {
	t.Setenv("MCP_CONF_PATH", "/tmp/mcp.json")
	t.Setenv("SKILLS_PATH", "/tmp/skills")
	t.Setenv("ALLOWED_COMMANDS", "git,ls")
	t.Setenv("COMMAND_TIMEOUT_SEC", "30")
	t.Setenv("FILE_ROOT_PATH", "/tmp/agent-files")

	oldToolsConf := ToolsConfInfo
	ToolsConfInfo = new(ToolsConf)
	defer func() {
		ToolsConfInfo = oldToolsConf
	}()

	EnvToolsConf()

	if *ToolsConfInfo.McpConfPath != "/tmp/mcp.json" {
		t.Errorf("McpConfPath = %q", *ToolsConfInfo.McpConfPath)
	}
	if *ToolsConfInfo.SkillPath != "/tmp/skills" {
		t.Errorf("SkillPath = %q", *ToolsConfInfo.SkillPath)
	}
	if ToolsConfInfo.AllowedCommands != "git,ls" {
		t.Errorf("AllowedCommands = %q", ToolsConfInfo.AllowedCommands)
	}
	if ToolsConfInfo.CommandTimeoutSec != 30 {
		t.Errorf("CommandTimeoutSec = %d", ToolsConfInfo.CommandTimeoutSec)
	}
	if *ToolsConfInfo.FileRootPath != "/tmp/agent-files" {
		t.Errorf("FileRootPath = %q", *ToolsConfInfo.FileRootPath)
	}
}

func TestEnvToolsConfDefaultsMissingFileRoot(t *testing.T) {
	oldToolsConf := ToolsConfInfo
	ToolsConfInfo = new(ToolsConf)
	defer func() {
		ToolsConfInfo = oldToolsConf
	}()

	EnvToolsConf()

	if ToolsConfInfo.FileRootPath == nil || *ToolsConfInfo.FileRootPath == "" {
		t.Fatal("expected a non-empty default file root")
	}
	if ToolsConfInfo.CommandTimeoutSec != 60 {
		t.Errorf("CommandTimeoutSec = %d, want 60", ToolsConfInfo.CommandTimeoutSec)
	}
}

func TestRebuildChatToolSetsIsIdempotent(t *testing.T) {
	oldUseTools := BaseConfInfo.UseTools
	oldDeepseekTools := DeepseekTools
	oldVolTools := VolTools
	oldOpenAITools := OpenAITools
	oldGeminiTools := GeminiTools
	BaseConfInfo.UseTools = true
	defer func() {
		BaseConfInfo.UseTools = oldUseTools
		DeepseekTools = oldDeepseekTools
		VolTools = oldVolTools
		OpenAITools = oldOpenAITools
		GeminiTools = oldGeminiTools
		TaskTools.Delete("test_mcp_server")
		TaskTools.Delete(BuiltinWebSearchTool)
		TaskTools.Delete("test_skill")
	}()

	TaskTools.Store("test_mcp_server", &AgentInfo{
		OpenAITools: []openai.Tool{{
			Type:     openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{Name: "rebuild_demo_tool"},
		}},
	})
	TaskTools.Store(BuiltinWebSearchTool, &AgentInfo{
		IsBuiltin: true,
		OpenAITools: []openai.Tool{{
			Type:     openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{Name: "rebuild_builtin_tool"},
		}},
	})
	TaskTools.Store("test_skill", &AgentInfo{
		IsSkill: true,
		OpenAITools: []openai.Tool{{
			Type:     openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{Name: "rebuild_skill_tool"},
		}},
	})

	countTool := func(name string) int {
		n := 0
		for _, tool := range OpenAITools {
			if tool.Function != nil && tool.Function.Name == name {
				n++
			}
		}
		return n
	}

	RebuildChatToolSets()
	RebuildChatToolSets()

	if got := countTool("rebuild_demo_tool"); got != 1 {
		t.Errorf("MCP tool appears %d times after repeated rebuilds, want 1", got)
	}
	if got := countTool("rebuild_builtin_tool"); got != 0 {
		t.Errorf("built-in agent leaked into chat tools %d times, want 0", got)
	}
	if got := countTool("rebuild_skill_tool"); got != 0 {
		t.Errorf("skill agent leaked into chat tools %d times, want 0", got)
	}

	BaseConfInfo.UseTools = false
	RebuildChatToolSets()
	if got := countTool("rebuild_demo_tool"); got != 0 {
		t.Errorf("tools kept after UseTools disabled: %d, want 0", got)
	}
}

func TestWebReadToolFollowsWebRouterProvider(t *testing.T) {
	previous := ToolsConfInfo
	t.Cleanup(func() { ToolsConfInfo = previous })
	RegisterBuiltinTools()
	value, _ := TaskTools.Load(BuiltinWebSearchTool)
	searchAgent := value.(*AgentInfo)
	names := func(info *AgentInfo) []string {
		list := make([]string, 0)
		for _, tool := range info.OpenAITools {
			list = append(list, tool.Function.Name)
		}
		return list
	}

	ToolsConfInfo = &ToolsConf{WebSearchProvider: " WebRouter "}
	merged := AgentTools(searchAgent)
	if got := names(merged); len(got) != 2 || got[0] != BuiltinWebSearchTool || got[1] != BuiltinWebReadTool ||
		len(merged.DeepseekTool) != 2 || len(merged.VolTool) != 2 || len(merged.GeminiTools) != 2 {
		t.Fatalf("webrouter search agent tools = %v", got)
	}
	if len(searchAgent.OpenAITools) != 1 {
		t.Fatal("AgentTools changed the registered agent")
	}
	shell, _ := TaskTools.Load(BuiltinShellTool)
	if AgentTools(shell.(*AgentInfo)) != shell.(*AgentInfo) || AgentTools(nil) != nil {
		t.Fatal("web_read was added to another agent")
	}
	for _, provider := range []string{"", "default", "parallel", "sofya", "disabled"} {
		ToolsConfInfo = &ToolsConf{WebSearchProvider: provider}
		if got := names(AgentTools(searchAgent)); len(got) != 1 || got[0] != BuiltinWebSearchTool {
			t.Fatalf("provider %q search agent tools = %v", provider, got)
		}
	}
}
