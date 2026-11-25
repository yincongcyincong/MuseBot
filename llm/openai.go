package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/cohesion-org/deepseek-go/constants"
	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type OpenAIReq struct {
	Tools      LLMToolState
	OpenAIMsgs []openai.ChatCompletionMessage
}

func (d *OpenAIReq) GetModel(l *LLM) {
	// utility routing and failover rungs pin their model; the user config
	// is bypassed entirely
	if l.modelOverride != "" {
		l.Model = l.modelOverride
		return
	}

	userInfo := db.GetCtxUserInfo(l.Ctx)
	var llmConf *param.LLMConfig
	model := ""
	if userInfo != nil {
		llmConf = userInfo.LLMConfigRaw
		if userInfo.LLMConfigRaw != nil {
			model = userInfo.LLMConfigRaw.TxtModel
		}
	}

	txtType := utils.GetTxtType(llmConf)
	l.Model = utils.GetUsingTxtModel(txtType, model)
	if l.Model == "" {
		l.Model = utils.GetTxtModel(txtType)
	}
}

func (d *OpenAIReq) Send(ctx context.Context, l *LLM) error {
	if l.OverLoop() {
		return errTooManyLoops
	}

	start := time.Now()

	client := GetOpenAIClientForType(l.txtProviderType())
	request := openai.ChatCompletionRequest{
		Model:  l.Model,
		Stream: true,
		StreamOptions: &openai.StreamOptions{
			IncludeUsage: true,
		},
		Messages: d.OpenAIMsgs,
		Tools:    l.OpenAITools,
	}

	currentLLMSamplingOptions().applyToOpenAI(&request)
	sanitizeOpenAISamplingParams(&request)

	stream, err := retryLLMRequest(l, "stream", func() (*openai.ChatCompletionStream, error) {
		return client.CreateChatCompletionStream(ctx, request)
	})
	if err != nil {
		logger.ErrorCtx(l.Ctx, "ChatCompletionStream error", "updateMsgID", l.MsgId, "err", err)
		return err
	}
	defer stream.Close()

	metrics.APIRequestDuration.WithLabelValues(l.Model).Observe(time.Since(start).Seconds())

	msgInfoContent, hasTools, err := receiveLLMStream(ctx, l, start, func() (LLMStreamChunk, error) {
		response, err := stream.Recv()
		if err != nil {
			return LLMStreamChunk{}, err
		}
		chunk := LLMStreamChunk{}
		for _, choice := range response.Choices {
			chunk.Content += choice.Delta.Content
			for _, toolCall := range choice.Delta.ToolCalls {
				// the streaming spec tags fragments with the call index
				// (nil only outside streaming)
				index := -1
				if toolCall.Index != nil {
					index = *toolCall.Index
				}
				chunk.ToolCalls = append(chunk.ToolCalls, LLMToolCall{
					Index:     index,
					ID:        toolCall.ID,
					Name:      toolCall.Function.Name,
					Type:      string(toolCall.Type),
					Arguments: toolCall.Function.Arguments,
				})
			}
		}
		if response.Usage != nil {
			chunk.Usage = response.Usage.TotalTokens
			chunk.HasUsage = true
		}
		return chunk, nil
	}, &d.Tools)
	if err != nil {
		return err
	}

	sendLLMStreamOutput(l, msgInfoContent, hasTools)
	if hasTools && len(d.Tools.Results) != 0 {
		assistantMessage := openai.ChatCompletionMessage{
			Role:      openai.ChatMessageRoleAssistant,
			Content:   l.WholeContent,
			ToolCalls: openAIToolCalls(d.Tools.Calls),
		}
		d.OpenAIMsgs = append(d.OpenAIMsgs, assistantMessage)
		d.OpenAIMsgs = append(d.OpenAIMsgs, openAIToolMessages(d.Tools.Results)...)
		d.Tools.reset()
		return d.Send(ctx, l)
	}

	return nil
}

func (d *OpenAIReq) GetImageMessage(images [][]byte, msg string) {
	multiContent := []openai.ChatMessagePart{
		{
			Type: openai.ChatMessagePartTypeText,
			Text: msg,
		},
	}
	for _, image := range images {
		multiContent = append(multiContent, openai.ChatMessagePart{
			Type: openai.ChatMessagePartTypeImageURL,
			ImageURL: &openai.ChatMessageImageURL{
				URL: "data:image/" + utils.DetectImageFormat(image) + ";base64," + base64.StdEncoding.EncodeToString(image),
			},
		})
	}

	d.OpenAIMsgs = append(d.OpenAIMsgs, openai.ChatCompletionMessage{
		Role:         openai.ChatMessageRoleUser,
		MultiContent: multiContent,
	})
}

func (d *OpenAIReq) AppendMessages(client LLMClient) {
	if len(d.OpenAIMsgs) == 0 {
		d.OpenAIMsgs = make([]openai.ChatCompletionMessage, 0)
	}

	d.OpenAIMsgs = append(d.OpenAIMsgs, client.(*OpenAIReq).OpenAIMsgs...)
}

func (d *OpenAIReq) GetMessage(role, msg string) {
	if len(d.OpenAIMsgs) == 0 {
		d.OpenAIMsgs = []openai.ChatCompletionMessage{
			{
				Role:    role,
				Content: msg,
			},
		}
		return
	}

	d.OpenAIMsgs = append(d.OpenAIMsgs, openai.ChatCompletionMessage{
		Role:    role,
		Content: msg,
	})
}

func (d *OpenAIReq) SyncSend(ctx context.Context, l *LLM) (string, error) {
	if l.OverLoop() {
		return "", errTooManyLoops
	}

	start := time.Now()

	client := GetOpenAIClientForType(l.txtProviderType())

	request := openai.ChatCompletionRequest{
		Model:    l.Model,
		Tools:    l.OpenAITools,
		Messages: d.OpenAIMsgs,
	}

	currentLLMSamplingOptions().applyToOpenAI(&request)
	sanitizeOpenAISamplingParams(&request)

	response, err := retryLLMRequest(l, "sync", func() (openai.ChatCompletionResponse, error) {
		return client.CreateChatCompletion(ctx, request)
	})
	if err != nil {
		logger.ErrorCtx(l.Ctx, "ChatCompletionStream error", "updateMsgID", l.MsgId, "err", err)
		return "", err
	}

	metrics.APIRequestDuration.WithLabelValues(l.Model).Observe(time.Since(start).Seconds())

	if len(response.Choices) == 0 {
		logger.ErrorCtx(l.Ctx, "response is emtpy", "response", response)
		return "", errors.New("response is empty")
	}

	l.Cs.Token += response.Usage.TotalTokens
	if len(response.Choices[0].Message.ToolCalls) > 0 {
		toolCalls := openAIStreamToolCalls(response.Choices[0].Message.ToolCalls)
		// replay the preamble content together with the tool calls; dropping
		// it would desync the replayed conversation from what the model said
		d.GetMessage(openai.ChatMessageRoleAssistant, response.Choices[0].Message.Content)
		d.OpenAIMsgs[len(d.OpenAIMsgs)-1].ToolCalls = response.Choices[0].Message.ToolCalls
		if err := d.Tools.observeComplete(ctx, l, toolCalls); err != nil {
			return "", err
		}
		d.OpenAIMsgs = append(d.OpenAIMsgs, openAIToolMessages(d.Tools.Results)...)
		d.Tools.reset()
		return d.SyncSend(ctx, l)
	}

	// GLM-style models sometimes write the tool call as <tool_call> XML in the
	// content instead of the native tool_calls field: adopt it so the call
	// still executes instead of ending the turn as raw XML text
	if calls, remaining := parseXMLToolCalls(response.Choices[0].Message.Content); len(calls) > 0 {
		logger.InfoCtx(l.Ctx, "inline tool_call blocks adopted", "count", len(calls))
		d.GetMessage(openai.ChatMessageRoleAssistant, remaining)
		d.OpenAIMsgs[len(d.OpenAIMsgs)-1].ToolCalls = openAIToolCalls(calls)
		if err := d.Tools.observeComplete(ctx, l, calls); err != nil {
			return "", err
		}
		d.OpenAIMsgs = append(d.OpenAIMsgs, openAIToolMessages(d.Tools.Results)...)
		d.Tools.reset()
		return d.SyncSend(ctx, l)
	}

	return response.Choices[0].Message.Content, nil
}

func openAIToolCalls(calls []LLMToolCall) []openai.ToolCall {
	toolCalls := make([]openai.ToolCall, 0, len(calls))
	for _, call := range calls {
		toolCalls = append(toolCalls, openai.ToolCall{
			ID:   call.ID,
			Type: openai.ToolType(call.Type),
			Function: openai.FunctionCall{
				Name:      call.Name,
				Arguments: call.Arguments,
			},
		})
	}
	return toolCalls
}

func openAIStreamToolCalls(calls []openai.ToolCall) []LLMToolCall {
	toolCalls := make([]LLMToolCall, 0, len(calls))
	for _, call := range calls {
		// complete (non-streamed) calls carry no index
		toolCalls = append(toolCalls, LLMToolCall{
			Index:     -1,
			ID:        call.ID,
			Name:      call.Function.Name,
			Type:      string(call.Type),
			Arguments: call.Function.Arguments,
		})
	}
	return toolCalls
}

func openAIToolMessages(results []LLMToolResult) []openai.ChatCompletionMessage {
	messages := make([]openai.ChatCompletionMessage, 0, len(results))
	for _, result := range results {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:       constants.ChatMessageRoleTool,
			Content:    result.Content,
			ToolCallID: result.ID,
		})
	}
	return messages
}

// GenerateOpenAIImg generate image
func GenerateOpenAIImg(ctx context.Context, prompt string, imageContent []byte) ([]byte, int, error) {
	client := GetOpenAIClient(ctx, "img")

	start := time.Now()
	llmConfig := db.GetCtxUserInfo(ctx).LLMConfigRaw
	mediaType := utils.GetImgType(llmConfig)
	model := utils.GetUsingImgModel(mediaType, llmConfig.ImgModel)
	metrics.APIRequestCount.WithLabelValues(model).Inc()

	respUrl, err := retryRequest(ctx, func() (openai.ImageResponse, error) {
		if len(imageContent) == 0 {
			return client.CreateImage(ctx, openai.ImageRequest{
				Prompt:         prompt,
				Model:          model,
				Size:           conf.PhotoConfInfo.OpenAIImageSize,
				N:              1,
				Style:          conf.PhotoConfInfo.OpenAIImageStyle,
				ResponseFormat: "b64_json",
			})
		}

		imageFile, err := utils.ConvertToPNGFile(imageContent)
		if err != nil {
			logger.ErrorCtx(ctx, "failed to create temp file:", err)
			return openai.ImageResponse{}, err
		}
		defer os.Remove(imageFile.Name())
		defer imageFile.Close()

		return client.CreateEditImage(ctx, openai.ImageEditRequest{
			Image:          imageFile,
			Prompt:         prompt,
			Model:          model,
			N:              1,
			Size:           conf.PhotoConfInfo.OpenAIImageSize,
			ResponseFormat: "b64_json",
		})
	})

	if err != nil {
		logger.ErrorCtx(ctx, "CreateImage error", "err", err)
		return nil, 0, fmt.Errorf("CreateImage error: %v", err)
	}

	metrics.APIRequestDuration.WithLabelValues(model).Observe(time.Since(start).Seconds())

	if len(respUrl.Data) == 0 {
		logger.ErrorCtx(ctx, "response is emtpy", "response", respUrl)
		return nil, 0, errors.New("response is empty")
	}

	var imageContentByte []byte
	if respUrl.Data[0].B64JSON != "" {
		imageContentByte, err = base64.StdEncoding.DecodeString(respUrl.Data[0].B64JSON)
		if err != nil {
			logger.ErrorCtx(ctx, "decode image error", "err", err)
			return nil, 0, err
		}
	} else {
		imageContentByte, err = utils.DownloadFile(respUrl.Data[0].URL)
		if err != nil {
			logger.ErrorCtx(ctx, "download image error", "err", err)
			return nil, 0, err
		}
	}

	return imageContentByte, respUrl.Usage.TotalTokens, nil
}

func GenerateOpenAIText(ctx context.Context, audioContent []byte) (string, error) {

	start := time.Now()
	// whisper-1 retires on 2027-02-26; gpt-transcribe is the replacement
	metrics.APIRequestCount.WithLabelValues(param.ModelGPTTranscribe).Inc()

	client := GetOpenAIClient(ctx, "rec")

	req := openai.AudioRequest{
		Model:    param.ModelGPTTranscribe,
		FilePath: "voice." + utils.DetectAudioFormat(audioContent),
		Reader:   bytes.NewReader(audioContent),
		Format:   "json",
	}

	resp, err := retryRequest(ctx, func() (openai.AudioResponse, error) {
		// reset the reader so retries do not upload an empty body
		req.Reader = bytes.NewReader(audioContent)
		return client.CreateTranscription(ctx, req)
	})

	metrics.APIRequestDuration.WithLabelValues(param.ModelGPTTranscribe).Observe(time.Since(start).Seconds())
	if err != nil {
		logger.ErrorCtx(ctx, "CreateTranscription error", "err", err)
		return "", err
	}

	return resp.Text, nil
}

func init() {
	RegisterRecognizer(param.OpenAi, func(ctx context.Context, audioContent []byte) (string, int, error) {
		text, err := GenerateOpenAIText(ctx, audioContent)
		return text, param.AudioTokenUsage, err
	})
}

func OpenAITTS(ctx context.Context, content, encoding string) ([]byte, int, int, error) {
	formatEncoding := encoding
	if encoding != string(openai.SpeechResponseFormatOpus) && encoding != string(openai.SpeechResponseFormatAac) && encoding != string(openai.SpeechResponseFormatFlac) &&
		encoding != string(openai.SpeechResponseFormatWav) && encoding != string(openai.SpeechResponseFormatPcm) {
		formatEncoding = string(openai.SpeechResponseFormatPcm)
	}

	start := time.Now()
	model := utils.GetUsingTTSModel(param.OpenAi, db.GetCtxUserInfo(ctx).LLMConfigRaw.TTSModel)
	metrics.APIRequestCount.WithLabelValues(model).Inc()

	client := GetOpenAIClient(ctx, "")

	resp, err := retryRequest(ctx, func() (openai.RawResponse, error) {
		return client.CreateSpeech(ctx, openai.CreateSpeechRequest{
			Model:          openai.SpeechModel(model),
			Input:          content,
			Voice:          openai.SpeechVoice(conf.AudioConfInfo.OpenAIVoiceName),
			ResponseFormat: openai.SpeechResponseFormat(formatEncoding),
			Speed:          1.0,
		})
	})
	if err != nil {
		logger.ErrorCtx(ctx, "create speech error", "err", err)
		return nil, 0, 0, err
	}
	metrics.APIRequestDuration.WithLabelValues(model).Observe(time.Since(start).Seconds())

	data, err := io.ReadAll(resp.ReadCloser)
	if err != nil {
		logger.ErrorCtx(ctx, "read response error", "err", err)
		return nil, 0, 0, err
	}

	if formatEncoding == string(openai.SpeechResponseFormatPcm) {
		data, err = utils.GetAudioData(encoding, data)
		if err != nil {
			logger.ErrorCtx(ctx, "GetAudioData error", "err", err)
			return nil, 0, 0, err
		}
	}

	return data, db.EstimateTokens(content), utils.PCMDuration(len(data), 24000, 1, 16), nil
}

// openaiEndpoints maps provider types to their OpenAI-compatible
// credentials and base URL (empty baseURL = official OpenAI endpoint).
var openaiEndpoints = map[string]struct {
	token   func() string
	baseURL string
}{
	param.OpenAi:       {token: func() string { return conf.BaseConfInfo.OpenAIToken }},
	param.Aliyun:       {token: func() string { return conf.BaseConfInfo.AliyunToken }, baseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1"},
	param.ChatAnyWhere: {token: func() string { return conf.BaseConfInfo.ChatAnyWhereToken }, baseURL: "https://api.chatanywhere.tech/v1"},
	param.DeepSeek:     {token: func() string { return conf.BaseConfInfo.DeepseekToken }, baseURL: "https://api.deepseek.com/v1"},
	param.Vol:          {token: func() string { return conf.BaseConfInfo.VolToken }, baseURL: "https://ark.cn-beijing.volces.com/api/v3"},
	param.Gemini:       {token: func() string { return conf.BaseConfInfo.GeminiToken }, baseURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
}

func GetOpenAIClient(ctx context.Context, clientType string) *openai.Client {
	t := param.OpenAi
	switch clientType {
	case "txt":
		t = utils.GetTxtType(db.GetCtxUserInfo(ctx).LLMConfigRaw)
	case "img":
		t = utils.GetImgType(db.GetCtxUserInfo(ctx).LLMConfigRaw)
	case "video":
		t = utils.GetVideoType(db.GetCtxUserInfo(ctx).LLMConfigRaw)
	case "rec":
		t = utils.GetRecType(db.GetCtxUserInfo(ctx).LLMConfigRaw)
	}

	return GetOpenAIClientForType(t)
}

// GetOpenAIClientForType builds a client for one provider type; unknown
// types fall back to the official OpenAI endpoint with no token.
func GetOpenAIClientForType(t string) *openai.Client {
	httpClient := utils.GetLLMProxyClient()

	var token string
	var specialLLMUrl string
	if ep, ok := openaiEndpoints[t]; ok {
		token = ep.token()
		specialLLMUrl = ep.baseURL
	}

	openaiConfig := openai.DefaultConfig(token)
	if specialLLMUrl != "" {
		openaiConfig.BaseURL = specialLLMUrl
	}

	if conf.BaseConfInfo.CustomUrl != "" {
		openaiConfig.BaseURL = conf.BaseConfInfo.CustomUrl
	}
	openaiConfig.HTTPClient = httpClient
	return openai.NewClientWithConfig(openaiConfig)
}
