package llm

import (
	"context"
	"errors"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
)

// A round returns the synchronous answer (empty for streams) and whether the
// model needs another request with the tool results. Each round owns its stream
// and closes it before the next request starts.
type chatRound func(context.Context, *LLM) (answer string, replay bool, err error)

func (s *LLMToolState) runRounds(ctx context.Context, l *LLM, next chatRound, appendResult func(LLMToolResult)) (string, error) {
	for !l.OverLoop() {
		answer, replay, err := next(ctx, l)
		if err != nil || !replay {
			return answer, err
		}
		for _, result := range s.Results {
			appendResult(result)
		}
		// Keep the repeated-failure guard across rounds.
		s.Calls, s.Results = nil, nil
	}
	return "", errTooManyLoops
}

func (s *LLMToolState) completeCalls(ctx context.Context, l *LLM, calls []LLMToolCall) (string, bool, error) {
	s.Calls = append(s.Calls, calls...)
	return "", true, s.execute(ctx, l)
}

// Only a nonempty synchronous response contributes to the token total.
// Streaming usage is handled as chunks arrive.
func (l *LLM) recordCompletion(start time.Time, choices, tokens int) error {
	metrics.APIRequestDuration.WithLabelValues(l.Model).Observe(time.Since(start).Seconds())
	if choices == 0 {
		return errors.New("response is empty")
	}
	l.Cs.Token += tokens
	return nil
}

// streamRound publishes the current response and reports whether the provider
// needs to replay tool results in a follow-up request.
func (s *LLMToolState) streamRound(ctx context.Context, l *LLM, start time.Time, next func() (LLMStreamChunk, error)) (bool, error) {
	metrics.APIRequestDuration.WithLabelValues(l.Model).Observe(time.Since(start).Seconds())
	msg, hasTools, err := receiveLLMStream(ctx, l, start, next, s)
	if err != nil {
		return false, err
	}
	sendLLMStreamOutput(l, msg, hasTools)
	return hasTools && len(s.Results) != 0, nil
}

// retryRequest reruns an API call up to LLMRetryTimes, sleeping
// LLMRetryInterval between attempts (never after the final one) and giving up
// early once ctx is cancelled. LLMRetryTimes <= 0 means a single attempt.
func retryRequest[T any](ctx context.Context, operation func() (T, error)) (T, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var value T
	var err error

	times := conf.BaseConfInfo.LLMRetryTimes
	if times <= 0 {
		times = 1
	}
	for attempt := 0; attempt < times; attempt++ {
		value, err = operation()
		if err == nil {
			return value, nil
		}
		if attempt == times-1 {
			break
		}
		select {
		case <-ctx.Done():
			return value, ctx.Err()
		case <-time.After(time.Duration(conf.BaseConfInfo.LLMRetryInterval) * time.Millisecond):
		}
	}
	return value, err
}

func retryLLMRequest[T any](l *LLM, mode string, operation func() (T, error)) (T, error) {
	if l == nil {
		return retryRequest(nil, operation)
	}
	provider, model := l.txtProviderType(), l.Model
	value, err := retryRequest(l.Ctx, func() (T, error) {
		start := time.Now()
		value, err := operation()
		outcome := metrics.Outcome(l.Ctx, err)
		metrics.LLMAttempts.WithLabelValues(provider, model, mode, outcome).Inc()
		metrics.LLMAttemptDuration.WithLabelValues(provider, model, mode, outcome).Observe(time.Since(start).Seconds())
		return value, err
	})
	if err != nil {
		logger.ErrorCtx(l.Ctx, "chat request failed", "mode", mode, "updateMsgID", l.MsgId, "err", err)
	}
	return value, err
}
