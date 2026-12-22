package llm

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/logger"
)

var errNoMemoryJSON = errors.New("memory merge returned no JSON array")

const memoryExtractBudget = 8

var lastMemoryExtract sync.Map

var jsonArrayRe = regexp.MustCompile(`\[[\s\S]*\]`)

func claimMemoryExtract(userId string, interval time.Duration) bool {
	now := time.Now()
	last, ok := lastMemoryExtract.Load(userId)
	if !ok {
		_, loaded := lastMemoryExtract.LoadOrStore(userId, now)
		return !loaded
	}
	t, isTime := last.(time.Time)
	if !isTime {
		lastMemoryExtract.Store(userId, now)
		return true
	}
	if time.Since(t) < interval {
		return false
	}
	return lastMemoryExtract.CompareAndSwap(userId, t, now)
}

func MaybeConsolidateMemories(ctx context.Context, userId string) {
	if !conf.BaseConfInfo.EnableMemory || userId == "" {
		return
	}

	interval := time.Duration(conf.BaseConfInfo.MemoryInterval) * time.Second
	if interval <= 0 {
		interval = time.Hour
	}
	if !claimMemoryExtract(userId, interval) {
		return
	}

	msgRecords := db.GetMsgRecord(userId)
	if msgRecords == nil || len(msgRecords.AQs) == 0 {
		return
	}

	start := len(msgRecords.AQs) - memoryExtractBudget
	if start < 0 {
		start = 0
	}
	if err := consolidateMemories(ctx, userId, msgRecords.AQs[start:]); err != nil {
		logger.InfoCtx(ctx, "consolidate memories skip, keep old memories", "err", err)
	}
}

func consolidateMemories(ctx context.Context, userId string, recentAQs []*db.AQ) error {
	var memBuilder strings.Builder
	for _, m := range db.GetMemories(userId) {
		memBuilder.WriteString("- " + m.Content + "\n")
	}
	maxCount := conf.BaseConfInfo.MemoryMaxCount
	if maxCount <= 0 {
		maxCount = 20
	}
	prompt := i18n.GetMessage("memory_merge_prompt", map[string]interface{}{
		"memories":  memBuilder.String(),
		"history":   formatHistory("", recentAQs),
		"max_count": maxCount,
	})

	content, _, err := requestUtilityText(ctx, userId, prompt)
	if err != nil {
		return err
	}

	match := jsonArrayRe.FindString(content)
	if match == "" {
		return errNoMemoryJSON
	}
	var items []string
	if err = json.Unmarshal([]byte(match), &items); err != nil {
		return err
	}

	trimmed := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" {
			trimmed = append(trimmed, item)
		}
	}
	if len(trimmed) > maxCount {
		trimmed = trimmed[:maxCount]
	}
	if len(trimmed) == 0 {
		return errNoMemoryJSON
	}

	if err = db.ReplaceMemories(ctx, userId, trimmed); err != nil {
		return err
	}
	logger.InfoCtx(ctx, "consolidate memories done", "userID", userId, "count", len(trimmed))
	return nil
}
