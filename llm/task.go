package llm

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/taskflow"
	"github.com/yincongcyincong/MuseBot/utils"
	"github.com/yincongcyincong/MuseBot/websearch"
)

type LLMTaskReq struct {
	// One identity per standalone research run, shared by all of its agents.
	searchSession websearch.Session

	MessageChan chan *param.MsgInfo
	HTTPMsgChan chan string
	Content     string
	Model       string
	PerMsgLen   int

	// Images carries the picture under discussion: the one attached to the
	// task message, else the latest image in the user's chat history.
	Images [][]byte

	UserId string
	ChatId string
	MsgId  string

	Cs  *param.ContextState
	Ctx context.Context

	// ConfigExecutor runs MuseBot configuration actions requested inside the
	// task workflow; injected by the robot layer.
	ConfigExecutor func(action *param.ConversationConfigAction, approve TaskApprovalFunc) (string, error)

	// Tracker reports the workflow progress to the taskflow registry for the
	// admin flow view. Nil (tests, internal callers) disables tracking; every
	// Tracker method is nil-receiver safe.
	Tracker *taskflow.Tracker
}

type Task struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TaskInfo struct {
	Plan []*Task `json:"plan"`
}

type TaskResult struct {
	TaskName   string
	TaskResult string
}

// errStepFailed marks a plan step that cannot complete (LLM request error or
// every tool call in it failed). Reflection can replace the failed step and
// the steps that depend on it.
var errStepFailed = errors.New("task step failed")

// stepToolFailure reports whether the step agent finished but every tool call
// it made failed (permission denials, missing tools): the step produced
// nothing usable even though the agent itself answered.
func stepToolFailure(llm *LLM) error {
	if llm != nil && llm.toolCalls > 0 && llm.toolFails == llm.toolCalls {
		return fmt.Errorf("all %d tool calls failed", llm.toolCalls)
	}
	return nil
}

// ExecuteTask runs the workflow and reports the outcome to the taskflow
// registry: terminal state (DONE / FAILED / CANCELED) plus the final answer.
// The terminal report is deferred so even a panic inside the workflow leaves
// the run in a terminal state instead of "running" forever; the panic is
// converted to an error carrying the stack for the robot layer to log.
func (d *LLMTaskReq) ExecuteTask() (err error) {
	start := time.Now()
	d.Tracker.RunStarted()

	var planner *LLM
	var stepErr error
	var recovery string

	defer func() {
		state, errMsg := taskflow.StateDone, ""
		if p := recover(); p != nil {
			state = taskflow.StateFailed
			errMsg = fmt.Sprintf("panic: %v", p)
			err = fmt.Errorf("task panic: %v\n%s", p, debug.Stack())
		} else if err != nil {
			state = taskflow.StateFailed
			errMsg = err.Error()
		} else if stepErr != nil {
			state, errMsg = taskflow.StateFailed, stepErr.Error()
		}
		// a cancelled context means the request was torn down, not that the
		// plan itself failed — report it as canceled so the flow view stays
		// honest
		if d.Ctx != nil && d.Ctx.Err() != nil {
			state = taskflow.StateCanceled
			errMsg = ""
		}
		finalResult := ""
		if planner != nil {
			finalResult = planner.WholeContent
		}
		metrics.TaskRuns.WithLabelValues(state).Inc()
		if state == taskflow.StateCanceled && (stepErr != nil || recovery != "") {
			recovery = "canceled"
		}
		if recovery != "" {
			metrics.TaskRecovery.WithLabelValues(recovery).Inc()
		}
		metrics.TaskDuration.WithLabelValues(state).Observe(time.Since(start).Seconds())
		d.Tracker.Finish(state, finalResult, errMsg)
	}()

	err = d.executeTask(&planner, &stepErr, &recovery)
	return err
}

func (d *LLMTaskReq) executeTask(plannerOut **LLM, stepErr *error, recovery *string) error {
	logger.InfoCtx(d.Ctx, "task content", "content", d.Content)

	// research is not a separate phase: the planner decides whether a web
	// search step is needed and assigns the web_search agent like any other
	machine := newTaskStateMachine()
	if err := machine.beginPlan(); err != nil {
		return err
	}
	d.Tracker.Stage(taskflow.StatePlan)

	planner, plan, err := d.planTask(machine)
	if err != nil {
		return err
	}
	*plannerOut = planner

	for machine.state == TaskStatePlan {
		if err := machine.beginExecutionLoop(); err != nil {
			return err
		}
		d.Tracker.Stage(taskflow.StateExecute)
		d.Tracker.LoopStarted(machine.executionLoop, machine.maxExecutionLoops)

		executionErr := d.executePlan(machine, plan)
		if executionErr != nil && !errors.Is(executionErr, errStepFailed) {
			return executionErr
		}
		if err := d.Ctx.Err(); err != nil {
			return err
		}
		if *stepErr != nil && executionErr == nil {
			*recovery = "recovered"
		}
		*stepErr = executionErr

		if machine.executionLoop >= machine.maxExecutionLoops {
			if executionErr != nil {
				*recovery = "exhausted"
			}
			break
		}
		if executionErr == nil && len(plan.Plan) == 1 {
			break
		}

		if err := machine.transition(TaskStateReflect); err != nil {
			return err
		}
		d.Tracker.Stage(taskflow.StateReflect)
		plan, err = d.reflectTask(planner, machine, executionErr != nil)
		if err != nil {
			if executionErr == nil || d.Ctx.Err() != nil {
				return err
			}
			*stepErr = fmt.Errorf("%w; reflection failed: %w", executionErr, err)
			*recovery = "reflection_error"
			break
		}
		if len(plan.Plan) == 0 {
			if executionErr != nil {
				*recovery = "no_plan"
			}
			break
		}
		d.Tracker.PlanCreated(taskflowSteps(plan))

		if err := machine.transition(TaskStatePlan); err != nil {
			return err
		}
		d.Tracker.Stage(taskflow.StatePlan)
		planOutput := formatTaskPlan(plan)
		planner.DirectSendMsg(planOutput, false)
		planner.LLMClient.GetMessage(openai.ChatMessageRoleAssistant, planOutput)
	}

	if machine.state != TaskStateSummarize {
		if err := machine.transition(TaskStateSummarize); err != nil {
			return err
		}
		d.Tracker.Stage(taskflow.StateSummarize)
	}
	if err := d.summarizeTask(planner, machine); err != nil {
		return err
	}
	if err := machine.finish(); err != nil {
		return err
	}
	// Save the actual question for follow-ups, not the internal summary prompt.
	planner.Content = d.Content
	return planner.InsertOrUpdate()
}

// taskflowSteps converts a parsed plan into tracking steps (all pending)
func taskflowSteps(plan *TaskInfo) []taskflow.TaskStep {
	if plan == nil {
		return nil
	}
	steps := make([]taskflow.TaskStep, 0, len(plan.Plan))
	for _, task := range plan.Plan {
		if task == nil {
			continue
		}
		steps = append(steps, taskflow.TaskStep{
			Name:        task.Name,
			Description: task.Description,
			Status:      taskflow.StepPending,
		})
	}
	return steps
}

func (d *LLMTaskReq) taskAgentParams() []map[string]string {
	agents := make([]map[string]string, 0)
	conf.TaskTools.Range(func(name, value any) bool {
		tool := value.(*conf.AgentInfo)
		agents = append(agents, map[string]string{
			"tool_name": name.(string),
			"tool_desc": tool.Description,
		})
		return true
	})
	sort.Slice(agents, func(left, right int) bool {
		return agents[left]["tool_name"] < agents[right]["tool_name"]
	})
	return agents
}

func (d *LLMTaskReq) newTaskLLM(prompt string, tool *conf.AgentInfo, streaming bool) *LLM {
	options := []Option{
		WithUserId(d.UserId),
		WithChatId(d.ChatId),
		WithMsgId(d.MsgId),
		WithContent(prompt),
		WithPerMsgLen(d.PerMsgLen),
		WithContext(d.Ctx),
		WithCS(d.Cs),
		WithTools(tool.ToolSet()),
		WithToolApprovals(true),
	}
	if streaming {
		options = append(options, WithMessageChan(d.MessageChan), WithHTTPMsgChan(d.HTTPMsgChan))
	}
	if d.ConfigExecutor != nil {
		options = append(options, WithConfigExecutor(d.ConfigExecutor))
	}

	if d.Tracker != nil {
		options = append(options, WithTaskTracker(d.Tracker))
	}
	llm := NewLLM(options...)
	llm.searchSession = &d.searchSession
	if tool == nil {
		// the planner (and fallback agents without a tool) sees recent chat
		// history so references like "the cron task I created earlier"
		// resolve against previous conversations
		llm.appendHistory(d.UserId)
	}
	if len(d.Images) > 0 {
		llm.LLMClient.GetImageMessage(d.Images, prompt)
	} else {
		llm.LLMClient.GetMessage(openai.ChatMessageRoleUser, prompt)
	}
	llm.LLMClient.GetModel(llm)
	return llm
}

func (d *LLMTaskReq) syncTaskLLM(llm *LLM) (string, error) {
	metrics.APIRequestCount.WithLabelValues(llm.Model).Inc()
	content, err := llm.LLMClient.SyncSend(d.Ctx, llm)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		return "", fmt.Errorf("task state returned an empty response")
	}
	return content, nil
}

// retryTaskRequest reruns a task-stage LLM request when it fails, so a
// transient API error does not abort the whole task run.
func (d *LLMTaskReq) retryTaskRequest(stage string, fn func() error) error {
	retryTimes := conf.BaseConfInfo.LLMRetryTimes
	if retryTimes <= 0 {
		retryTimes = 1
	}
	var err error
	for attempt := 0; attempt < retryTimes; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(conf.BaseConfInfo.LLMRetryInterval) * time.Millisecond)
		}
		err = fn()
		if err == nil {
			return nil
		}
		// a cancelled or expired context fails every attempt instantly, so
		// retrying cannot succeed; surface the error right away
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		logger.WarnCtx(d.Ctx, "task llm request fail, retrying", "stage", stage, "attempt", attempt+1, "err", err)
	}
	return err
}

// sendProgress pushes a short status message to the user's chat while the
// task workflow advances between stages, so long-running tasks stay responsive.
func (d *LLMTaskReq) sendProgress(message string) {
	if message == "" {
		return
	}
	perMsgLen := d.PerMsgLen
	if perMsgLen == 0 {
		perMsgLen = OneMsgLen
	}
	if len(message) > perMsgLen {
		// cut on a rune boundary so multi-byte characters stay intact
		message = utils.TruncateUTF8(message, perMsgLen)
	}

	if d.MessageChan != nil {
		d.MessageChan <- &param.MsgInfo{
			Content:  message,
			Finished: true,
		}
	}
	if d.HTTPMsgChan != nil {
		d.HTTPMsgChan <- message
	}
}

func (d *LLMTaskReq) planTask(machine *taskStateMachine) (*LLM, *TaskInfo, error) {
	if err := machine.requireState(TaskStatePlan); err != nil {
		return nil, nil, err
	}
	var lastErr error
	d.sendProgress(i18n.GetMessage("task_progress_plan", nil))
	for attempt := 0; attempt < 2; attempt++ {
		taskParam := map[string]interface{}{
			"user_task":    d.Content,
			"assign_param": d.taskAgentParams(),
		}
		prompt := i18n.GetMessage("task_state_plan_prompt", taskParam)
		// the planner is reused by summarizeTask, which streams its answer to the
		// user, so it must be created with the parent's channels attached
		llm := d.newTaskLLM(prompt, nil, d.MessageChan != nil || d.HTTPMsgChan != nil)
		var content string
		err := d.retryTaskRequest("plan", func() error {
			var syncErr error
			content, syncErr = d.syncTaskLLM(llm)
			return syncErr
		})
		if err != nil {
			return nil, nil, err
		}

		plan := new(TaskInfo)
		if err := extractTaskJSON(content, plan); err == nil {
			err = validateTaskPlan(plan, true)
		}
		if err == nil {
			planOutput := formatTaskPlan(plan)
			llm.DirectSendMsg(planOutput, false)
			llm.LLMClient.GetMessage(openai.ChatMessageRoleAssistant, planOutput)
			d.Tracker.PlanCreated(taskflowSteps(plan))
			return llm, plan, nil
		}
		lastErr = err
		logger.WarnCtx(d.Ctx, "invalid task plan", "attempt", attempt+1, "err", err)
	}
	return nil, nil, fmt.Errorf("invalid task plan: %w", lastErr)
}

func (d *LLMTaskReq) executePlan(machine *taskStateMachine, plan *TaskInfo) error {
	if err := machine.requireState(TaskStateExecute); err != nil {
		return err
	}
	for i, task := range plan.Plan {
		toolValue, loaded := conf.TaskTools.Load(task.Name)
		var tool *conf.AgentInfo
		if loaded {
			tool = toolValue.(*conf.AgentInfo)
		}

		d.sendProgress(i18n.GetMessage("task_progress_execute", map[string]interface{}{
			"index":       i + 1,
			"total":       len(plan.Plan),
			"name":        task.Name,
			"description": task.Description,
		}))
		taskParam := map[string]interface{}{
			"user_task":        d.Content,
			"agent_name":       task.Name,
			"task_description": task.Description,
			"completed_tasks":  formatTaskResults(machine.completedResults),
		}
		prompt := i18n.GetMessage("task_state_execute_prompt", taskParam)
		if tool != nil && tool.Instructions != "" {
			prompt = tool.Instructions + "\n\n" + prompt
		}

		llm := d.newTaskLLM(prompt, tool, true)
		d.Tracker.StepStarted(i, task.Name)
		var result string
		err := d.retryTaskRequest("execute", func() error {
			var syncErr error
			result, syncErr = d.syncTaskLLM(llm)
			return syncErr
		})
		// the agent answered, but every tool call it made failed: the step
		// produced nothing usable — treat it as a failed step
		if err == nil {
			err = stepToolFailure(llm)
		}
		if err != nil {
			d.Tracker.StepFinished(i, task.Name, result, err)
			failureNote := err.Error()
			if detail := strings.TrimSpace(result); detail != "" {
				failureNote += "\n" + detail
			}
			for _, pending := range plan.Plan[i+1:] {
				failureNote += fmt.Sprintf("\nPending step [%s]: %s", pending.Name, pending.Description)
			}
			machine.completedResults = append(machine.completedResults, TaskResult{
				TaskName:   task.Name,
				TaskResult: "(step failed) " + failureNote,
			})
			return fmt.Errorf("%w: %s: %w", errStepFailed, task.Name, err)
		}
		d.Tracker.StepFinished(i, task.Name, result, nil)
		// give the user visibility into what the agent actually did: one
		// message per finished step, capped by sendProgress at the IM's
		// per-message length (d.PerMsgLen)
		d.sendProgress(i18n.GetMessage("task_progress_thinking", map[string]interface{}{
			"index":    i + 1,
			"total":    len(plan.Plan),
			"name":     task.Name,
			"thinking": result,
		}))
		d.sendProgress(i18n.GetMessage("task_progress_execute_done", map[string]interface{}{
			"index": i + 1,
			"total": len(plan.Plan),
			"name":  task.Name,
		}))
		machine.completedResults = append(machine.completedResults, TaskResult{
			TaskName:   task.Name,
			TaskResult: result,
		})
	}
	return nil
}

func (d *LLMTaskReq) reflectTask(planner *LLM, machine *taskStateMachine, repairing bool) (*TaskInfo, error) {
	if err := machine.requireState(TaskStateReflect); err != nil {
		return nil, err
	}
	taskParam := map[string]interface{}{
		"user_task":       d.Content,
		"completed_tasks": formatTaskResults(machine.completedResults),
		"execution_loop":  machine.executionLoop,
	}
	prompt := i18n.GetMessage("task_state_reflect_prompt", taskParam)
	if repairing {
		prompt += "\nThe latest execution stopped at a failed step. Use the failure details to plan a correction or an alternative. Include any skipped steps still needed to complete the user's task. Return an empty plan only if you cannot propose a correction."
	}
	d.sendProgress(i18n.GetMessage("task_progress_reflect", nil))
	planner.LLMClient.GetMessage(openai.ChatMessageRoleUser, prompt)
	planner.Content = prompt
	planner.LLMClient.GetModel(planner)

	var content string
	var plan *TaskInfo
	err := d.retryTaskRequest("reflect", func() error {
		var syncErr error
		content, syncErr = d.syncTaskLLM(planner)
		if syncErr != nil {
			return syncErr
		}
		plan = new(TaskInfo)
		if err := extractTaskJSON(content, plan); err != nil {
			return err
		}
		return validateTaskPlan(plan, false)
	})
	if err != nil {
		return nil, err
	}
	if len(plan.Plan) > 0 {
		planner.LLMClient.GetMessage(openai.ChatMessageRoleAssistant, formatTaskPlan(plan))
	} else {
		planner.LLMClient.GetMessage(openai.ChatMessageRoleAssistant, content)
	}
	return plan, nil
}

func (d *LLMTaskReq) summarizeTask(planner *LLM, machine *taskStateMachine) error {
	if err := machine.requireState(TaskStateSummarize); err != nil {
		return err
	}
	taskParam := map[string]interface{}{
		"user_task":       d.Content,
		"completed_tasks": formatTaskResults(machine.completedResults),
	}
	prompt := i18n.GetMessage("task_state_summary_prompt", taskParam)
	d.sendProgress(i18n.GetMessage("task_progress_summarize", nil))
	planner.LLMClient.GetMessage(openai.ChatMessageRoleUser, prompt)
	planner.Content = prompt
	planner.LLMClient.GetModel(planner)

	metrics.APIRequestCount.WithLabelValues(planner.Model).Inc()
	return d.retryTaskRequest("summarize", func() error {
		return planner.LLMClient.Send(d.Ctx, planner)
	})
}

func formatTaskResults(results []TaskResult) string {
	if len(results) == 0 {
		return "(none)"
	}
	var output strings.Builder
	for _, result := range results {
		fmt.Fprintf(&output, "- [%s]\n%s\n", result.TaskName, result.TaskResult)
	}
	return strings.TrimRight(output.String(), "\n")
}
