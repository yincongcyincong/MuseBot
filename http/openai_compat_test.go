package http

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

const openAITestKey = "sk-musebot-test-0123456789"

type fakeUpstream struct {
	mu       sync.Mutex
	requests []openai.ChatCompletionRequest
	auth     []string
	status   int
}

func (f *fakeUpstream) last() openai.ChatCompletionRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests[len(f.requests)-1]
}

func useFakeUpstream(t *testing.T) *fakeUpstream {
	t.Helper()
	fake := &fakeUpstream{status: http.StatusOK}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openai.ChatCompletionRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		fake.mu.Lock()
		fake.requests = append(fake.requests, req)
		fake.auth = append(fake.auth, r.Header.Get("Authorization"))
		status := fake.status
		fake.mu.Unlock()
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":{"message":"upstream secret detail"}}`))
			return
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, part := range []string{"Hel", "lo"} {
				_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", part)
			}
			_, _ = fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":4,\"completion_tokens\":3,\"total_tokens\":7}}\n\n")
			_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "Hello"}}},
			"usage":   map[string]int{"prompt_tokens": 3, "completion_tokens": 2, "total_tokens": 5},
		})
	}))
	t.Cleanup(server.Close)

	base := *conf.BaseConfInfo
	t.Cleanup(func() { *conf.BaseConfInfo = base })
	conf.BaseConfInfo.OpenAIAPIKeys = "client:" + openAITestKey
	conf.BaseConfInfo.DeepseekToken = "upstream-token"
	conf.BaseConfInfo.CustomUrl = server.URL
	conf.BaseConfInfo.DefaultModel = ""
	conf.BaseConfInfo.Character = "{{.username}} system prompt"
	conf.BaseConfInfo.IsStreaming = false
	conf.BaseConfInfo.EnableFailover = false
	conf.BaseConfInfo.LLMRetryTimes = 1
	conf.BaseConfInfo.TokenPerUser = 0
	conf.BaseConfInfo.MaxUserChat = 2
	return fake
}

func openAIRequest(t *testing.T, method, path, body, key string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "203.0.113.9:4000"
	if key != "" {
		r.Header.Set("Authorization", "Bearer "+key)
	}
	w := httptest.NewRecorder()
	newHTTPHandler().ServeHTTP(w, r)
	return w
}

func decodeOpenAIError(t *testing.T, w *httptest.ResponseRecorder) openAIError {
	t.Helper()
	var body openAIErrorBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("error response is not OpenAI shaped: %s", w.Body.String())
	}
	return body.Error
}

func TestOpenAIChatCompletion(t *testing.T) {
	fake := useFakeUpstream(t)
	w := openAIRequest(t, http.MethodPost, "/v1/chat/completions",
		`{"model":"deepseek-chat","messages":[{"role":"system","content":"be brief"},{"role":"user","content":"hi"},{"role":"assistant","content":"hey"},{"role":"user","content":"again"}]}`, openAITestKey)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var resp openai.ChatCompletionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Object != "chat.completion" || !strings.HasPrefix(resp.ID, "chatcmpl-") || resp.Model != "deepseek-chat" ||
		len(resp.Choices) != 1 || resp.Choices[0].Message.Content != "Hello" || resp.Choices[0].FinishReason != openai.FinishReasonStop ||
		resp.Usage != (openai.Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5}) {
		t.Fatalf("unexpected response: %+v", resp)
	}

	upstream := fake.last()
	if upstream.Model != "deepseek-chat" || fake.auth[0] != "Bearer upstream-token" {
		t.Fatalf("upstream got model %q auth %q", upstream.Model, fake.auth[0])
	}
	roles := make([]string, 0, len(upstream.Messages))
	for _, m := range upstream.Messages {
		roles = append(roles, m.Role)
	}
	if strings.Join(roles, ",") != "system,user,assistant,user" || upstream.Messages[3].Content != "again" {
		t.Fatalf("messages must pass through unchanged without server history or persona: %v", roles)
	}

	user, err := db.GetUserByID(openAIUserPrefix + "client")
	if err != nil || user == nil || user.Token < 5 || user.PromptToken < 3 || user.CompletionToken < 2 {
		t.Fatalf("usage not recorded on the API user: %+v %v", user, err)
	}
	if records := db.GetMsgRecord(openAIUserPrefix + "client"); records != nil && len(records.AQs) > 0 {
		t.Fatal("stateless API must not store chat history")
	}
}

func TestOpenAIChatCompletionStream(t *testing.T) {
	useFakeUpstream(t)
	w := openAIRequest(t, http.MethodPost, "/v1/chat/completions",
		`{"model":"deepseek-chat","stream":true,"stream_options":{"include_usage":true},"messages":[{"role":"user","content":"hi"}]}`, openAITestKey)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("status %d type %q: %s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	var content strings.Builder
	var finish openai.FinishReason
	var usage openai.Usage
	done := false
	scanner := bufio.NewScanner(strings.NewReader(w.Body.String()))
	for scanner.Scan() {
		data, ok := strings.CutPrefix(scanner.Text(), "data: ")
		if !ok {
			continue
		}
		if data == "[DONE]" {
			done = true
			continue
		}
		var chunk openai.ChatCompletionStreamResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			t.Fatalf("bad chunk %q: %v", data, err)
		}
		if chunk.Object != "chat.completion.chunk" || !strings.HasPrefix(chunk.ID, "chatcmpl-") {
			t.Fatalf("chunk metadata missing: %q", data)
		}
		for _, choice := range chunk.Choices {
			content.WriteString(choice.Delta.Content)
			if choice.FinishReason != "" {
				finish = choice.FinishReason
			}
		}
		if chunk.Usage != nil {
			usage = *chunk.Usage
		}
	}
	if content.String() != "Hello" || finish != openai.FinishReasonStop || !done ||
		usage != (openai.Usage{PromptTokens: 4, CompletionTokens: 3, TotalTokens: 7}) {
		t.Fatalf("content %q finish %q usage %+v done %v", content.String(), finish, usage, done)
	}
}

func TestOpenAIChatCompletionImageInput(t *testing.T) {
	fake := useFakeUpstream(t)
	const image = "data:image/png;base64,iVBORw0KGgo="
	w := openAIRequest(t, http.MethodPost, "/v1/chat/completions",
		`{"messages":[{"role":"user","content":[{"type":"text","text":"what is this"},{"type":"image_url","image_url":{"url":"`+image+`","detail":"low"}}]}]}`, openAITestKey)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	messages := fake.last().Messages
	parts := messages[len(messages)-1].MultiContent
	if len(parts) != 2 || parts[0].Text != "what is this" || parts[1].Type != openai.ChatMessagePartTypeImageURL ||
		parts[1].ImageURL == nil || parts[1].ImageURL.URL != image || parts[1].ImageURL.Detail != openai.ImageURLDetailLow {
		t.Fatalf("image parts must reach the provider unchanged: %+v", parts)
	}
}

func TestOpenAIAuthAndValidation(t *testing.T) {
	fake := useFakeUpstream(t)
	for _, tc := range []struct {
		name, method, path, body, key string
		status                        int
		code                          string
	}{
		{"missing key", http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, "", 401, "invalid_api_key"},
		{"wrong key", http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, "sk-wrong-key-0123456789", 401, "invalid_api_key"},
		{"get", http.MethodGet, "/v1/chat/completions", "", openAITestKey, 405, "method_not_allowed"},
		{"bad json", http.MethodPost, "/v1/chat/completions", `{`, openAITestKey, 400, "invalid_json"},
		{"no messages", http.MethodPost, "/v1/chat/completions", `{"messages":[]}`, openAITestKey, 400, "invalid_messages"},
		{"bad role", http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"robot","content":"hi"}]}`, openAITestKey, 400, "invalid_messages"},
		{"client tools", http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","function":{"name":"f"}}]}`, openAITestKey, 400, "tools_unsupported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := openAIRequest(t, tc.method, tc.path, tc.body, tc.key)
			if w.Code != tc.status || decodeOpenAIError(t, w).Code != tc.code {
				t.Fatalf("status %d body %s", w.Code, w.Body.String())
			}
		})
	}
	if len(fake.requests) != 0 {
		t.Fatalf("rejected requests reached the model provider: %d", len(fake.requests))
	}

	conf.BaseConfInfo.OpenAIAPIKeys = ""
	if w := openAIRequest(t, http.MethodGet, "/v1/models", "", openAITestKey); w.Code != http.StatusNotFound {
		t.Fatalf("endpoint must be disabled without configured keys, got %d", w.Code)
	}
	conf.BaseConfInfo.OpenAIAPIKeys = "short:tooshort, :" + openAITestKey + ", broken"
	if len(openAIAPIKeys()) != 0 {
		t.Fatal("keys shorter than 16 characters, unnamed keys and entries without a key must be ignored")
	}
}

func TestOpenAIUpstreamErrorsAndQuota(t *testing.T) {
	fake := useFakeUpstream(t)
	fake.status = http.StatusInternalServerError
	w := openAIRequest(t, http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, openAITestKey)
	if w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "upstream secret detail") || strings.Contains(w.Body.String(), "upstream-token") {
		t.Fatalf("upstream failure should be a generic 502: %d %s", w.Code, w.Body.String())
	}

	fake.status = http.StatusTooManyRequests
	if w := openAIRequest(t, http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, openAITestKey); w.Code != http.StatusTooManyRequests {
		t.Fatalf("upstream 429 should pass through, got %d", w.Code)
	}

	fake.status = http.StatusOK
	conf.BaseConfInfo.OpenAIAPIKeys = "quota:" + openAITestKey
	conf.BaseConfInfo.TokenPerUser = 1
	keyed := httptest.NewRequest(http.MethodPost, "/", nil)
	keyed = keyed.WithContext(context.WithValue(keyed.Context(), openAIKeyContext{}, "quota"))
	user, err := openAIUser(keyed)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AddToken(user.UserId, user.AvailToken); err != nil {
		t.Fatal(err)
	}
	before := len(fake.requests)
	w = openAIRequest(t, http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`, openAITestKey)
	if w.Code != http.StatusTooManyRequests || decodeOpenAIError(t, w).Code != "insufficient_quota" || len(fake.requests) != before {
		t.Fatalf("exhausted quota must be rejected before the provider call: %d %s", w.Code, w.Body.String())
	}
}

func TestOpenAIModels(t *testing.T) {
	useFakeUpstream(t)
	w := openAIRequest(t, http.MethodGet, "/v1/models", "", openAITestKey)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var list struct {
		Object string         `json:"object"`
		Data   []openai.Model `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || list.Object != "list" || len(list.Data) == 0 {
		t.Fatalf("bad model list: %s", w.Body.String())
	}
	for _, m := range list.Data {
		if m.Object != "model" || m.OwnedBy != param.DeepSeek {
			t.Fatalf("unexpected model entry %+v", m)
		}
	}
}

func TestOpenAISDKClient(t *testing.T) {
	useFakeUpstream(t)
	server := httptest.NewServer(newHTTPHandler())
	t.Cleanup(server.Close)
	cfg := openai.DefaultConfig(openAITestKey)
	cfg.BaseURL = server.URL + "/v1"
	client := openai.NewClientWithConfig(cfg)

	resp, err := client.CreateChatCompletion(t.Context(), openai.ChatCompletionRequest{
		Model:    "deepseek-chat",
		Messages: []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: "hi"}},
	})
	if err != nil || resp.Choices[0].Message.Content != "Hello" {
		t.Fatalf("SDK completion: %+v %v", resp, err)
	}

	stream, err := client.CreateChatCompletionStream(t.Context(), openai.ChatCompletionRequest{
		Model:    "deepseek-chat",
		Messages: []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	var content strings.Builder
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, choice := range chunk.Choices {
			content.WriteString(choice.Delta.Content)
		}
	}
	if content.String() != "Hello" {
		t.Fatalf("SDK stream content %q", content.String())
	}

	models, err := client.ListModels(t.Context())
	if err != nil || len(models.Models) == 0 {
		t.Fatalf("SDK model list: %+v %v", models, err)
	}

	bad := openai.DefaultConfig("sk-not-a-valid-key-000000")
	bad.BaseURL = cfg.BaseURL
	_, err = openai.NewClientWithConfig(bad).ListModels(t.Context())
	var apiErr *openai.APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatusCode != http.StatusUnauthorized {
		t.Fatalf("SDK should see a 401 API error, got %v", err)
	}
}
