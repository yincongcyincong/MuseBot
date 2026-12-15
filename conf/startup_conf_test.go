package conf

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStartupConfigPrecedence(t *testing.T) {
	for _, scenario := range []string{"persisted", "environment", "environment-file", "flag-file"} {
		t.Run(scenario, func(t *testing.T) {
			name := "startup-" + filepath.Base(t.TempDir())
			fixture := map[string]any{
				"base": map[string]any{
					"bot_name": name, "openai_token": "old-test-token", "character": "saved-character",
					"is_streaming": true, "send_mcp_media_to_llm": true, "enable_webhook": false,
					"allowed_user_ids":  map[string]bool{"old-user": true},
					"allowed_group_ids": map[string]bool{"old-group": true},
					"admin_user_ids":    map[string]bool{"old-admin": true},
				},
				"audio":    map[string]any{"tts_type": "saved-tts"},
				"llm":      map[string]any{"temperature": 0.4, "stop": []string{"saved-stop"}},
				"photo":    map[string]any{"width": 512},
				"video":    map[string]any{"duration": 5},
				"rag":      map[string]any{"chunk_size": 500},
				"register": map[string]any{"type": "saved-register"},
				"tools":    map[string]any{"web_search_provider": "disabled"},
			}
			data, err := json.Marshal(fixture)
			if err != nil {
				t.Fatal(err)
			}
			persistedPath := getSaveConf(map[string]string{"bot_name": name})
			if err := os.WriteFile(persistedPath, data, 0600); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Remove(persistedPath) })
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(executable, "-test.run=^TestStartupConfigHelper$")
			// Isolate startup from credentials and unrelated configuration in
			// the developer's shell. InitConf runs before any service starts.
			cmd.Env = []string{"MUSEBOT_STARTUP_HELPER=" + scenario, "MUSEBOT_FIXTURE_NAME=" + name}
			if scenario == "environment" {
				cmd.Env = append(cmd.Env,
					"OPENAI_TOKEN=new-test-token", "IS_STREAMING=false",
					"SEND_MCP_MEDIA_TO_LLM=false", "ENABLE_WEBHOOK=true",
					"ALLOWED_USER_IDS=new-user", "ALLOWED_GROUP_IDS=new-group", "ADMIN_USER_IDS=new-admin",
					"TTS_TYPE=env-tts", "TEMPERATURE=0.8", "STOP=new-stop",
					"WIDTH=640", "DURATION=10", "CHUNK_SIZE=700",
					"REGISTER_TYPE=env-register", "WEB_SEARCH_PROVIDER=parallel")
			}
			if scenario == "environment-file" || scenario == "flag-file" {
				path := filepath.Join(t.TempDir(), "explicit.json")
				if err := os.WriteFile(path, []byte(`{"base":{"openai_token":"file-test-token"}}`), 0600); err != nil {
					t.Fatal(err)
				}
				cmd.Env = append(cmd.Env, "MUSEBOT_FIXTURE_FILE="+path)
				if scenario == "environment-file" {
					cmd.Env = append(cmd.Env, "CONFIG="+path)
				}
			}
			output, err := cmd.CombinedOutput()
			if err != nil {
				// The child environment contains only synthetic credentials.
				t.Fatalf("startup regression failed: %v\n%s", err, output)
			}
			saved, err := os.ReadFile(persistedPath)
			if err != nil {
				t.Fatal(err)
			}
			var sections map[string]map[string]any
			if err := json.Unmarshal(saved, &sections); err != nil {
				t.Fatal(err)
			}
			for key := range fixture {
				if len(sections[key]) == 0 {
					t.Errorf("missing saved section %s", key)
				}
			}
			if sections["llm"]["max_tokens"] != float64(2048) {
				t.Error("default model settings were not persisted")
			}
			if scenario == "environment" && sections["tools"]["web_search_provider"] != "parallel" {
				t.Error("environment overrides were not persisted")
			}
		})
	}
}

func TestStartupConfigHelper(t *testing.T) {
	scenario := os.Getenv("MUSEBOT_STARTUP_HELPER")
	if scenario == "" {
		return
	}
	os.Args = []string{os.Args[0], "-bot_name=" + os.Getenv("MUSEBOT_FIXTURE_NAME")}
	if scenario == "flag-file" {
		os.Args = append(os.Args, "-conf="+os.Getenv("MUSEBOT_FIXTURE_FILE"))
	}
	InitConf()
	if LLMConfInfo.MaxTokens != 2048 {
		t.Errorf("missing persisted field did not retain default: max_tokens=%d", LLMConfInfo.MaxTokens)
	}
	switch scenario {
	case "persisted":
		if BaseConfInfo.OpenAIToken != "old-test-token" || !BaseConfInfo.IsStreaming ||
			BaseConfInfo.Character != "saved-character" || !reflect.DeepEqual(LLMConfInfo.Stop, []string{"saved-stop"}) {
			t.Error("startup changed saved fields without an override")
		}
	case "environment":
		if BaseConfInfo.OpenAIToken != "new-test-token" || BaseConfInfo.IsStreaming ||
			BaseConfInfo.SendMcpMediaToLLM || !BaseConfInfo.EnableWebhook || BaseConfInfo.Character != "saved-character" {
			t.Error("base environment overrides or retained values are incorrect")
		}
		if !reflect.DeepEqual(BaseConfInfo.AllowedUserIds, map[string]bool{"new-user": true}) ||
			!reflect.DeepEqual(BaseConfInfo.AllowedGroupIds, map[string]bool{"new-group": true}) ||
			!reflect.DeepEqual(BaseConfInfo.AdminUserIds, map[string]bool{"new-admin": true}) {
			t.Error("environment identity lists did not replace saved lists")
		}
		if AudioConfInfo.TTSType != "env-tts" || LLMConfInfo.Temperature != 0.8 ||
			!reflect.DeepEqual(LLMConfInfo.Stop, []string{"new-stop"}) ||
			PhotoConfInfo.Width != 640 || VideoConfInfo.Duration != 10 ||
			RagConfInfo.ChunkSize != 700 || RegisterConfInfo.Type != "env-register" ||
			ToolsConfInfo.WebSearchProvider != "parallel" {
			t.Error("section environment overrides did not take effect")
		}
	case "environment-file", "flag-file":
		if BaseConfInfo.OpenAIToken != "file-test-token" || BaseConfInfo.Character != "" {
			t.Error("explicit config file did not replace implicit persisted config")
		}
	}
}
