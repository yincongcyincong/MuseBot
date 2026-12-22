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
	searchSession websearch.Session

	MessageChan chan *param.MsgInfo
	HTTPMsgChan chan string
	Content     string
	Model       string
	PerMsgLen   int

	Images [][]byte

	UserId string
	ChatId string
	MsgId  string

	Cs  *param.ContextState
	Ctx context.Context

	ConfigExecutor func(action *param.ConversationConfigAction, approve TaskApprovalFunc) (string, error)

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

var errStepFailed = errors.New("task step failed")

func stepToolFailure(llm *LLM) error {
	if llm != nil && llm.toolCalls > 0 && llm.toolFails == llm.toolCalls {
		return fmt.Errorf("all %d tool calls failed", llm.toolCalls)
	}
	return nil
}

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
	planner.Content = d.Content
	return planner.InsertOrUpdate()
}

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
		llm.appendHistory(d.UserId)
	}
	llm.appendUserPrompt(prompt, d.Images)
	llm.LLMClient.GetModel(llm)
	return llm
}

func (d *LLMTaskReq) syncTaskLLM(stage string, llm *LLM, validate func(string) error) (string, error) {
	var content string
	err := d.retryTaskRequest(stage, func() error {
		metrics.APIRequestCount.WithLabelValues(llm.Model).Inc()
		reply, err := llm.LLMClient.SyncSend(d.Ctx, llm)
		if err != nil {
			return err
		}
		if strings.TrimSpace(reply) == "" {
			return fmt.Errorf("task state returned an empty response")
		}
		content = reply
		if validate != nil {
			return validate(reply)
		}
		return nil
	})
	return content, err
}

func (d *LLMTaskReq) retryTaskRequest(stage string, fn func() error) error {
	retryTimes := max(1, conf.BaseConfInfo.LLMRetryTimes)
	var err error
	for attempt := range retryTimes {
		if attempt > 0 {
			time.Sleep(time.Duration(conf.BaseConfInfo.LLMRetryInterval) * time.Millisecond)
		}
		err = fn()
		if err == nil {
			return nil
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		logger.WarnCtx(d.Ctx, "task llm request fail, retrying", "stage", stage, "attempt", attempt+1, "err", err)
	}
	return err
}

func (d *LLMTaskReq) sendProgress(message string) {
	if message == "" {
		return
	}
	perMsgLen := d.PerMsgLen
	if perMsgLen == 0 {
		perMsgLen = OneMsgLen
	}
	if len(message) > perMsgLen {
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
		llm := d.newTaskLLM(prompt, nil, d.MessageChan != nil || d.HTTPMsgChan != nil)
		content, err := d.syncTaskLLM("plan", llm, nil)
		if err != nil {
			return nil, nil, err
		}

		plan := new(TaskInfo)
		if err = extractTaskJSON(content, plan); err == nil {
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
		result, err := d.syncTaskLLM("execute", llm, nil)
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

	var plan *TaskInfo
	content, err := d.syncTaskLLM("reflect", planner, func(content string) error {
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
