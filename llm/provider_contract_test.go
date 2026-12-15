package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sashabaranov/go-openai"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

// Verify the conversation the provider receives, including the association
// between each tool call and its result on the follow-up request.
func TestOpenAISyncToolReplay(t *testing.T) {
	const inline = `<tool_call>{"name":"bot_config","arguments":{"type":"skill","operation":"list"}}</tool_call>`
	const nativeArgs = `{"action":{"type":"config","operation":"get"}}`
	for _, tc := range []struct {
		name     string
		first    openai.ChatCompletionMessage
		preamble string
		actions  []string
	}{
		{
			name:     "two XML calls",
			first:    openai.ChatCompletionMessage{Content: "before" + inline + "after<tool_call>bot_config\n" + nativeArgs + "</tool_call>"},
			preamble: "beforeafter",
			actions:  []string{"skill list", "config get"},
		},
		{
			name: "native takes precedence over inline",
			first: openai.ChatCompletionMessage{
				Content: inline,
				ToolCalls: []openai.ToolCall{{
					ID:       "native",
					Type:     openai.ToolTypeFunction,
					Function: openai.FunctionCall{Name: "bot_config", Arguments: nativeArgs},
				}},
			},
			preamble: inline,
			actions:  []string{"config get"},
		},
		{
			name:  "malformed XML is ordinary text",
			first: openai.ChatCompletionMessage{Content: "<tool_call>{bad}</tool_call>"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			patchConf(t, false, "", 1)
			requests := make(chan []openai.ChatCompletionMessage, MostLoop+1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req openai.ChatCompletionRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				requests <- req.Messages
				next := openai.ChatCompletionMessage{Content: "answer"}
				if len(req.Messages) == 1 {
					next = tc.first
				}
				next.Role = "assistant"
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(openai.ChatCompletionResponse{Choices: []openai.ChatCompletionChoice{{Message: next}}}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			routeProvider(t, param.OpenAi, &fakeProvider{server: server})
			l := newChatLLM(t)
			var actions []string
			l.ConfigExecutor = func(action *param.ConversationConfigAction, _ TaskApprovalFunc) (string, error) {
				label := action.Type + " " + action.Operation
				actions = append(actions, label)
				if action.Type == "config" {
					return "", fmt.Errorf("access denied")
				}
				return label, nil
			}
			got, err := l.LLMClient.SyncSend(l.Ctx, l)
			require.NoError(t, err)
			require.Equal(t, tc.actions, actions)
			if len(tc.actions) == 0 {
				require.Len(t, requests, 1)
				require.Equal(t, tc.first.Content, got)
				return
			}
			require.Equal(t, "answer", got)
			require.Len(t, requests, 2)
			<-requests
			replay := <-requests
			require.Len(t, replay, 2+len(tc.actions))
			assistant := replay[1]
			require.Equal(t, "assistant", assistant.Role)
			require.Equal(t, tc.preamble, assistant.Content)
			require.Len(t, assistant.ToolCalls, len(tc.actions))
			seen := map[string]bool{}
			for i, call := range assistant.ToolCalls {
				require.NotEmpty(t, call.ID)
				require.False(t, seen[call.ID])
				seen[call.ID] = true
				require.Equal(t, "bot_config", call.Function.Name)
				require.Equal(t, "tool", replay[i+2].Role)
				require.Equal(t, call.ID, replay[i+2].ToolCallID)
				require.Contains(t, replay[i+2].Content, tc.actions[i])
				if tc.actions[i] == "config get" {
					require.Contains(t, replay[i+2].Content, "access denied")
				}
			}
			if len(tc.first.ToolCalls) > 0 {
				require.Equal(t, "native", assistant.ToolCalls[0].ID)
			}
		})
	}
}

func TestOllamaNativeStream(t *testing.T) {
	for _, tc := range []struct {
		name, model, wantModel, body, wantErr string
		status                                int
	}{
		{"native chunks", "custom", "custom", `
{"model":"custom","message":{"role":"assistant","content":"hello "}}
{"model":"custom","message":{"role":"assistant","content":"世界"}}
{"model":"custom","done":true}
{"model":"custom","message":{"content":"ignored"}}
`, "", 200},
		{"malformed event", "", "deepseek-r1", "data: invalid\n", "invalid", 200},
		{"provider error", "", "deepseek-r1", "overloaded" + strings.Repeat(" ", 4096) + "trailing data", "503", 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			patchConf(t, false, "", 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/chat", r.URL.Path)
				var req struct {
					Model  string
					Stream bool
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				assert.Equal(t, tc.wantModel, req.Model)
				assert.True(t, req.Stream)
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			old := conf.BaseConfInfo
			cfg := *old
			cfg.OllamaUrl = server.URL + "/"
			cfg.CustomPath = ""
			cfg.LLMProxy = ""
			cfg.Powered = "fixture"
			conf.BaseConfInfo = &cfg
			t.Cleanup(func() { conf.BaseConfInfo = old })
			ctx := context.WithValue(t.Context(), "user_info", &db.User{LLMConfigRaw: &param.LLMConfig{TxtType: param.Ollama, TxtModel: tc.model}})
			l := NewLLM(WithContext(ctx))
			l.MessageChan = make(chan *param.MsgInfo, 8)
			l.LLMClient.GetMessage("user", "hello")
			l.LLMClient.GetModel(l)
			err := l.LLMClient.Send(ctx, l)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Empty(t, l.MessageChan)
				if tc.status == 503 {
					require.ErrorContains(t, err, "overloaded")
					require.NotContains(t, err.Error(), "trailing data")
				}
				return
			}
			require.NoError(t, err)
			require.Equal(t, "hello 世界", l.WholeContent)
			require.Len(t, l.MessageChan, 1)
			require.Equal(t, "hello 世界\n\nfixture", (<-l.MessageChan).Content)
		})
	}
}
