package conf

import (
	"flag"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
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
	for _, provider := range []string{"", "default", "parallel", "outcrawl", "specstream", "keenable", "sofya", "searchapi", "serpapi", "tinyfish", "contextdev", "olostep", "webrouter", "disabled"} {
		ToolsConfInfo = &ToolsConf{WebSearchProvider: provider}
		t.Setenv("WEB_SEARCH_PROVIDER", "")
		EnvToolsConf()
		if ToolsConfInfo.WebSearchProvider != provider {
			t.Fatalf("saved provider %q changed to %q", provider, ToolsConfInfo.WebSearchProvider)
		}
	}
	for value, want := range map[string][2]bool{
		"tinyfish,webrouter": {true, true},
		"tinyfish,olostep":   {true, false},
		"disabled":           {false, false},
		"tinyfish,unknown":   {false, false},
	} {
		ToolsConfInfo = &ToolsConf{WebSearchProvider: value}
		if WebSearchEnabled() != want[0] || WebReadEnabled() != want[1] {
			t.Fatalf("%q: search %v read %v", value, WebSearchEnabled(), WebReadEnabled())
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
	old := chatTools.Load()
	BaseConfInfo.UseTools = true
	defer func() {
		BaseConfInfo.UseTools = oldUseTools
		chatTools.Store(old)
		TaskTools.Delete("test_mcp_server")
		TaskTools.Delete("test_builtin")
		TaskTools.Delete("test_skill")
	}()

	TaskTools.Store("test_mcp_server", &AgentInfo{
		Tools: clients.CompileTools([]*mcp.Tool{{Name: "rebuild_demo_tool"}}),
	})
	TaskTools.Store("test_builtin", &AgentInfo{
		IsBuiltin: true,
		Tools:     clients.CompileTools([]*mcp.Tool{{Name: "rebuild_builtin_tool"}}),
	})
	TaskTools.Store("test_skill", &AgentInfo{
		IsSkill: true,
		Tools:   clients.CompileTools([]*mcp.Tool{{Name: "rebuild_skill_tool"}}),
	})

	countTool := func(name string) int {
		n := 0
		for _, tool := range ChatTools().OpenAITools {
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

	before := ChatTools()
	BaseConfInfo.UseTools = false
	RebuildChatToolSets()
	after := ChatTools()
	if len(after.DeepseekTools)+len(after.OpenAITools)+len(after.VolTools)+len(after.GeminiTools) != 0 {
		t.Fatal("disabling chat tools should clear all providers")
	}
	if len(before.DeepseekTools) == 0 || len(before.VolTools) == 0 || len(before.GeminiTools) == 0 || len(before.OpenAITools) == 0 {
		t.Fatal("rebuild invalidated the prior tool snapshot")
	}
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
	if !IsBuiltinTool(BuiltinWebReadTool) {
		t.Fatal("web_read must be reserved for the built-in search agent")
	}
	if _, ok := TaskTools.Load(BuiltinWebReadTool); ok {
		t.Fatal("web_read must not be a standalone agent")
	}
	names := func(info clients.ToolSet) []string {
		list := make([]string, 0)
		for _, tool := range info.OpenAITools {
			list = append(list, tool.Function.Name)
		}
		return list
	}

	ToolsConfInfo = &ToolsConf{WebSearchProvider: " WebRouter "}
	merged := searchAgent.ToolSet()
	if got := names(merged); len(got) != 2 || got[0] != BuiltinWebSearchTool || got[1] != BuiltinWebReadTool ||
		len(merged.DeepseekTools) != 2 || len(merged.VolTools) != 2 || len(merged.GeminiTools) != 2 {
		t.Fatalf("webrouter search agent tools = %v", got)
	}
	if len(searchAgent.Tools.OpenAITools) != 1 {
		t.Fatal("ToolSet changed the registered agent")
	}
	shell, _ := TaskTools.Load(BuiltinShellTool)
	if len(shell.(*AgentInfo).ToolSet().OpenAITools) != 1 || len((*AgentInfo)(nil).ToolSet().OpenAITools) != 0 {
		t.Fatal("web_read was added to another agent")
	}
	for _, provider := range []string{"", "default", "parallel", "sofya", "disabled"} {
		ToolsConfInfo = &ToolsConf{WebSearchProvider: provider}
		if got := names(searchAgent.ToolSet()); len(got) != 1 || got[0] != BuiltinWebSearchTool {
			t.Fatalf("provider %q search agent tools = %v", provider, got)
		}
	}
}

func TestSkillPathDefaults(t *testing.T) {
	previous, flags := ToolsConfInfo, flag.CommandLine
	t.Cleanup(func() { ToolsConfInfo, flag.CommandLine = previous, flags })
	flag.CommandLine = flag.NewFlagSet("skills", flag.ContinueOnError)
	ToolsConfInfo = new(ToolsConf)
	InitToolsConf()
	want := GetAbsPath("data/skills")
	if got := *ToolsConfInfo.SkillPath; got != want {
		t.Fatalf("flag default = %q, want %q", got, want)
	}
	ToolsConfInfo = new(ToolsConf)
	applyToolsDefaults()
	if got := *ToolsConfInfo.SkillPath; got != want {
		t.Fatalf("fallback = %q, want %q", got, want)
	}
	legacy := GetAbsPath("conf/skills")
	ToolsConfInfo.SkillPath = &legacy
	applyToolsDefaults()
	if *ToolsConfInfo.SkillPath != GetAbsPath("conf/skills") {
		t.Fatal("explicit legacy directory was overridden")
	}
}
