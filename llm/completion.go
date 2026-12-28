package llm

import (
	"context"
	"errors"

	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
)

type CompletionRequest struct {
	UserID    string
	Messages  []openai.ChatCompletionMessage
	Stream    bool
	WebSearch bool
	OnDelta   func(string)
}

var ErrCompletionProviderUnsupported = errors.New("the configured text provider does not support OpenAI-compatible completions")

type CompletionResult struct {
	Model            string
	Content          string
	Tokens           int
	PromptTokens     int
	CompletionTokens int
}

func CompletionTools(webSearch bool) clients.ToolSet {
	if !webSearch {
		return clients.CompileTools(nil)
	}
	if info, ok := conf.TaskTools.Load(conf.BuiltinWebSearchTool); ok {
		return info.(*conf.AgentInfo).ToolSet()
	}
	return clients.CompileTools(nil)
}

func Complete(ctx context.Context, req CompletionRequest) (*CompletionResult, error) {
	if len(req.Messages) == 0 {
		return nil, errors.New("messages is required")
	}
	var deltas chan string
	options := []Option{
		WithContext(ctx),
		WithUserId(req.UserID),
		WithCS(&param.ContextState{}),
		WithStreaming(req.Stream),
		WithTools(CompletionTools(req.WebSearch)),
	}
	if req.Stream {
		deltas = make(chan string, 64)
		options = append(options, WithHTTPMsgChan(deltas))
	}
	l := NewLLM(options...)
	openAIReq, ok := l.LLMClient.(*OpenAIReq)
	if !ok {
		return nil, ErrCompletionProviderUnsupported
	}
	openAIReq.OpenAIMsgs = append(openAIReq.OpenAIMsgs, req.Messages...)
	l.LLMClient.GetModel(l)
	metrics.APIRequestCount.WithLabelValues(l.Model).Inc()

	done := make(chan struct{})
	if deltas != nil {
		go func() {
			defer close(done)
			for delta := range deltas {
				if req.OnDelta != nil {
					req.OnDelta(delta)
				}
			}
		}()
	} else {
		close(done)
	}
	err := l.sendWithFailover()
	if deltas != nil {
		close(deltas)
	}
	<-done
	if err != nil {
		return nil, err
	}
	return &CompletionResult{
		Model: l.Model, Content: l.WholeContent, Tokens: l.Cs.Token,
		PromptTokens: l.Cs.PromptToken, CompletionTokens: l.Cs.CompletionToken,
	}, nil
}
