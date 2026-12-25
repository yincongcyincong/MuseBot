package robot

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

var errTurnStopped = errors.New("stopped by user")

type activeTurn struct {
	id     uint64
	cancel context.CancelCauseFunc
}

var (
	activeTurnsMu sync.Mutex
	activeTurns   = map[string][]activeTurn{}
	nextTurnID    atomic.Uint64
)

func turnOwner(userID, chatID string) string {
	return userID + "\x00" + chatID
}

func registerTurn(owner string, cancel context.CancelCauseFunc) func() {
	id := nextTurnID.Add(1)
	activeTurnsMu.Lock()
	activeTurns[owner] = append(activeTurns[owner], activeTurn{id: id, cancel: cancel})
	activeTurnsMu.Unlock()
	return func() {
		activeTurnsMu.Lock()
		defer activeTurnsMu.Unlock()
		turns := activeTurns[owner]
		for i, turn := range turns {
			if turn.id == id {
				turns = append(turns[:i], turns[i+1:]...)
				break
			}
		}
		if len(turns) == 0 {
			delete(activeTurns, owner)
		} else {
			activeTurns[owner] = turns
		}
	}
}

func stopTurns(owner string) int {
	activeTurnsMu.Lock()
	turns := activeTurns[owner]
	delete(activeTurns, owner)
	activeTurnsMu.Unlock()
	for _, turn := range turns {
		turn.cancel(errTurnStopped)
	}
	return len(turns)
}

func turnStopped(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errTurnStopped)
}
