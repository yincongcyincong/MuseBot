package http

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/llm"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

const (
	openAIUserPrefix     = "openai_api:"
	openAIMaxRequestSize = 8 << 20
)

type openAIKeyContext struct{}

func openAIKeyFromContext(r *http.Request) string {
	name, _ := r.Context().Value(openAIKeyContext{}).(string)
	return name
}

type openAIChatRequest struct {
	Model         string                         `json:"model"`
	Messages      []openai.ChatCompletionMessage `json:"messages"`
	Stream        bool                           `json:"stream"`
	StreamOptions *openai.StreamOptions          `json:"stream_options"`
	Tools         []openai.Tool                  `json:"tools"`
}

type openAIErrorBody struct {
	Error openAIError `json:"error"`
}

type openAIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code,omitempty"`
}

func writeOpenAIError(w http.ResponseWriter, status int, errType, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(openAIErrorBody{Error: openAIError{Message: message, Type: errType, Code: code}})
}

func openAIAPIKeys() map[[32]byte]string {
	keys := make(map[[32]byte]string)
	for _, entry := range strings.Split(conf.BaseConfInfo.OpenAIAPIKeys, ",") {
		name, key, found := strings.Cut(strings.TrimSpace(entry), ":")
		if !found {
			continue
		}
		name, key = strings.TrimSpace(name), strings.TrimSpace(key)
		if name == "" || len(key) < 16 {
			continue
		}
		keys[sha256.Sum256([]byte(key))] = name
	}
	return keys
}

func openAIKeyName(r *http.Request) (string, bool) {
	scheme, key, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(key)))
	for keySum, name := range openAIAPIKeys() {
		if subtle.ConstantTimeCompare(sum[:], keySum[:]) == 1 {
			return name, true
		}
	}
	return "", false
}

func requireOpenAIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if len(openAIAPIKeys()) == 0 {
			writeOpenAIError(w, http.StatusNotFound, "invalid_request_error", "not_found", "the OpenAI-compatible API is disabled")
			return
		}
		name, ok := openAIKeyName(r)
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeOpenAIError(w, http.StatusUnauthorized, "invalid_request_error", "invalid_api_key", "invalid API key")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), openAIKeyContext{}, name)))
	}
}

func openAIUser(r *http.Request) (*db.User, error) {
	userID := openAIUserPrefix + openAIKeyFromContext(r)
	user, err := db.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil || user.ID == 0 {
		lastType, lastModel := db.GetLastSuccessLLMConf()
		if _, err := db.InsertUser(userID, utils.GetDefaultLLMConfig(lastType, lastModel)); err != nil {
			return nil, err
		}
		if user, err = db.GetUserByID(userID); err != nil || user == nil {
			return nil, errors.Join(errors.New("load API user"), err)
		}
	}
	return user, nil
}

func openAIRequestUser(user *db.User, model string) *db.User {
	requested := *user
	llmConf := param.LLMConfig{}
	if user.LLMConfigRaw != nil {
		llmConf = *user.LLMConfigRaw
	}
	if model != "" {
		llmConf.TxtModel = model
	}
	requested.LLMConfigRaw = &llmConf
	return &requested
}

func openAITokensExceeded(user *db.User) bool {
	return conf.BaseConfInfo.TokenPerUser > 0 && user.Token >= user.AvailToken
}

func OpenAIChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeOpenAIError(w, http.StatusMethodNotAllowed, "invalid_request_error", "method_not_allowed", "use POST")
		return
	}
	ctx := r.Context()
	req := new(openAIChatRequest)
	if err := json.NewDecoder(io.LimitReader(r.Body, openAIMaxRequestSize)).Decode(req); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", "invalid_json", "request body must be a JSON chat completion request")
		return
	}
	if err := validateOpenAIMessages(req.Messages); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", "invalid_messages", err.Error())
		return
	}
	if len(req.Tools) > 0 {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", "tools_unsupported", "client-defined tools are not supported")
		return
	}

	user, err := openAIUser(r)
	if err != nil {
		logger.ErrorCtx(ctx, "load OpenAI API user fail", "err", err)
		writeOpenAIError(w, http.StatusInternalServerError, "api_error", "", "could not load the API user")
		return
	}
	if openAITokensExceeded(user) {
		writeOpenAIError(w, http.StatusTooManyRequests, "insufficient_quota", "insufficient_quota", "the token quota for this API key is used up")
		return
	}
	if utils.CheckUserChatExceed(user.UserId) {
		writeOpenAIError(w, http.StatusTooManyRequests, "rate_limit_error", "rate_limit_exceeded", "too many concurrent requests for this API key")
		return
	}
	defer utils.DecreaseUserChat(user.UserId)
	metrics.AppRequestCount.WithLabelValues("openai_api").Inc()
	ctx = context.WithValue(ctx, "user_info", openAIRequestUser(user, req.Model))

	id := "chatcmpl-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	created := time.Now().Unix()
	completion := llm.CompletionRequest{
		UserID:    user.UserId,
		Messages:  req.Messages,
		Stream:    req.Stream,
		WebSearch: conf.BaseConfInfo.UseTools && conf.WebSearchEnabled(),
	}
	if !req.Stream {
		result, err := llm.Complete(ctx, completion)
		if err != nil {
			writeOpenAIUpstreamError(w, r, err)
			return
		}
		recordOpenAIUsage(r, user.UserId, result)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(openai.ChatCompletionResponse{
			ID: id, Object: "chat.completion", Created: created, Model: result.Model,
			Choices: []openai.ChatCompletionChoice{{
				Message:      openai.ChatCompletionMessage{Role: openai.ChatMessageRoleAssistant, Content: result.Content},
				FinishReason: openai.FinishReasonStop,
			}},
			Usage: openAIUsage(result),
		})
		return
	}
	streamOpenAICompletion(ctx, w, r, completion, id, created, req.StreamOptions != nil && req.StreamOptions.IncludeUsage)
}

func validateOpenAIMessages(messages []openai.ChatCompletionMessage) error {
	if len(messages) == 0 {
		return errors.New("messages must contain at least one message")
	}
	allowed := []string{openai.ChatMessageRoleSystem, openai.ChatMessageRoleDeveloper, openai.ChatMessageRoleUser, openai.ChatMessageRoleAssistant, openai.ChatMessageRoleTool}
	for i, message := range messages {
		if !slices.Contains(allowed, message.Role) {
			return fmt.Errorf("messages[%d].role %q is not supported", i, message.Role)
		}
	}
	return nil
}

func streamOpenAICompletion(ctx context.Context, w http.ResponseWriter, r *http.Request, completion llm.CompletionRequest, id string, created int64, includeUsage bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeOpenAIError(w, http.StatusInternalServerError, "api_error", "", "streaming is not supported by this server")
		return
	}
	model := ""
	started := false
	write := func(chunk openai.ChatCompletionStreamResponse) {
		if !started {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("X-Accel-Buffering", "no")
			started = true
		}
		chunk.ID, chunk.Object, chunk.Created, chunk.Model = id, "chat.completion.chunk", created, model
		data, _ := json.Marshal(chunk)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}
	delta := func(content string) openai.ChatCompletionStreamResponse {
		return openai.ChatCompletionStreamResponse{Choices: []openai.ChatCompletionStreamChoice{{
			Delta: openai.ChatCompletionStreamChoiceDelta{Role: openai.ChatMessageRoleAssistant, Content: content},
		}}}
	}
	completion.OnDelta = func(content string) {
		if content != "" {
			write(delta(content))
		}
	}

	result, err := llm.Complete(ctx, completion)
	if err != nil && !started {
		writeOpenAIUpstreamError(w, r, err)
		return
	}
	if err != nil {
		logger.ErrorCtx(r.Context(), "OpenAI API stream failed after output started", "err", err)
		write(openai.ChatCompletionStreamResponse{Choices: []openai.ChatCompletionStreamChoice{{FinishReason: openai.FinishReason("error")}}})
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		flusher.Flush()
		return
	}
	model = result.Model
	recordOpenAIUsage(r, completion.UserID, result)
	if !started {
		write(delta(result.Content))
	}
	write(openai.ChatCompletionStreamResponse{Choices: []openai.ChatCompletionStreamChoice{{FinishReason: openai.FinishReasonStop}}})
	if includeUsage {
		write(openai.ChatCompletionStreamResponse{Choices: []openai.ChatCompletionStreamChoice{}, Usage: new(openAIUsage(result))})
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	flusher.Flush()
}

func openAIUsage(result *llm.CompletionResult) openai.Usage {
	return openai.Usage{
		PromptTokens:     result.PromptTokens,
		CompletionTokens: result.CompletionTokens,
		TotalTokens:      result.Tokens,
	}
}

func recordOpenAIUsage(r *http.Request, userID string, result *llm.CompletionResult) {
	if result.Tokens <= 0 {
		return
	}
	usage := db.TokenUsage{Total: result.Tokens, Prompt: result.PromptTokens, Completion: result.CompletionTokens}
	if err := db.AddTokenUsage(userID, usage); err != nil {
		logger.ErrorCtx(r.Context(), "add OpenAI API token usage fail", "err", err)
	}
}

func writeOpenAIUpstreamError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	logger.ErrorCtx(r.Context(), "OpenAI API completion fail", "err", err)
	if errors.Is(err, llm.ErrCompletionProviderUnsupported) {
		writeOpenAIError(w, http.StatusNotImplemented, "api_error", "provider_unsupported", err.Error())
		return
	}
	var apiErr *openai.APIError
	if errors.As(err, &apiErr) && apiErr.HTTPStatusCode == http.StatusTooManyRequests {
		writeOpenAIError(w, http.StatusTooManyRequests, "rate_limit_error", "rate_limit_exceeded", "the upstream model provider is rate limiting requests")
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		writeOpenAIError(w, http.StatusGatewayTimeout, "api_error", "timeout", "the model provider did not respond in time")
		return
	}
	writeOpenAIError(w, http.StatusBadGateway, "api_error", "upstream_error", "the model provider request failed")
}

func OpenAIModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeOpenAIError(w, http.StatusMethodNotAllowed, "invalid_request_error", "method_not_allowed", "use GET")
		return
	}
	provider := utils.GetDefaultTxtType()
	names := utils.ModelNames(param.TxtModel, provider)
	if model := utils.GetTxtModel(provider); model != "" && !slices.Contains(names, model) {
		names = append(names, model)
	}
	slices.Sort(names)
	models := make([]openai.Model, 0, len(names))
	for _, name := range names {
		models = append(models, openai.Model{ID: name, Object: "model", OwnedBy: provider})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": models})
}
