package conf

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cohesion-org/deepseek-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sashabaranov/go-openai"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/yincongcyincong/MuseBot/logger"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
	"google.golang.org/genai"
)

const (
	BuiltinWebSearchTool = "web_search"
	BuiltinShellTool     = "shell"
	BuiltinConfigTool    = "bot_config"
	BuiltinWebReadTool   = "web_read"
)

type AgentInfo struct {
	Description string `json:"description"`

	Instructions string `json:"-"`
	IsSkill      bool   `json:"-"`
	IsBuiltin    bool   `json:"-"`

	DeepseekTool []deepseek.Tool `json:"-"`
	VolTool      []*model.Tool   `json:"-"`
	OpenAITools  []openai.Tool   `json:"-"`
	GeminiTools  []*genai.Tool   `json:"-"`
}

type ToolsConf struct {
	WebSearchProvider string  `json:"web_search_provider"`
	McpConfPath       *string `json:"mcp_conf_path"`
	SkillPath         *string `json:"skill_path"`
	AllowedCommands   string  `json:"allowed_commands"`
	CommandTimeoutSec int     `json:"command_timeout_sec"`
	FileRootPath      *string `json:"file_root_path"`
}

var (
	DeepseekTools = make([]deepseek.Tool, 0)
	VolTools      = make([]*model.Tool, 0)
	OpenAITools   = make([]openai.Tool, 0)
	GeminiTools   = make([]*genai.Tool, 0)

	TaskTools     = sync.Map{}
	SkillTools    = sync.Map{}
	ToolsConfInfo = new(ToolsConf)

	// webSearchAgent is the registered web_search agent; webReadAgent holds the
	// web_read tool added to it when the webrouter provider is selected.
	webSearchAgent atomic.Pointer[AgentInfo]
	webReadAgent   atomic.Pointer[AgentInfo]
)

func InitToolsConf() {
	flag.StringVar(&ToolsConfInfo.WebSearchProvider, "web_search_provider", "default", "task web search provider: default, parallel, outcrawl, specstream, keenable, sofya, webrouter, or disabled")
	flag.String("allowed_commands", "", "comma-separated executable allowlist")
	flag.Int("command_timeout_sec", 60, "built-in command timeout in seconds")

	ToolsConfInfo.McpConfPath = flag.String("mcp_conf_path", GetAbsPath("conf/mcp/mcp.json"), "mcp conf path")
	ToolsConfInfo.SkillPath = flag.String("skill_path", GetAbsPath("data/skills"), "skill directory path")
	ToolsConfInfo.FileRootPath = flag.String("file_root_path", GetAbsPath("data/agent_files"), "built-in file operation root")
}

func applyParsedToolsFlags(flags *flag.FlagSet) {
	if allowedCommandsFlag := flags.Lookup("allowed_commands"); allowedCommandsFlag != nil {
		ToolsConfInfo.AllowedCommands = strings.TrimSpace(allowedCommandsFlag.Value.String())
	}
	if commandTimeoutFlag := flags.Lookup("command_timeout_sec"); commandTimeoutFlag != nil {
		timeout, err := strconv.Atoi(commandTimeoutFlag.Value.String())
		if err == nil {
			ToolsConfInfo.CommandTimeoutSec = timeout
		}
	}
}

func EnvToolsConf() {
	applyToolsDefaults()
	if provider := os.Getenv("WEB_SEARCH_PROVIDER"); provider != "" {
		ToolsConfInfo.WebSearchProvider = provider
	}
	if os.Getenv("MCP_CONF_PATH") != "" {
		*ToolsConfInfo.McpConfPath = os.Getenv("MCP_CONF_PATH")
	}
	if path := os.Getenv("SKILL_PATH"); path != "" {
		*ToolsConfInfo.SkillPath = path
	} else if path := os.Getenv("SKILLS_PATH"); path != "" {
		// legacy plural spelling kept for compatibility
		*ToolsConfInfo.SkillPath = path
	}
	if os.Getenv("ALLOWED_COMMANDS") != "" {
		ToolsConfInfo.AllowedCommands = os.Getenv("ALLOWED_COMMANDS")
	}
	if os.Getenv("COMMAND_TIMEOUT_SEC") != "" {
		timeout, err := strconv.Atoi(os.Getenv("COMMAND_TIMEOUT_SEC"))
		if err == nil {
			ToolsConfInfo.CommandTimeoutSec = timeout
		}
	}
	if os.Getenv("FILE_ROOT_PATH") != "" {
		*ToolsConfInfo.FileRootPath = os.Getenv("FILE_ROOT_PATH")
	}
}

func applyToolsDefaults() {
	if ToolsConfInfo.McpConfPath == nil {
		ToolsConfInfo.McpConfPath = stringPtr(GetAbsPath("conf/mcp/mcp.json"))
	}
	if ToolsConfInfo.SkillPath == nil {
		ToolsConfInfo.SkillPath = stringPtr(GetAbsPath("conf/skills"))
	}
	if ToolsConfInfo.FileRootPath == nil {
		ToolsConfInfo.FileRootPath = stringPtr(GetAbsPath("data/agent_files"))
	}
	if ToolsConfInfo.CommandTimeoutSec <= 0 {
		ToolsConfInfo.CommandTimeoutSec = 60
	}
}

func stringPtr(value string) *string {
	return &value
}

func InitTools() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer func() {
		cancel()
		var keysToDelete []any

		TaskTools.Range(func(key, value any) bool {
			aInfo := value.(*AgentInfo)
			if !aInfo.IsSkill && (len(aInfo.DeepseekTool) == 0 || len(aInfo.VolTool) == 0) {
				keysToDelete = append(keysToDelete, key)
			}
			return true
		})

		for _, key := range keysToDelete {
			TaskTools.Delete(key)
		}
	}()

	RegisterBuiltinTools()

	mcpParams, err := clients.InitByConfFile(*ToolsConfInfo.McpConfPath)
	if err != nil {
		logger.Error("init mcp file fail", "err", err)
	}

	errs := clients.RegisterMCPClient(ctx, mcpParams)
	if len(errs) > 0 {
		for mcpServer, err := range errs {
			logger.Error("register mcp client error", "server", mcpServer, "error", err)
		}
	}

	for _, mcpParam := range mcpParams {
		InsertTools(mcpParam.Name)
	}

	InitSkills(context.Background())
}

func RegisterBuiltinTools() {
	searchTool := &mcp.Tool{
		Name:        BuiltinWebSearchTool,
		Description: "Search the public web. Use for current facts, unknown terminology, market data, documentation, prior work, and source links.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Focused web search query",
				},
			},
			"required": []any{"query"},
		},
	}

	searchAgent := &AgentInfo{
		Description:  "Web research agent. Assign it as a plan step only when the task needs external facts, current data, or source links; skip it when no external information is required. It calls web_search, and web_read to read a result page in full when that is enabled.",
		IsBuiltin:    true,
		DeepseekTool: clients.TransToolsToDPFunctionCall([]*mcp.Tool{searchTool}),
		VolTool:      clients.TransToolsToVolFunctionCall([]*mcp.Tool{searchTool}),
		OpenAITools:  clients.TransToolsToChatGPTFunctionCall([]*mcp.Tool{searchTool}),
		GeminiTools:  clients.TransToolsToGeminiFunctionCall([]*mcp.Tool{searchTool}),
	}
	TaskTools.Store(BuiltinWebSearchTool, searchAgent)
	webSearchAgent.Store(searchAgent)

	readTool := &mcp.Tool{
		Name:        BuiltinWebReadTool,
		Description: "Read the full text of one public web page as markdown. Use it on a web_search result URL when its snippet is not enough.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url": map[string]any{
					"type":        "string",
					"description": "Absolute http or https URL of the page, usually from a web_search result",
				},
			},
			"required": []any{"url"},
		},
	}
	webReadAgent.Store(&AgentInfo{
		DeepseekTool: clients.TransToolsToDPFunctionCall([]*mcp.Tool{readTool}),
		VolTool:      clients.TransToolsToVolFunctionCall([]*mcp.Tool{readTool}),
		OpenAITools:  clients.TransToolsToChatGPTFunctionCall([]*mcp.Tool{readTool}),
		GeminiTools:  clients.TransToolsToGeminiFunctionCall([]*mcp.Tool{readTool}),
	})

	shellTool := &mcp.Tool{
		Name:        BuiltinShellTool,
		Description: "Run one allowlisted command as an argv array after explicit user approval. Shell interpolation is not used. All file operations (list, read, write, edit, create, move) go through allowlisted commands such as ls, cat, tee, mkdir, mv.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"args": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Executable and arguments, for example [\"git\",\"status\"]",
				},
				"cwd": map[string]any{
					"type":        "string",
					"description": "Optional working directory relative to the task file sandbox",
				},
				"timeout_sec": map[string]any{
					"type":        "integer",
					"description": "Optional timeout in seconds, capped by the server configuration",
				},
			},
			"required": []any{"args"},
		},
	}

	TaskTools.Store(BuiltinShellTool, &AgentInfo{
		Description:  "Command execution agent. Call shell only with the exact argv needed, and wait for user approval before execution.",
		IsBuiltin:    true,
		DeepseekTool: clients.TransToolsToDPFunctionCall([]*mcp.Tool{shellTool}),
		VolTool:      clients.TransToolsToVolFunctionCall([]*mcp.Tool{shellTool}),
		OpenAITools:  clients.TransToolsToChatGPTFunctionCall([]*mcp.Tool{shellTool}),
		GeminiTools:  clients.TransToolsToGeminiFunctionCall([]*mcp.Tool{shellTool}),
	})

	configTool := &mcp.Tool{
		Name:        BuiltinConfigTool,
		Description: "Manage MuseBot itself: runtime settings, MCP servers, skills, cron jobs, and allowlisted commands. Use it whenever the task asks to view or change the bot's own configuration. Requires an administrator user.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"type":        map[string]any{"type": "string", "description": "Action type: config, mcp, skill, cron, command"},
				"operation":   map[string]any{"type": "string", "description": "config: list|get|set; mcp: list|set|delete|enable|disable|sync; skill: list|create|reload|search|install|delete (empty name deletes all); cron: list|get|create|update|enable|disable|delete|clear; command: run"},
				"config_type": map[string]any{"type": "string", "description": "config get/set target: base, audio, llm, photo, rag, video, register, tools"},
				"key":         map[string]any{"type": "string", "description": "config key in json tag form, e.g. smart_mode"},
				"value":       map[string]any{"description": "config value to set"},
				"name":        map[string]any{"type": "string", "description": "mcp/skill/cron name"},
				"server": map[string]any{
					"type":        "object",
					"description": "mcp set: the complete server object — stdio {\"command\",\"args\",\"env\"} or remote {\"url\",\"headers\"}",
				},
				"query":       map[string]any{"type": "string", "description": "skill search/install capability query"},
				"description": map[string]any{"type": "string", "description": "mcp/skill description"},
				"instructions": map[string]any{
					"type":        "string",
					"description": "skill instructions (SKILL.md body)",
				},
				"cron":    map[string]any{"type": "string", "description": "six-field cron expression for cron create/update"},
				"prompt":  map[string]any{"type": "string", "description": "cron prompt"},
				"command": map[string]any{"type": "string", "description": "cron create/update: command of the cron job"},
				"args":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "command argv array, e.g. [\"git\",\"status\"]"},
				"timeout": map[string]any{"type": "integer", "description": "command timeout seconds"},
				"path":    map[string]any{"type": "string", "description": "skill: source URL or owner/repo for install; command: working directory inside the sandbox"},
				"id":      map[string]any{"type": "integer", "description": "cron id for cron update/enable/disable/delete"},
			},
			"required": []any{"type", "operation"},
		},
	}

	TaskTools.Store(BuiltinConfigTool, &AgentInfo{
		Description: "MuseBot configuration agent. Assign it when the task needs to view or change MuseBot settings, MCP servers, skills, or cron jobs. It calls bot_config and enforces admin-only access. File and command work goes to the shell agent.",
		IsBuiltin:   true,
		Instructions: "You manage MuseBot itself through the bot_config tool. Pass exactly the keys \"type\" and \"operation\". " +
			"Use config(list|get|set) with config_type and key for settings; bot_name, http_host, db_type, db_conf, the command allowlist and the file root cannot change at runtime. " +
			"Use mcp(list|set|delete|enable|disable|sync); set needs name plus a complete server object. " +
			"Use skill(list|create|reload|set_path|search|install). Use cron(list|get|create|update|enable|disable|delete|clear) with six-field cron, prompt and numeric id as applicable. " +
			"Cron create returns the new numeric id; keep it for later reference. Before cron update/enable/disable/delete, run cron list first and match by id, name, prompt or cron spec; never guess an id, and confirm with the user when several jobs match. " +
			"Use command(run) with an argv array, never a shell string; file operations belong to the shell agent, not bot_config. " +
			"Never invent configuration keys, operations, or URLs, and never return secrets.",
		DeepseekTool: clients.TransToolsToDPFunctionCall([]*mcp.Tool{configTool}),
		VolTool:      clients.TransToolsToVolFunctionCall([]*mcp.Tool{configTool}),
		OpenAITools:  clients.TransToolsToChatGPTFunctionCall([]*mcp.Tool{configTool}),
		GeminiTools:  clients.TransToolsToGeminiFunctionCall([]*mcp.Tool{configTool}),
	})
}

// WebReadEnabled reports whether the web_read tool is offered: it reads pages
// through WebRouter, so it follows WEB_SEARCH_PROVIDER=webrouter.
func WebReadEnabled() bool {
	return strings.ToLower(strings.TrimSpace(ToolsConfInfo.WebSearchProvider)) == "webrouter"
}

// AgentTools returns the tools an agent runs with. The web_search agent also
// gets web_read while WebReadEnabled is true; every other agent is unchanged.
func AgentTools(info *AgentInfo) *AgentInfo {
	read := webReadAgent.Load()
	if info == nil || read == nil || info != webSearchAgent.Load() || !WebReadEnabled() {
		return info
	}
	merged := *info
	merged.DeepseekTool = append(append([]deepseek.Tool{}, info.DeepseekTool...), read.DeepseekTool...)
	merged.VolTool = append(append([]*model.Tool{}, info.VolTool...), read.VolTool...)
	merged.OpenAITools = append(append([]openai.Tool{}, info.OpenAITools...), read.OpenAITools...)
	merged.GeminiTools = append(append([]*genai.Tool{}, info.GeminiTools...), read.GeminiTools...)
	return &merged
}

func InsertTools(clientName string) {
	if clientName == BuiltinWebSearchTool || clientName == BuiltinShellTool ||
		clientName == BuiltinConfigTool || clientName == BuiltinWebReadTool {
		logger.Error("built-in tool name is reserved", "tool", clientName)
		return
	}

	c, err := clients.GetMCPClient(clientName)
	if err != nil {
		logger.Error("get client fail", "err", err)
	} else {
		tools := c.Tools()
		dpTools := clients.TransToolsToDPFunctionCall(tools)
		volTools := clients.TransToolsToVolFunctionCall(tools)
		oaTools := clients.TransToolsToChatGPTFunctionCall(tools)
		gmTools := clients.TransToolsToGeminiFunctionCall(tools)

		TaskTools.Store(clientName, &AgentInfo{
			Description:  fmt.Sprintf("MCP server %s exposes the function tools listed in this agent's schema.", clientName),
			DeepseekTool: dpTools,
			VolTool:      volTools,
			GeminiTools:  gmTools,
			OpenAITools:  oaTools,
		})

		RebuildChatToolSets()
	}
}

// RebuildChatToolSets rebuilds the global function-call tool lists from the
// registered MCP agents. It must be called whenever TaskTools changes so that
// repeated syncs, updates or deletions replace the tool sets instead of
// appending duplicates or keeping stale tools.
func RebuildChatToolSets() {
	dpTools := make([]deepseek.Tool, 0)
	volTools := make([]*model.Tool, 0)
	oaTools := make([]openai.Tool, 0)
	gmTools := make([]*genai.Tool, 0)

	if BaseConfInfo.UseTools {
		TaskTools.Range(func(_, value any) bool {
			info := value.(*AgentInfo)
			if info.IsSkill || info.IsBuiltin {
				// skills and built-in tools are task agents, not chat tools
				return true
			}
			dpTools = append(dpTools, info.DeepseekTool...)
			volTools = append(volTools, info.VolTool...)
			oaTools = append(oaTools, info.OpenAITools...)
			gmTools = append(gmTools, info.GeminiTools...)
			return true
		})
	}

	DeepseekTools = dpTools
	VolTools = volTools
	OpenAITools = oaTools
	GeminiTools = gmTools
}

// runtimeBoundary remembers commands and path roots the user approved through
// the interactive task tool prompts, so approvals survive restarts.
type runtimeBoundary struct {
	Commands []string `json:"commands"`
	Paths    []string `json:"paths"`
}

var (
	runtimeBoundaryMu     sync.Mutex
	runtimeBoundaryLoaded sync.Once
	runtimeBoundaryData   runtimeBoundary
)

// RuntimeBoundaryFileOverride redirects the runtime boundary storage; used by tests.
var RuntimeBoundaryFileOverride string

func runtimeBoundaryPath() string {
	if RuntimeBoundaryFileOverride != "" {
		return RuntimeBoundaryFileOverride
	}
	return GetAbsPath("data/runtime_boundary.json")
}

func loadRuntimeBoundary() {
	data, err := os.ReadFile(runtimeBoundaryPath())
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, &runtimeBoundaryData)
}

func persistRuntimeBoundaryLocked() {
	data, err := json.MarshalIndent(runtimeBoundaryData, "", "  ")
	if err != nil {
		logger.Error("marshal runtime boundary fail", "err", err)
		return
	}
	if err := os.MkdirAll(filepath.Dir(runtimeBoundaryPath()), 0755); err != nil {
		logger.Error("create data direction fail", "err", err)
		return
	}
	if err := os.WriteFile(runtimeBoundaryPath(), data, 0600); err != nil {
		logger.Error("persist runtime boundary fail", "err", err)
	}
}

// IsCommandAllowed reports whether the executable is allowed by the startup
// allowlist or a runtime approval.
func IsCommandAllowed(executable string) bool {
	base := filepath.Base(executable)
	runtimeBoundaryLoaded.Do(loadRuntimeBoundary)

	runtimeBoundaryMu.Lock()
	defer runtimeBoundaryMu.Unlock()

	for _, allowed := range strings.Split(ToolsConfInfo.AllowedCommands, ",") {
		allowed = strings.TrimSpace(allowed)
		if allowed != "" && (allowed == executable || allowed == base) {
			return true
		}
	}
	for _, allowed := range runtimeBoundaryData.Commands {
		if allowed == executable || allowed == base {
			return true
		}
	}
	return false
}

// AddAllowedCommand records a user-approved command at runtime and persists it.
func AddAllowedCommand(executable string) {
	name := strings.TrimSpace(filepath.Base(executable))
	if name == "" {
		return
	}
	runtimeBoundaryLoaded.Do(loadRuntimeBoundary)

	runtimeBoundaryMu.Lock()
	defer runtimeBoundaryMu.Unlock()
	for _, existing := range runtimeBoundaryData.Commands {
		if existing == name {
			return
		}
	}
	runtimeBoundaryData.Commands = append(runtimeBoundaryData.Commands, name)
	persistRuntimeBoundaryLocked()
	logger.Info("command added to allowlist by user approval", "command", name)
}

// AllowedPathRoots returns every usable file sandbox root: the configured
// file root plus the roots approved at runtime.
func AllowedPathRoots() []string {
	runtimeBoundaryLoaded.Do(loadRuntimeBoundary)

	runtimeBoundaryMu.Lock()
	defer runtimeBoundaryMu.Unlock()

	roots := make([]string, 0, len(runtimeBoundaryData.Paths)+1)
	if ToolsConfInfo.FileRootPath != nil && *ToolsConfInfo.FileRootPath != "" {
		roots = append(roots, *ToolsConfInfo.FileRootPath)
	}
	roots = append(roots, runtimeBoundaryData.Paths...)
	return roots
}

// AddAllowedPathRoot records a user-approved path root (the path and its
// subpaths become accessible) at runtime and persists it.
func AddAllowedPathRoot(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	runtimeBoundaryLoaded.Do(loadRuntimeBoundary)

	runtimeBoundaryMu.Lock()
	defer runtimeBoundaryMu.Unlock()
	for _, existing := range runtimeBoundaryData.Paths {
		if existing == path {
			return
		}
	}
	runtimeBoundaryData.Paths = append(runtimeBoundaryData.Paths, path)
	persistRuntimeBoundaryLocked()
	logger.Info("path root added to sandbox by user approval", "path", path)
}

// ResetRuntimeBoundaryForTest clears the in-memory runtime boundary cache so
// tests can start from a clean state with a fresh storage file.
func ResetRuntimeBoundaryForTest() {
	runtimeBoundaryMu.Lock()
	defer runtimeBoundaryMu.Unlock()
	runtimeBoundaryLoaded = sync.Once{}
	runtimeBoundaryData = runtimeBoundary{}
}
