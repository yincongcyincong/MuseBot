package robot

import (
	"sync"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
)

const (
	ReactionWorking = "working"
	ReactionOK      = "ok"
	ReactionError   = "error"
)

const typingRefresh = 4500 * time.Millisecond

type Reactor interface {
	react(status string)
}

type Typer interface {
	sendTyping()
}

func (r *RobotInfo) startTurnSignals() (stop func()) {
	stopCh := make(chan struct{})

	if re, ok := r.Robot.(Reactor); ok && conf.BaseConfInfo.EnableReaction {
		re.react(ReactionWorking)
	}

	if typer, ok := r.Robot.(Typer); ok && conf.BaseConfInfo.EnableTyping {
		go func() {
			ticker := time.NewTicker(typingRefresh)
			defer ticker.Stop()
			typer.sendTyping()
			for {
				select {
				case <-stopCh:
					return
				case <-r.Ctx.Done():
					return
				case <-ticker.C:
					typer.sendTyping()
				}
			}
		}()
	}

	var once sync.Once
	return func() { once.Do(func() { close(stopCh) }) }
}

func (r *RobotInfo) finishTurnSignals(stop func(), failed bool) {
	stop()

	if re, ok := r.Robot.(Reactor); ok && conf.BaseConfInfo.EnableReaction {
		if failed {
			re.react(ReactionError)
		} else {
			re.react(ReactionOK)
		}
	}
}
