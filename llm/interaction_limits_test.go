package llm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestSyncToolRoundsStopAtLimit(t *testing.T) {
	for _, provider := range []string{"openai", "ollama"} {
		t.Run(provider, func(t *testing.T) {
			patchConf(t, false, "", 2)
			hits := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				message := map[string]any{"role": "assistant", "content": "done"}
				// A finite fixture also makes a missing limit fail promptly.
				if hits <= MostLoop+1 {
					message = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{
						"id": fmt.Sprintf("call_%d", hits), "type": "function",
						"function": map[string]any{"name": "missing_test_tool", "arguments": "{}"},
					}}}
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id": "test-response", "object": "chat.completion", "created": 1, "model": "test-model",
					"choices": []any{map[string]any{"index": 0, "message": message, "finish_reason": "tool_calls"}},
				})
			}))
			defer server.Close()
			routeProvider(t, param.OpenAi, &fakeProvider{server: server})
			l := newChatLLM(t)
			l.MessageChan = nil
			if provider == "ollama" {
				previousURL := conf.BaseConfInfo.OllamaUrl
				conf.BaseConfInfo.OllamaUrl = server.URL + "/"
				t.Cleanup(func() { conf.BaseConfInfo.OllamaUrl = previousURL })
				db.GetCtxUserInfo(l.Ctx).LLMConfigRaw.TxtType = param.Ollama
				l.LLMClient = &OllamaReq{}
			}
			require.ErrorIs(t, l.sendWithFailover(), errTooManyLoops)
			assert.Equal(t, MostLoop, hits)
		})
	}
}

func TestStreamRetriesOnlyBeforeContent(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(fmt.Sprintf("partial=%v", partial), func(t *testing.T) {
			patchConf(t, true, param.Gemini, 2)
			conf.BaseConfInfo.IsStreaming = true
			backup := newFakeProvider(t, http.StatusOK)
			routeProvider(t, param.Gemini, backup)
			hits := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				w.Header().Set("Content-Type", "text/event-stream")
				if hits == 1 {
					if partial {
						fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
					}
					fmt.Fprint(w, "data: invalid\n\n")
					return
				}
				fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
			}))
			defer server.Close()
			routeProvider(t, param.OpenAi, &fakeProvider{server: server})
			l := newChatLLM(t)
			l.MessageChan = nil
			l.HTTPMsgChan = make(chan string, 4)
			err := l.sendWithFailover()
			if partial {
				require.Error(t, err)
				assert.Equal(t, 1, hits)
				assert.Equal(t, "partial", l.WholeContent)
				assert.Equal(t, 1, len(l.HTTPMsgChan))
			} else {
				require.NoError(t, err)
				assert.Equal(t, 2, hits)
				assert.Equal(t, "ok", l.WholeContent)
			}
			assert.Zero(t, backup.hits)
		})
	}
}
