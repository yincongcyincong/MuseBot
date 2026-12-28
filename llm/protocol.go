package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/cohesion-org/deepseek-go"
	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
)

type LLMToolCall struct {
	Index     int
	ID        string
	Name      string
	Type      string
	Arguments string
}

type LLMToolResult struct {
	ID      string
	Content string
}

type LLMToolState struct {
	Calls   []LLMToolCall
	Results []LLMToolResult

	lastFailTool     string
	consecutiveFails int
	blockedTool      string
}

type LLMStreamChunk struct {
	Content   string
	ToolCalls []LLMToolCall
	Usage     tokenUsage
	HasUsage  bool
}

type tokenUsage struct {
	Prompt     int
	Completion int
	Total      int
}

type llmSamplingOptions struct {
	FrequencyPenalty float32
	MaxTokens        int
	PresencePenalty  float32
	Temperature      float32
	TopLogProbs      int
	TopP             float32
	Stop             []string
	LogProbs         bool
}

func currentLLMSamplingOptions() llmSamplingOptions {
	if !conf.BaseConfInfo.LLMOptionParam {
		return llmSamplingOptions{}
	}

	return llmSamplingOptions{
		FrequencyPenalty: float32(conf.LLMConfInfo.FrequencyPenalty),
		MaxTokens:        conf.LLMConfInfo.MaxTokens,
		PresencePenalty:  float32(conf.LLMConfInfo.PresencePenalty),
		Temperature:      float32(conf.LLMConfInfo.Temperature),
		TopLogProbs:      conf.LLMConfInfo.TopLogProbs,
		TopP:             float32(conf.LLMConfInfo.TopP),
		Stop:             conf.LLMConfInfo.Stop,
		LogProbs:         conf.LLMConfInfo.LogProbs,
	}
}

func (o llmSamplingOptions) applyToOpenAI(request *openai.ChatCompletionRequest) {
	request.FrequencyPenalty = o.FrequencyPenalty
	request.MaxTokens = o.MaxTokens
	request.PresencePenalty = o.PresencePenalty
	request.Temperature = o.Temperature
	request.TopLogProbs = o.TopLogProbs
	request.TopP = o.TopP
	request.Stop = o.Stop
	request.LogProbs = o.LogProbs
}

func isOpenAIReasoningModel(model string) bool {
	return strings.HasPrefix(model, "gpt-5") ||
		strings.HasPrefix(model, "gpt-6") ||
		strings.HasPrefix(model, "o1") ||
		strings.HasPrefix(model, "o3") ||
		strings.HasPrefix(model, "o4")
}

func sanitizeOpenAISamplingParams(request *openai.ChatCompletionRequest) {
	if !isOpenAIReasoningModel(request.Model) {
		return
	}

	request.Temperature = 0
	request.TopP = 0
	request.PresencePenalty = 0
	request.FrequencyPenalty = 0
	request.LogProbs = false
	request.TopLogProbs = 0
	if request.MaxTokens > 0 {
		request.MaxCompletionTokens = request.MaxTokens
		request.MaxTokens = 0
	}
}

func (o llmSamplingOptions) applyToDeepseek(request *deepseek.ChatCompletionRequest) {
	request.FrequencyPenalty = o.FrequencyPenalty
	request.MaxTokens = o.MaxTokens
	request.PresencePenalty = o.PresencePenalty
	request.Temperature = o.Temperature
	request.TopLogProbs = o.TopLogProbs
	request.TopP = o.TopP
	request.Stop = o.Stop
	request.LogProbs = o.LogProbs
}

func (o llmSamplingOptions) applyToDeepseekStream(request *deepseek.StreamChatCompletionRequest) {
	request.FrequencyPenalty = o.FrequencyPenalty
	request.MaxTokens = o.MaxTokens
	request.PresencePenalty = o.PresencePenalty
	request.Temperature = o.Temperature
	request.TopLogProbs = o.TopLogProbs
	request.TopP = o.TopP
	request.Stop = o.Stop
	request.LogProbs = o.LogProbs
}

func (s *LLMToolState) observe(call LLMToolCall) error {
	target := -1
	if call.Name != "" || len(s.Calls) == 0 {
		s.Calls = append(s.Calls, call)
		target = len(s.Calls) - 1
	} else {
		target = s.fragmentTarget(call.Index)
		if call.ID != "" {
			s.Calls[target].ID = call.ID
		}
		if call.Type != "" {
			s.Calls[target].Type = call.Type
		}
		s.Calls[target].Arguments += call.Arguments
	}

	var property map[string]interface{}
	if err := json.Unmarshal([]byte(s.Calls[target].Arguments), &property); err != nil {
		return ToolsJsonErr
	}
	return nil
}

func (s *LLMToolState) fragmentTarget(index int) int {
	if index >= 0 {
		found, matches := -1, 0
		for i := range s.Calls {
			if s.Calls[i].Index == index {
				found = i
				matches++
			}
		}
		if matches == 1 {
			return found
		}
	}
	return len(s.Calls) - 1
}

const taskToolMaxConsecutiveFails = 3

func (s *LLMToolState) execute(ctx context.Context, l *LLM) error {
	for _, call := range s.Calls {
		if s.blockedTool == call.Name {
			logger.WarnCtx(l.Ctx, "tool call skipped, blocked after repeated failures", "tool", call.Name)
			s.Results = append(s.Results, LLMToolResult{
				ID:      call.ID,
				Content: fmt.Sprintf("tool %s is blocked: it already failed %d times in a row. Do not call it again; use a different approach or produce your final answer with the information collected so far.", call.Name, s.consecutiveFails),
			})
			continue
		}

		var property map[string]interface{}
		if err := json.Unmarshal([]byte(call.Arguments), &property); err != nil {
			logger.WarnCtx(l.Ctx, "tool arguments json unmarshal fail", "tool", call.Name, "args", call.Arguments, "err", err)
			l.toolCalls++
			l.toolFails++
			s.Results = append(s.Results, LLMToolResult{
				ID:      call.ID,
				Content: fmt.Sprintf("tool %s failed: invalid arguments: %v", call.Name, err),
			})
			continue
		}

		toolStart := time.Now()
		content, err := l.ExecMcpReq(ctx, call.Name, property)
		l.taskTracker.ToolCalled(call.Name, call.Arguments, err, time.Since(toolStart))
		l.toolCalls++
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			logger.ErrorCtx(ctx, "execute tool fail", "toolId", call.ID, "tool", call.Name, "err", err)
			l.toolFails++
			if s.lastFailTool == call.Name {
				s.consecutiveFails++
			} else {
				s.lastFailTool = call.Name
				s.consecutiveFails = 1
			}
			if s.consecutiveFails >= taskToolMaxConsecutiveFails {
				s.blockedTool = call.Name
			}
			s.Results = append(s.Results, LLMToolResult{
				ID:      call.ID,
				Content: fmt.Sprintf("tool %s failed: %v", call.Name, err),
			})
			continue
		}
		s.lastFailTool = ""
		s.consecutiveFails = 0
		s.Results = append(s.Results, LLMToolResult{ID: call.ID, Content: content})
	}
	return nil
}

var xmlToolCallRe = regexp.MustCompile(`(?s)<tool_call>\s*(.*?)\s*</tool_call>`)

const (
	xmlToolCallOpen  = "<tool_call>"
	xmlToolCallClose = "</tool_call>"
)

func parseXMLToolCallInner(inner string, idx int) (LLMToolCall, bool) {
	inner = strings.TrimSpace(inner)
	call := LLMToolCall{Index: -1, ID: fmt.Sprintf("xmltool_%d", idx), Type: "function"}
	if strings.HasPrefix(inner, "{") {
		var parsed struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal([]byte(inner), &parsed); err == nil {
			call.Name = parsed.Name
			call.Arguments = string(parsed.Arguments)
		}
	} else {
		lines := strings.SplitN(inner, "\n", 2)
		call.Name = strings.TrimSpace(lines[0])
		if len(lines) > 1 {
			call.Arguments = strings.TrimSpace(lines[1])
		}
	}
	if call.Name == "" {
		return LLMToolCall{}, false
	}
	if call.Arguments == "" {
		call.Arguments = "{}"
	}
	return call, true
}

func parseXMLToolCalls(content string) ([]LLMToolCall, string) {
	matches := xmlToolCallRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return nil, content
	}

	calls := make([]LLMToolCall, 0, len(matches))
	for i, loc := range matches {
		if call, ok := parseXMLToolCallInner(content[loc[2]:loc[3]], i); ok {
			calls = append(calls, call)
		}
	}
	if len(calls) == 0 {
		return nil, content
	}
	return calls, xmlToolCallRe.ReplaceAllString(content, "")
}

type xmlToolCallGate struct {
	held   string
	blocks []string
}

func (g *xmlToolCallGate) push(chunk string) string {
	g.held += chunk
	return g.release(false)
}

func (g *xmlToolCallGate) finish() (string, []string) {
	return g.release(true), g.blocks
}

func (g *xmlToolCallGate) release(final bool) string {
	var forward strings.Builder
	for {
		if i := strings.Index(g.held, xmlToolCallOpen); i >= 0 {
			forward.WriteString(g.held[:i])
			if j := strings.Index(g.held[i:], xmlToolCallClose); j >= 0 {
				end := i + j + len(xmlToolCallClose)
				g.blocks = append(g.blocks, g.held[i:end])
				g.held = g.held[end:]
				continue
			}
			if final {
				g.held = ""
			} else {
				g.held = g.held[i:]
			}
			return forward.String()
		}
		if idx := partialXMLTagIndex(g.held, xmlToolCallOpen); idx >= 0 {
			forward.WriteString(g.held[:idx])
			g.held = g.held[idx:]
			if final {
				g.held = ""
			}
			return forward.String()
		}
		out := g.held
		g.held = ""
		return forward.String() + out
	}
}

func partialXMLTagIndex(s, tag string) int {
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		rest := s[i:]
		if len(rest) >= len(tag) {
			rest = rest[:len(tag)]
		}
		if len(rest) < len(tag) && strings.HasPrefix(tag, rest) {
			return i
		}
	}
	return -1
}

func adoptInlineToolBlocks(l *LLM, tools *LLMToolState, blocks []string) bool {
	calls := make([]LLMToolCall, 0, len(blocks))
	for i, block := range blocks {
		inner := strings.TrimSuffix(strings.TrimPrefix(block, xmlToolCallOpen), xmlToolCallClose)
		if call, ok := parseXMLToolCallInner(inner, i); ok {
			calls = append(calls, call)
		}
	}
	if len(calls) == 0 {
		return false
	}
	logger.InfoCtx(l.Ctx, "inline tool_call blocks adopted", "count", len(calls))
	tools.Calls = append(tools.Calls, calls...)
	return true
}

func receiveLLMStream(ctx context.Context, l *LLM, roundStart time.Time, next func() (LLMStreamChunk, error), tools *LLMToolState) (*param.MsgInfo, bool, error) {
	provider, model := l.txtProviderType(), l.Model
	streamStart := time.Now()
	firstContent := true
	observeStream := func(err error) {
		metrics.LLMStreamDuration.WithLabelValues(provider, model, metrics.Outcome(ctx, err)).Observe(time.Since(streamStart).Seconds())
	}
	msgInfo := &param.MsgInfo{SendLen: FirstSendLen}
	hasTools := false
	var xmlGate xmlToolCallGate

	for {
		chunk, err := next()
		if errors.Is(err, io.EOF) {
			observeStream(nil)
			logger.InfoCtx(l.Ctx, "stream finished", "updateMsgID", l.MsgId)
			if rest, blocks := xmlGate.finish(); len(blocks) > 0 || rest != "" {
				if rest != "" {
					msgInfo = l.SendMsg(msgInfo, rest)
				}
				if !hasTools {
					hasTools = adoptInlineToolBlocks(l, tools, blocks)
				}
			}
			if err := tools.execute(ctx, l); err != nil {
				return msgInfo, hasTools, err
			}
			return msgInfo, hasTools, nil
		}
		if err != nil {
			observeStream(err)
			logger.WarnCtx(l.Ctx, "stream error", "updateMsgID", l.MsgId, "err", err)
			return msgInfo, hasTools, err
		}

		for _, toolCall := range chunk.ToolCalls {
			hasTools = true
			if err := tools.observe(toolCall); err != nil {
				if errors.Is(err, ToolsJsonErr) {
					continue
				}
				observeStream(err)
				logger.ErrorCtx(l.Ctx, "request tools call error", "updateMsgID", l.MsgId, "err", err)
				return msgInfo, hasTools, err
			}
		}

		if firstContent && chunk.Content != "" {
			metrics.LLMFirstContent.WithLabelValues(provider, model).Observe(time.Since(roundStart).Seconds())
			firstContent = false
		}
		if safe := xmlGate.push(chunk.Content); safe != "" {
			msgInfo = l.SendMsg(msgInfo, safe)
		}
		if chunk.HasUsage {
			l.addUsage(chunk.Usage)
		}
	}
}

func sendLLMStreamOutput(l *LLM, msgInfo *param.MsgInfo, hasTools bool) {
	if l.MessageChan == nil {
		return
	}
	hasContent := msgInfo != nil && len(strings.TrimRightFunc(msgInfo.Content, unicode.IsSpace)) > 0
	if !hasContent && (!hasTools || !conf.BaseConfInfo.SendMcpRes) {
		return
	}
	if msgInfo == nil {
		msgInfo = &param.MsgInfo{}
	}
	if conf.BaseConfInfo.Powered != "" {
		msgInfo.Content += "\n\n" + conf.BaseConfInfo.Powered
	}
	l.MessageChan <- msgInfo
}
