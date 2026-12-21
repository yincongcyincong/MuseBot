package robot

import (
	"testing"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"
	"github.com/slack-go/slack/slackevents"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

func setupCronTest(t *testing.T) {
	t.Helper()
	old, prev, base := Cron, db.DB, conf.BaseConfInfo
	conf.BaseConfInfo = &conf.BaseConf{DBType: "sqlite3", DBConf: ":memory:", BotName: "cron-test"}
	db.InitTable()
	db.DB.SetMaxOpenConns(1)
	Cron = cron.New(cron.WithSeconds())
	t.Cleanup(func() { db.DB.Close(); Cron, db.DB, conf.BaseConfInfo = old, prev, base })
}

func TestChatCronLifecycle(t *testing.T) {
	setupCronTest(t)
	for _, tc := range []struct {
		name          string
		bot           Robot
		target, group string
	}{
		{"telegram private", &TelegramRobot{Update: tg.Update{Message: &tg.Message{From: &tg.User{ID: 7}, Chat: &tg.Chat{Type: "private", ID: 7}}}}, "7", ""},
		{"telegram group", &TelegramRobot{Update: tg.Update{Message: &tg.Message{From: &tg.User{ID: 7}, Chat: &tg.Chat{Type: "group", ID: -9}}}}, "", "-9"},
		{"qq group", &PersonalQQRobot{Msg: &QQMessage{UserID: "7", MessageType: "group", GroupId: "9"}}, "", "9"},
		{"qq private", &PersonalQQRobot{Msg: &QQMessage{UserID: "7", MessageType: "private"}}, "7", ""},
		{"slack", &SlackRobot{Event: &slackevents.MessageEvent{User: "7", Channel: "room"}}, "room", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := NewRobot(WithRobot(tc.bot))
			defer info.Cancel()
			if q, ok := tc.bot.(*PersonalQQRobot); ok {
				q.Robot = info
			}
			id, err := info.InsertCron("0 0 8 * * *", "daily")
			require.NoError(t, err)
			saved, err := db.GetCronByID(id)
			require.NoError(t, err)
			require.Equal(t, tc.target, saved.TargetID)
			require.Equal(t, tc.group, saved.GroupID)
			require.Equal(t, tc.bot.platform(), saved.Type)
			require.Equal(t, "7", saved.CreateBy)
			require.Len(t, Cron.Entries(), 1)
			action := &param.ConversationConfigAction{ID: param.ConversationConfigID(id), Operation: "update", Prompt: "changed"}
			_, err = info.executeConversationCronAction(action, "7")
			require.NoError(t, err)
			require.Len(t, Cron.Entries(), 1)
			require.NotEqual(t, saved.CronJobId, int64(Cron.Entries()[0].ID))
			for _, step := range []struct {
				op    string
				count int
			}{{"disable", 0}, {"disable", 0}, {"enable", 1}, {"enable", 1}, {"delete", 0}} {
				action.Operation = step.op
				_, err = info.executeConversationCronAction(action, "7")
				require.NoError(t, err)
				require.Len(t, Cron.Entries(), step.count)
			}
			_, err = db.GetCronByID(id)
			require.Error(t, err)
		})
	}
}
