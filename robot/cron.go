package robot

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
)

var Cron *cron.Cron

func InitCron() {
	// create and start the scheduler before anything else: chat-side cron
	// commands must never see a nil Cron during the startup window, and a
	// failed db load must leave an empty-but-working scheduler, not a nil one
	Cron = cron.New(cron.WithSeconds())
	Cron.Start()

	time.Sleep(10 * time.Second)

	cronJobs, err := db.GetCronsByPage(1, 10000, "", "")
	for retry := 0; err != nil && retry < 5; retry++ {
		logger.Error("get crons error, retrying", "err", err, "retry", retry+1)
		time.Sleep(30 * time.Second)
		cronJobs, err = db.GetCronsByPage(1, 10000, "", "")
	}
	if err != nil {
		logger.Error("get crons error, give up; scheduler stays empty", "err", err)
		return
	}

	for _, c := range cronJobs {
		if c.Status == 1 && CronReady(&c) {
			if err := AddCron(&c); err != nil {
				logger.Error("restore cron failed", "cron_id", c.ID, "err", err)
			}
		}
	}
}

// CronReady checks the scheduler and message fields. Callers decide whether
// the row should be active, since enabling starts with a disabled row.
func CronReady(c *db.Cron) bool {
	return Cron != nil && c.CronSpec != "" && c.Type != "" && c.Prompt != ""
}

func RemoveCronSchedule(c *db.Cron) {
	if Cron != nil && c.Status == 1 && c.CronJobId > 0 {
		Cron.Remove(cron.EntryID(c.CronJobId))
	}
}

// Retain the database identity with the job. Scheduler entry IDs are local to
// one process and can be reused on restart.
type cronJob struct{ task *db.Cron }

func (j cronJob) Run() { ExecCron(j.task) }

// An explicit clear passes zero. Only unschedule jobs after the write succeeds.
func deleteUserCrons(owner string, id int64) error {
	var filter string
	if id != 0 {
		filter = strconv.FormatInt(id, 10)
	}
	var entries []cron.Entry
	if Cron != nil {
		entries = Cron.Entries()
	}
	if err := db.DeleteCronByCreateBy(owner, filter); err != nil {
		return err
	}
	for _, entry := range entries {
		job, ok := entry.Job.(cronJob)
		if !ok || job.task.FromBot != conf.BaseConfInfo.BotName || job.task.CreateBy != owner {
			continue
		}
		if id == 0 || job.task.ID == id {
			Cron.Remove(entry.ID)
		}
	}
	return nil
}

func AddCron(cronInfo *db.Cron) error {
	// InitCron creates the scheduler, chat side cron edits can get here before
	// that happened; without a scheduler the row is stored but not scheduled
	if Cron == nil {
		return errors.New("cron scheduler is not ready yet")
	}

	cronJobId, err := Cron.AddJob(cronInfo.CronSpec, cronJob{task: cronInfo})
	if err != nil {
		return err
	}

	return db.UpdateCronJobId(cronInfo.ID, int(cronJobId))
}

func ExecCron(c *db.Cron) {
	// one log id per cron fire, reused by every synthetic robot below so the
	// whole fire is traceable as one unit
	ctx := context.WithValue(context.WithValue(context.Background(),
		"bot_name", conf.BaseConfInfo.BotName), "log_id", uuid.New().String())
	logger.InfoCtx(ctx, "exec cron", "cron", c.CronName, "cronSpec",
		c.CronSpec, "type", c.Type, "targetId", c.TargetID, "groupId", c.GroupID)
	dispatchTask(ctx, c, (*RobotInfo).Exec)
}

// ExecWebhook runs a rendered webhook prompt through the same synthetic robot
// path as cron. Only the log id is carried over from the HTTP request context:
// the request itself is cancelled as soon as the trigger is acknowledged.
func ExecWebhook(ctx context.Context, wh *db.Webhook, prompt string) {
	_, logId := logger.GetBotNameAndLogId(ctx)
	execCtx := context.WithValue(context.WithValue(context.Background(),
		"bot_name", conf.BaseConfInfo.BotName), "log_id", logId)
	logger.InfoCtx(execCtx, "exec webhook", "webhook", wh.WebhookName, "type", wh.Type,
		"targetId", wh.TargetID, "groupId", wh.GroupID, "promptLength", len(prompt))
	dispatchTask(execCtx, &db.Cron{
		Type:     wh.Type,
		TargetID: wh.TargetID,
		GroupID:  wh.GroupID,
		Command:  wh.Command,
		Prompt:   prompt,
		CreateBy: wh.CreateBy,
	}, (*RobotInfo).Exec)
}
