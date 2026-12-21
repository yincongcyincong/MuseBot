package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/constants"
	deepseekUtils "github.com/cohesion-org/deepseek-go/utils"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type OllamaReq struct {
	Tools      LLMToolState
	OllamaMsgs []deepseek.ChatCompletionMessage
}

func (o OllamaReq) GetModel(l *LLM) {
	userInfo := db.GetCtxUserInfo(l.Ctx)
	model := ""
	if userInfo != nil && userInfo.LLMConfigRaw != nil {
		model = userInfo.LLMConfigRaw.TxtModel
	}
	switch utils.GetTxtType(db.GetCtxUserInfo(l.Ctx).LLMConfigRaw) {
	case param.Ollama:
		l.Model = "deepseek-r1"
		if userInfo != nil && model != "" {
			logger.InfoCtx(l.Ctx, "User info", "userID", userInfo.UserId, "mode", model)
			l.Model = model
		}
	}
}

func (o *OllamaReq) Send(ctx context.Context, l *LLM) error {
	_, err := o.Tools.runRounds(ctx, l, o.stream, o.appendToolResult)
	return err
}

func (o *OllamaReq) SyncSend(ctx context.Context, l *LLM) (string, error) {
	return o.Tools.runRounds(ctx, l, o.complete, o.appendToolResult)
}

func (o *OllamaReq) stream(ctx context.Context, l *LLM) (string, bool, error) {
	start := time.Now()

	client := GetDeepseekClient(ctx)
	request := &deepseek.StreamChatCompletionRequest{
		Model:         l.Model,
		Messages:      o.OllamaMsgs,
		Stream:        true,
		StreamOptions: deepseek.StreamOptions{IncludeUsage: true},
		Tools:         l.DeepseekTools,
	}

	currentLLMSamplingOptions().applyToDeepseekStream(request)

	stream, err := retryLLMRequest(l, "stream", func() (*Stream, error) {
		return requestDeepseek(ctx, client, request)
	})
	if err != nil || stream == nil {
		return "", false, fmt.Errorf("request fail %v %v", err, stream)
	}
	defer stream.Close()

	replay, err := o.Tools.streamRound(ctx, l, start, func() (LLMStreamChunk, error) {
		response, err := Receive(stream)
		if err != nil {
			return LLMStreamChunk{}, err
		}
		return normalizeOllamaStreamChunk(response), nil
	})
	if replay {
		o.OllamaMsgs = append(o.OllamaMsgs, deepseek.ChatCompletionMessage{
			Role: deepseek.ChatMessageRoleAssistant, Content: l.WholeContent, ToolCalls: deepseekToolCalls(o.Tools.Calls),
		})
	}
	return "", replay, err
}

func (o *OllamaReq) complete(ctx context.Context, l *LLM) (string, bool, error) {
	start := time.Now()

	client := GetDeepseekClient(ctx)
	request := &deepseek.ChatCompletionRequest{
		Model:    l.Model,
		Messages: o.OllamaMsgs,
		Tools:    l.DeepseekTools,
	}

	currentLLMSamplingOptions().applyToDeepseek(request)

	response, err := retryLLMRequest(l, "sync", func() (*deepseek.ChatCompletionResponse, error) {
		return client.CreateChatCompletion(ctx, request)
	})
	if err != nil || response == nil {
		return "", false, fmt.Errorf("request fail %v %v", err, response)
	}

	if err := l.recordCompletion(start, len(response.Choices), response.Usage.TotalTokens); err != nil {
		return "", false, err
	}
	message := response.Choices[0].Message
	if len(message.ToolCalls) == 0 {
		return message.Content, false, nil
	}
	o.OllamaMsgs = append(o.OllamaMsgs, deepseek.ChatCompletionMessage{
		Role: deepseek.ChatMessageRoleAssistant, Content: message.Content, ToolCalls: message.ToolCalls,
	})
	return o.Tools.completeCalls(ctx, l, normalizeDeepseekToolCalls(message.ToolCalls))
}

func deepseekToolCalls(calls []LLMToolCall) []deepseek.ToolCall {
	toolCalls := make([]deepseek.ToolCall, 0, len(calls))
	for _, call := range calls {
		toolCalls = append(toolCalls, deepseek.ToolCall{
			ID:   call.ID,
			Type: call.Type,
			Function: deepseek.ToolCallFunction{
				Name:      call.Name,
				Arguments: call.Arguments,
			},
		})
	}
	return toolCalls
}

func normalizeDeepseekToolCalls(calls []deepseek.ToolCall) []LLMToolCall {
	toolCalls := make([]LLMToolCall, 0, len(calls))
	for _, call := range calls {
		toolCalls = append(toolCalls, LLMToolCall{
			// stream deltas carry the fragment index; complete calls leave it
			// zero, which observe() never uses for routing (name-bearing
			// fragments always start a new slot)
			Index:     call.Index,
			ID:        call.ID,
			Name:      call.Function.Name,
			Type:      call.Type,
			Arguments: call.Function.Arguments,
		})
	}
	return toolCalls
}

func (o *OllamaReq) appendToolResult(result LLMToolResult) {
	o.OllamaMsgs = append(o.OllamaMsgs, deepseek.ChatCompletionMessage{
		Role: constants.ChatMessageRoleTool, Content: result.Content, ToolCallID: result.ID,
	})
}

func normalizeOllamaStreamChunk(response *deepseek.StreamChatCompletionResponse) LLMStreamChunk {
	chunk := LLMStreamChunk{}
	for _, choice := range response.Choices {
		chunk.Content += choice.Delta.Content
		chunk.ToolCalls = append(chunk.ToolCalls, normalizeDeepseekToolCalls(choice.Delta.ToolCalls)...)
	}
	if response.Usage != nil {
		chunk.Usage = response.Usage.TotalTokens
		chunk.HasUsage = true
	}
	return chunk
}

func (o *OllamaReq) GetUserMessage(msg string) {
	o.GetMessage(constants.ChatMessageRoleUser, msg)
}

func (o *OllamaReq) GetAssistantMessage(msg string) {
	o.GetMessage(constants.ChatMessageRoleAssistant, msg)
}

func (o *OllamaReq) GetSystemMessage(msg string) {
	o.GetMessage(constants.ChatMessageRoleSystem, msg)
}

func (o *OllamaReq) GetImageMessage(image [][]byte, msg string) {}

func (o *OllamaReq) AppendMessages(client LLMClient) {
	if len(o.OllamaMsgs) == 0 {
		o.OllamaMsgs = make([]deepseek.ChatCompletionMessage, 0)
	}

	o.OllamaMsgs = append(o.OllamaMsgs, client.(*OllamaReq).OllamaMsgs...)
}

func (o *OllamaReq) GetMessage(role, msg string) {
	o.OllamaMsgs = append(o.OllamaMsgs, deepseek.ChatCompletionMessage{
		Role:    role,
		Content: msg,
	})
}

func GetDeepseekClient(ctx context.Context) *deepseek.Client {
	httpClient := utils.GetLLMProxyClient()
	txtType := utils.GetTxtType(db.GetCtxUserInfo(ctx).LLMConfigRaw)
	token := conf.BaseConfInfo.DeepseekToken
	if txtType == param.Ollama {
		token = "ollama"
	}
	client, err := deepseek.NewClientWithOptions(token, deepseek.WithHTTPClient(httpClient))
	if err != nil {
		logger.ErrorCtx(ctx, "Error creating deepseek client", "err", err)
		return nil
	}

	if txtType == param.Ollama {
		client.Path = "api/chat"
		// an explicit ollama url beats the global custom url; localhost is
		// the fallback when neither is configured
		if conf.BaseConfInfo.OllamaUrl != "" {
			client.BaseURL = conf.BaseConfInfo.OllamaUrl
		} else if conf.BaseConfInfo.CustomUrl != "" {
			client.BaseURL = conf.BaseConfInfo.CustomUrl
		} else {
			client.BaseURL = "http://localhost:11434/"
		}
	} else if conf.BaseConfInfo.CustomUrl != "" {
		client.BaseURL = conf.BaseConfInfo.CustomUrl
	}

	if conf.BaseConfInfo.CustomPath != "" {
		client.Path = conf.BaseConfInfo.CustomPath
	}

	return client
}

type Stream struct {
	resp   *http.Response
	reader *bufio.Reader
}

func requestDeepseek(ctx context.Context, c *deepseek.Client, request *deepseek.StreamChatCompletionRequest) (*Stream, error) {
	req, err := deepseekUtils.NewRequestBuilder(c.AuthToken).
		SetBaseURL(c.BaseURL).
		SetPath(c.Path).
		SetBodyFromStruct(request).
		BuildStream(ctx)

	if err != nil {
		return nil, fmt.Errorf("error building request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	if resp.StatusCode >= 400 {
		// read and close the body so the connection is not leaked; the body
		// usually carries the provider's error message
		defer resp.Body.Close()
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		if readErr != nil {
			return nil, fmt.Errorf("request failed with status %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return &Stream{
		resp:   resp,
		reader: bufio.NewReader(resp.Body),
	}, nil
}

func Receive(stream *Stream) (*deepseek.StreamChatCompletionResponse, error) {
	reader := stream.reader

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("error reading stream: %w", err)
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			trimmed := strings.TrimPrefix(line, "data: ")
			if trimmed == "[DONE]" {
				return nil, io.EOF
			}

			var resp deepseek.StreamChatCompletionResponse
			if err := json.Unmarshal([]byte(trimmed), &resp); err != nil {
				return nil, fmt.Errorf("unmarshal error (chatCompletion): %w, raw: %s", err, trimmed)
			}

			if resp.Usage == nil {
				resp.Usage = &deepseek.StreamUsage{}
			}

			return &resp, nil
		}

		var ollamaResp deepseek.OllamaStreamResponse
		if err := json.Unmarshal([]byte(line), &ollamaResp); err == nil && ollamaResp.Model != "" {
			resp := &deepseek.StreamChatCompletionResponse{
				Model: ollamaResp.Model,
				Choices: []deepseek.StreamChoices{
					{
						Index: 0,
						Delta: deepseek.StreamDelta{
							Content: ollamaResp.Message.Content,
							Role:    ollamaResp.Message.Role,
						},
						FinishReason: ollamaResp.DoneReason,
					},
				},
			}
			if ollamaResp.Done && ollamaResp.Message.Content == "" {
				return nil, io.EOF
			}
			return resp, nil
		}
	}
}

func (s *Stream) Close() {
	s.resp.Body.Close()
}

func init() {
	RegisterChatClient(param.Ollama, func() LLMClient { return &OllamaReq{} })
}
