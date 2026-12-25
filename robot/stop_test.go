package robot

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/i18n"
)

func newStopTestRobot(t *testing.T, userID string) (*RobotInfo, *httptest.ResponseRecorder) {
	t.Helper()
	w := httptest.NewRecorder()
	web := &Web{RealUserId: userID, W: w, Flusher: w}
	r := NewRobot(WithRobot(web), WithContext(t.Context()))
	web.Robot = r
	return r, w
}

func TestStopCancelsRunningTurn(t *testing.T) {
	i18n.InitI18n()
	previous := conf.BaseConfInfo.MaxUserChat
	conf.BaseConfInfo.MaxUserChat = 5
	t.Cleanup(func() { conf.BaseConfInfo.MaxUserChat = previous })

	turn, _ := newStopTestRobot(t, "stop-user")
	started, finished := make(chan struct{}), make(chan error, 1)
	go turn.TalkingPreCheck(func() {
		close(started)
		<-turn.Ctx.Done()
		finished <- turn.Ctx.Err()
	})
	<-started

	other, _ := newStopTestRobot(t, "other-user")
	otherStarted := make(chan struct{})
	go other.TalkingPreCheck(func() {
		close(otherStarted)
		<-other.Ctx.Done()
	})
	<-otherStarted

	stopper, w := newStopTestRobot(t, "stop-user")
	stopper.ExecCmd("/stop", nil, nil, nil)
	if !strings.Contains(w.Body.String(), i18n.GetMessage("stop_done", nil)) {
		t.Fatalf("stop reply: %q", w.Body.String())
	}

	select {
	case err := <-finished:
		if err == nil || !turnStopped(turn.Ctx) {
			t.Fatalf("turn should end with the stop cause, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("running turn was not cancelled")
	}
	if other.Ctx.Err() != nil {
		t.Fatal("stop must not cancel another user's turn")
	}

	again, w := newStopTestRobot(t, "stop-user")
	again.ExecCmd("stop", nil, nil, nil)
	if !strings.Contains(w.Body.String(), i18n.GetMessage("stop_none", nil)) {
		t.Fatalf("second stop should find nothing running: %q", w.Body.String())
	}
	other.Cancel()
}

func TestTurnRegistryCleanup(t *testing.T) {
	owner := turnOwner("cleanup-user", "chat")
	_, cancelA := context.WithCancelCause(t.Context())
	_, cancelB := context.WithCancelCause(t.Context())
	unregisterA := registerTurn(owner, cancelA)
	unregisterB := registerTurn(owner, cancelB)
	unregisterA()
	unregisterA()
	unregisterB()
	activeTurnsMu.Lock()
	_, left := activeTurns[owner]
	activeTurnsMu.Unlock()
	if left {
		t.Fatal("finished turns must be removed from the registry")
	}
	if stopTurns(owner) != 0 {
		t.Fatal("no turn should remain to stop")
	}
}
