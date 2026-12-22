package taskflow

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/utils"
)

const (
	StatePlan      = "PLAN"
	StateExecute   = "EXECUTE"
	StateReflect   = "REFLECT"
	StateSummarize = "SUMMARIZE"
	StateDone      = "DONE"
	StateFailed    = "FAILED"
	StateCanceled  = "CANCELED"

	StepPending = "pending"
	StepRunning = "running"
	StepDone    = "done"
	StepFailed  = "failed"
)

type TaskStep struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Result      string `json:"result"`
}

type TaskEvent struct {
	Ts     int64  `json:"ts"`
	Type   string `json:"type"`
	Detail string `json:"detail"`
}

type TaskRun struct {
	mu sync.RWMutex `json:"-"`

	RunId       string      `json:"run_id"`
	UserId      string      `json:"user_id"`
	ChatId      string      `json:"chat_id"`
	Content     string      `json:"content"`
	State       string      `json:"state"`
	Loop        int         `json:"loop"`
	MaxLoops    int         `json:"max_loops"`
	Plan        []TaskStep  `json:"plan"`
	StartedAt   int64       `json:"started_at"`
	FinishedAt  int64       `json:"finished_at"`
	FinalResult string      `json:"final_result"`
	ErrMsg      string      `json:"err_msg"`
	Events      []TaskEvent `json:"events"`
}

func (t *TaskRun) terminal() bool {
	switch t.State {
	case StateDone, StateFailed, StateCanceled:
		return true
	}
	return false
}

func (t *TaskRun) Snapshot() *TaskRun {
	if t == nil {
		return nil
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	clone := &TaskRun{
		RunId:       t.RunId,
		UserId:      t.UserId,
		ChatId:      t.ChatId,
		Content:     t.Content,
		State:       t.State,
		Loop:        t.Loop,
		MaxLoops:    t.MaxLoops,
		StartedAt:   t.StartedAt,
		FinishedAt:  t.FinishedAt,
		FinalResult: t.FinalResult,
		ErrMsg:      t.ErrMsg,
	}
	clone.Plan = append([]TaskStep(nil), t.Plan...)
	clone.Events = append([]TaskEvent(nil), t.Events...)
	return clone
}

const (
	maxEvents    = 200
	maxRuns      = 500
	detailMaxLen = 400
)

func truncate(s string) string {
	return utils.TruncateUTF8(s, detailMaxLen)
}

type Tracker struct {
	run *TaskRun
}

func StartRun(content, userId, chatId string) *Tracker {
	run := &TaskRun{
		RunId:     uuid.New().String(),
		UserId:    userId,
		ChatId:    chatId,
		Content:   truncate(content),
		State:     StatePlan,
		StartedAt: time.Now().Unix(),
	}
	registry.Store(run.RunId, run)
	pruneRuns()
	return &Tracker{run: run}
}

func (t *Tracker) RunStarted() {
	if t == nil || t.run == nil {
		return
	}
	t.append("run_started", t.run.Content)
}

func (t *Tracker) Stage(state string) {
	if t == nil || t.run == nil {
		return
	}
	t.run.mu.Lock()
	t.run.State = state
	t.run.mu.Unlock()
	t.append("stage", state)
}

func (t *Tracker) LoopStarted(loop, maxLoops int) {
	if t == nil || t.run == nil {
		return
	}
	t.run.mu.Lock()
	t.run.Loop = loop
	t.run.MaxLoops = maxLoops
	t.run.mu.Unlock()
	t.append("loop_started", fmt.Sprintf("loop %d/%d", loop, maxLoops))
}

func (t *Tracker) PlanCreated(steps []TaskStep) {
	if t == nil || t.run == nil {
		return
	}
	t.run.mu.Lock()
	t.run.Plan = steps
	t.run.mu.Unlock()
	t.append("plan_created", fmt.Sprintf("%d steps", len(steps)))
}

func (t *Tracker) StepStarted(idx int, name string) {
	if t == nil || t.run == nil {
		return
	}
	t.run.mu.Lock()
	if idx >= 0 && idx < len(t.run.Plan) {
		t.run.Plan[idx].Status = StepRunning
	}
	t.run.mu.Unlock()
	t.append("step_started", fmt.Sprintf("#%d %s", idx+1, name))
}

func (t *Tracker) StepFinished(idx int, name, result string, err error) {
	if t == nil || t.run == nil {
		return
	}
	status := StepDone
	detail := fmt.Sprintf("#%d %s ok", idx+1, name)
	if err != nil {
		status = StepFailed
		detail = fmt.Sprintf("#%d %s failed: %v", idx+1, name, err)
	}
	t.run.mu.Lock()
	if idx >= 0 && idx < len(t.run.Plan) {
		t.run.Plan[idx].Status = status
		t.run.Plan[idx].Result = truncate(result)
	}
	t.run.mu.Unlock()
	t.append("step_finished", detail)
}

func (t *Tracker) ToolCalled(name, args string, err error, duration time.Duration) {
	if t == nil || t.run == nil {
		return
	}
	detail := fmt.Sprintf("%s (%s) args=%s", name, duration.Round(time.Millisecond), truncate(args))
	if err != nil {
		detail = fmt.Sprintf("%s (%s) failed: %v", name, duration.Round(time.Millisecond), err)
	}
	t.append("tool_called", detail)
}

func (t *Tracker) ApprovalRequested(kind, target string) {
	if t == nil || t.run == nil {
		return
	}
	t.append("approval_requested", fmt.Sprintf("%s %s", kind, target))
}

func (t *Tracker) Finish(state, finalResult, errMsg string) {
	if t == nil || t.run == nil {
		return
	}
	t.run.mu.Lock()
	t.run.State = state
	t.run.FinishedAt = time.Now().Unix()
	t.run.FinalResult = finalResult
	t.run.ErrMsg = truncate(errMsg)
	run := t.run
	t.run.mu.Unlock()
	t.append("run_finished", state)

	persistRun(run)
}

var registry sync.Map

func GetRun(runId string) *TaskRun {
	value, ok := registry.Load(runId)
	if !ok {
		return nil
	}
	return value.(*TaskRun).Snapshot()
}

func RunningRuns() []*TaskRun {
	runs := make([]*TaskRun, 0)
	registry.Range(func(_, value any) bool {
		run := value.(*TaskRun)
		run.mu.RLock()
		terminal := run.terminal()
		run.mu.RUnlock()
		if !terminal {
			runs = append(runs, run.Snapshot())
		}
		return true
	})
	for i := 0; i < len(runs); i++ {
		for j := i + 1; j < len(runs); j++ {
			if runs[j].StartedAt > runs[i].StartedAt {
				runs[i], runs[j] = runs[j], runs[i]
			}
		}
	}
	return runs
}

func (t *Tracker) append(eventType, detail string) {
	if t == nil || t.run == nil {
		return
	}
	t.run.mu.Lock()
	t.run.Events = append(t.run.Events, TaskEvent{
		Ts:     time.Now().Unix(),
		Type:   eventType,
		Detail: truncate(detail),
	})
	if len(t.run.Events) > maxEvents {
		t.run.Events = t.run.Events[len(t.run.Events)-maxEvents:]
	}
	t.run.mu.Unlock()
}

func persistRun(run *TaskRun) {
	snapshot := run.Snapshot()

	steps, _ := json.Marshal(snapshot.Plan)
	events, _ := json.Marshal(snapshot.Events)

	err := db.InsertTaskRun(&db.TaskRunRecord{
		RunId:       snapshot.RunId,
		UserId:      snapshot.UserId,
		ChatId:      snapshot.ChatId,
		Content:     snapshot.Content,
		State:       snapshot.State,
		LoopCount:   snapshot.Loop,
		Steps:       string(steps),
		Events:      string(events),
		FinalResult: snapshot.FinalResult,
		ErrMsg:      snapshot.ErrMsg,
		StartTime:   snapshot.StartedAt,
		EndTime:     snapshot.FinishedAt,
	})
	if err != nil {
		logger.Warn("persist task run fail", "runId", snapshot.RunId, "err", err)
	}
}

func pruneRuns() {
	size := 0
	registry.Range(func(_, _ any) bool {
		size++
		return true
	})
	if size <= maxRuns {
		return
	}

	type entry struct {
		id        string
		startedAt int64
		terminal  bool
	}
	entries := make([]entry, 0, size)
	registry.Range(func(key, value any) bool {
		run := value.(*TaskRun)
		run.mu.RLock()
		entries = append(entries, entry{id: key.(string), startedAt: run.StartedAt, terminal: run.terminal()})
		run.mu.RUnlock()
		return true
	})

	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			rank := func(e entry) int {
				if e.terminal {
					return 0
				}
				return 1
			}
			if rank(entries[j]) < rank(entries[i]) ||
				(rank(entries[j]) == rank(entries[i]) && entries[j].startedAt < entries[i].startedAt) {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}

	for _, e := range entries {
		if size <= maxRuns {
			break
		}
		registry.Delete(e.id)
		size--
	}
}
