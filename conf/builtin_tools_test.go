package conf

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuiltinToolProviderContracts(t *testing.T) {
	previous := ToolsConfInfo
	t.Cleanup(func() { ToolsConfInfo = previous })
	ToolsConfInfo = &ToolsConf{WebSearchProvider: "default"}
	required := map[string][]string{
		"shell":      {"args"},
		"web_search": {"query"},
		"bot_config": {"type", "operation"},
	}
	for name := range required {
		prev, ok := TaskTools.Load(name)
		t.Cleanup(func() {
			if ok {
				TaskTools.Store(name, prev)
			} else {
				TaskTools.Delete(name)
			}
		})
	}
	RegisterBuiltinTools()
	for name, want := range required {
		t.Run(name, func(t *testing.T) {
			entry, ok := TaskTools.Load(name)
			require.True(t, ok)
			agent := entry.(*AgentInfo)
			require.True(t, agent.IsBuiltin)
			require.True(t, IsBuiltinTool(name))
			tools := agent.ToolSet()
			require.Len(t, tools.DeepseekTools, 1)
			require.Len(t, tools.VolTools, 1)
			require.Len(t, tools.OpenAITools, 1)
			require.Len(t, tools.GeminiTools, 1)
			require.Len(t, tools.GeminiTools[0].FunctionDeclarations, 1)
			for provider, fn := range map[string]any{
				"deepseek": tools.DeepseekTools[0].Function,
				"openai":   tools.OpenAITools[0].Function,
				"vol":      tools.VolTools[0].Function,
				"gemini":   tools.GeminiTools[0].FunctionDeclarations[0],
			} {
				var declaration struct {
					Name       string
					Parameters struct {
						Required   []string
						Properties map[string]any
					}
				}
				wire, err := json.Marshal(fn)
				require.NoError(t, err, provider)
				require.NoError(t, json.Unmarshal(wire, &declaration), provider)
				require.Equal(t, name, declaration.Name, provider)
				require.ElementsMatch(t, want, declaration.Parameters.Required, provider)
				for _, key := range want {
					require.Contains(t, declaration.Parameters.Properties, key, provider)
				}
			}
		})
	}
}
