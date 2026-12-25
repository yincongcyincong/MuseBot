package llm

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type failoverTarget struct {
	Type  string
	Model string
}

func (l *LLM) sendWithFailover() error {
	retryTimes := max(1, conf.BaseConfInfo.LLMRetryTimes)
	var err error
	for attempt := range retryTimes {
		if attempt > 0 {
			time.Sleep(time.Duration(conf.BaseConfInfo.LLMRetryInterval) * time.Millisecond)
		}
		err = l.attempt()
		if err == nil || l.stopRetry(err) {
			return err
		}
		if l.canFailover() && shouldFailoverNow(err) {
			break
		}
		logger.WarnCtx(l.Ctx, "llm request fail, retrying", "attempt", attempt+1, "err", err)
	}

	if !l.canFailover() {
		return err
	}

	primary := l.txtProviderType()
	for _, target := range l.failoverChain() {
		if ctxErr := l.Ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if !conf.BaseConfInfo.EnableFailover {
			break
		}
		l.providerOverride = target.Type
		l.modelOverride = target.Model
		l.LLMClient.GetModel(l)
		logger.WarnCtx(l.Ctx, "failover to backup provider",
			"from", primary, "to", target.Type, "model", target.Model)
		metrics.APIFailoverCount.WithLabelValues(primary, target.Type).Inc()

		err = l.attempt()
		metrics.FailoverResults.WithLabelValues(primary, target.Type, metrics.Outcome(l.Ctx, err)).Inc()
		if err == nil {
			logger.InfoCtx(l.Ctx, "failover success", "from", primary, "to", target.Type)
			return nil
		}
		if l.stopRetry(err) {
			return err
		}
	}
	return err
}

func (l *LLM) stopRetry(err error) bool {
	return errors.Is(err, errTooManyLoops) || errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) || (l.isStreaming() && l.WholeContent != "")
}

func (l *LLM) isStreaming() bool {
	if l.streaming != nil {
		return *l.streaming
	}
	return conf.BaseConfInfo.IsStreaming
}

func (l *LLM) attempt() error {
	if l.isStreaming() {
		return l.LLMClient.Send(l.Ctx, l)
	}
	content, err := l.LLMClient.SyncSend(l.Ctx, l)
	if err != nil {
		return err
	}
	l.WholeContent = content
	if l.MessageChan != nil {
		l.MessageChan <- &param.MsgInfo{Content: content}
	} else if l.HTTPMsgChan != nil {
		l.HTTPMsgChan <- content
	}
	return nil
}

func (l *LLM) canFailover() bool {
	_, compatible := l.LLMClient.(*OpenAIReq)
	return conf.BaseConfInfo.EnableFailover && compatible && l.providerOverride == "" &&
		(!l.isStreaming() || l.WholeContent == "")
}

func (l *LLM) txtProviderType() string {
	if l.providerOverride != "" {
		return l.providerOverride
	}
	if l.Ctx != nil {
		if user := db.GetCtxUserInfo(l.Ctx); user != nil {
			return utils.GetTxtType(user.LLMConfigRaw)
		}
	}
	return utils.GetTxtType(nil)
}

func (l *LLM) failoverChain() []failoverTarget {
	primary := l.txtProviderType()

	entries := utils.GetAvailTxtType()
	if explicit := conf.BaseConfInfo.FailoverProviders; explicit != "" {
		entries = strings.Split(explicit, ",")
	}

	targets := make([]failoverTarget, 0, len(entries))
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		provider, model, _ := strings.Cut(entry, ":")
		provider, model = strings.TrimSpace(provider), strings.TrimSpace(model)
		if provider == primary || provider == param.Ollama {
			continue
		}
		if _, ok := openaiEndpoints[provider]; !ok {
			continue
		}
		if model == "" {
			model = utils.GetTxtModel(provider)
		}
		targets = append(targets, failoverTarget{Type: provider, Model: model})
	}
	return targets
}

func shouldFailoverNow(err error) bool {
	statusCode := 0
	var apiErr *openai.APIError
	if errors.As(err, &apiErr) {
		statusCode = apiErr.HTTPStatusCode
	}
	var reqErr *openai.RequestError
	if errors.As(err, &reqErr) {
		statusCode = reqErr.HTTPStatusCode
	}

	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests:
		return true
	}
	return false
}
