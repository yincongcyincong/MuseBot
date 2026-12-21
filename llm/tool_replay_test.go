package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestProviderToolReplay(t *testing.T) {
	for _, tc := range []struct {
		provider string
		stream   bool
	}{
		{param.OpenAi, true}, {param.OpenAi, false},
		{param.Ollama, true}, {param.Ollama, false},
	} {
		t.Run(fmt.Sprintf("%s/stream=%t", tc.provider, tc.stream), func(t *testing.T) {
			patchConf(t, false, "", 1)
			prev := conf.BaseConfInfo.OllamaUrl
			t.Cleanup(func() { conf.BaseConfInfo.OllamaUrl = prev })
			type message struct {
				Role, Content string
				CallID        string                `json:"tool_call_id"`
				Calls         []struct{ ID string } `json:"tool_calls"`
			}
			type request struct {
				Model    string
				Stream   bool
				Messages []message
			}
			requests := make(chan request, MostLoop)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body request
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				requests <- body

				delta := `{"content":"done"}`
				if len(body.Messages) == 1 {
					delta = `{"content":"before","tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"lookup","arguments":"{"}}]}`
				}
				if !tc.stream {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"id":"resp","choices":[{"message":%s}],"usage":{"total_tokens":5}}`, delta)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":%s}],\"usage\":{\"total_tokens\":5}}\n\ndata: [DONE]\n\n", delta)
			}))
			defer server.Close()
			conf.BaseConfInfo.OllamaUrl = server.URL + "/"
			conf.BaseConfInfo.CustomUrl = server.URL
			ctx := context.WithValue(t.Context(), "user_info", &db.User{LLMConfigRaw: &param.LLMConfig{TxtType: tc.provider}})
			l := NewLLM(WithContext(ctx), WithModel("test"))
			l.LLMClient.GetMessage("user", "hi")
			if tc.stream {
				require.NoError(t, l.LLMClient.Send(ctx, l))
				require.Equal(t, "beforedone", l.WholeContent)
			} else {
				result, err := l.LLMClient.SyncSend(ctx, l)
				require.NoError(t, err)
				require.Equal(t, "done", result)
			}
			require.Equal(t, 2, l.LoopNum)
			require.Len(t, requests, 2)
			first, second := <-requests, <-requests
			for _, req := range []request{first, second} {
				require.Equal(t, "test", req.Model)
				require.Equal(t, tc.stream, req.Stream)
			}
			require.Equal(t, []message{{Role: "user", Content: "hi"}}, first.Messages)
			replay := second.Messages
			require.Len(t, replay, 3)
			require.Equal(t, first.Messages[0], replay[0])
			require.Equal(t, "assistant", replay[1].Role)
			require.Equal(t, "before", replay[1].Content)
			require.Len(t, replay[1].Calls, 1)
			require.Equal(t, "c1", replay[1].Calls[0].ID)
			require.Equal(t, "tool", replay[2].Role)
			require.Equal(t, "c1", replay[2].CallID)
			require.Contains(t, replay[2].Content, "invalid arguments")
			require.Equal(t, 10, l.Cs.Token)
		})
	}
}
