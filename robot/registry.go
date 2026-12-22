package robot

import (
	"context"

	"github.com/yincongcyincong/MuseBot/logger"
)

type Channel struct {
	Name       string
	MissingCfg func() []string
	Start      func(ctx context.Context)
}

var channels []Channel

func RegisterChannel(c Channel) {
	if c.Name == "" {
		panic("robot: RegisterChannel called with empty name")
	}
	if c.MissingCfg == nil || c.Start == nil {
		panic("robot: RegisterChannel " + c.Name + " needs MissingCfg and Start")
	}
	channels = append(channels, c)
}

func required(missing []string, key, value string) []string {
	if value == "" {
		return append(missing, key)
	}
	return missing
}

func startChannels(ctx context.Context) {
	for _, ch := range channels {
		missing := ch.MissingCfg()
		if len(missing) > 0 {
			logger.InfoCtx(ctx, "channel disabled, missing config", "channel", ch.Name, "missing", missing)
			continue
		}
		go ch.Start(ctx)
	}
}
