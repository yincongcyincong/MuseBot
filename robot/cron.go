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

func CronReady(c *db.Cron) bool {
	return Cron != nil && c.CronSpec != "" && c.Type != "" && c.Prompt != ""
}

func RemoveCronSchedule(c *db.Cron) {
	if Cron != nil && c.Status == 1 && c.CronJobId > 0 {
		Cron.Remove(cron.EntryID(c.CronJobId))
	}
}

type cronJob struct{ task *db.Cron }

func (j cronJob) Run() { ExecCron(j.task) }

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
	ctx := context.WithValue(context.WithValue(context.Background(),
		"bot_name", conf.BaseConfInfo.BotName), "log_id", uuid.New().String())
	logger.InfoCtx(ctx, "exec cron", "cron", c.CronName, "cronSpec",
		c.CronSpec, "type", c.Type, "targetId", c.TargetID, "groupId", c.GroupID)
	dispatchTask(ctx, c, (*RobotInfo).Exec)
}

func ExecWebhook(ctx context.Context, wh *db.Webhook, prompt string) {
	execWebhook(ctx, wh, prompt, (*RobotInfo).Exec)
}

func execWebhook(ctx context.Context, wh *db.Webhook, prompt string, run func(*RobotInfo)) {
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
	}, func(r *RobotInfo) {
		r.cs.External = true
		run(r)
	})
}
