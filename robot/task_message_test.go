package robot

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/work"
	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/client"
	"github.com/slack-go/slack"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestTaskMessages(t *testing.T) {
	telegram, ding, feishu, sl := GetTelegramBot(), DingBotClient, LarkBotClient, SlackClient
	wx, corp := OfficialAccountApp, ComWechatApp
	t.Cleanup(func() {
		setTelegramBot(telegram)
		DingBotClient, LarkBotClient, SlackClient = ding, feishu, sl
		OfficialAccountApp, ComWechatApp = wx, corp
	})
	setTelegramBot(new(tg.BotAPI))
	DingBotClient, LarkBotClient, SlackClient = new(client.StreamClient), new(lark.Client), new(slack.Client)
	OfficialAccountApp, ComWechatApp = new(officialAccount.OfficialAccount), new(work.Work)
	for _, tc := range []struct {
		platform, ids string
		want          []string
	}{
		{param.Telegram, " 2,,bad,0,3 ", []string{"2/2", "3/3", "-4/1"}},
		{param.PersonalQQ, " 2,,3 ", []string{"-4/1", "bad/1", "0/1", "/2", "/3"}},
		{param.Ding, " 2,,3 ", []string{" 2/1", "/1", "3 /1"}},
		{param.Lark, " 2,,3 ", []string{"2/1", "3/1"}},
		{param.Slack, " 2,,3 ", []string{"2/1", "3/1"}},
		{param.Wechat, " 2,,3 ", []string{"2/2", "3/3"}},
		{param.ComWechat, " 2,,3 ", []string{"2/2", "3/3"}},
		{"unknown", "2", nil},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			c := &db.Cron{Type: tc.platform, TargetID: tc.ids, GroupID: " -4, ,bad,0", CreateBy: "1", Command: "/chat", Prompt: "你好 \"world\""}
			var got []string
			ctx := context.WithValue(t.Context(), "log_id", "fire")
			dispatchTask(ctx, c, func(info *RobotInfo) {
				defer info.Cancel()
				require.True(t, info.cs.SkipCheck)
				require.False(t, info.cs.UseRecord)
				require.Equal(t, "fire", info.Ctx.Value("log_id"))
				require.Equal(t, c.Type, info.GetPlatform())
				dest, _, sender := info.GetChatIdAndMsgIdAndUserID()
				var text string
				switch bot := info.Robot.(type) {
				case *TelegramRobot:
					text = bot.Update.Message.Text
				case *PersonalQQRobot:
					dest = bot.Msg.GroupId
					text = bot.Msg.Message[0].Data.Text
				case *DingRobot:
					dest = bot.Message.SessionWebhook
					text = bot.Message.Text.Content
				case *LarkRobot:
					var body MessageText
					require.NoError(t, json.Unmarshal([]byte(*bot.Message.Event.Message.Content), &body))
					text = body.Text
				case *SlackRobot:
					text = bot.Event.Text
				case *WechatRobot:
					text = bot.TextMsg.Content
				case *ComWechatRobot:
					text = bot.TextMsg.Content
				}
				require.Equal(t, c.Command+" "+c.Prompt, text)
				got = append(got, dest+"/"+sender)
			})
			require.Equal(t, tc.want, got)
		})
	}
	setTelegramBot(nil)
	DingBotClient, LarkBotClient, SlackClient = nil, nil, nil
	OfficialAccountApp, ComWechatApp = nil, nil
	for _, platform := range []string{param.Telegram, param.Ding, param.Lark, param.Slack, param.Wechat, param.ComWechat} {
		dispatchTask(t.Context(), &db.Cron{Type: platform, TargetID: "2"}, func(*RobotInfo) { t.Fatalf("%s dispatched without client", platform) })
	}
}

func TestWebhookRunsAsExternalCaller(t *testing.T) {
	telegram := GetTelegramBot()
	t.Cleanup(func() { setTelegramBot(telegram) })
	setTelegramBot(new(tg.BotAPI))

	ctx := context.WithValue(t.Context(), "log_id", "hook")
	var runs int
	execWebhook(ctx, &db.Webhook{Type: param.Telegram, TargetID: "2", GroupID: "-4", CreateBy: "1", Command: "/task"}, "do it",
		func(info *RobotInfo) {
			defer info.Cancel()
			runs++
			require.True(t, info.cs.External)
			require.True(t, info.cs.SkipCheck)
		})
	require.Equal(t, 2, runs)

	dispatchTask(ctx, &db.Cron{Type: param.Telegram, TargetID: "2"}, func(info *RobotInfo) {
		defer info.Cancel()
		require.False(t, info.cs.External)
	})
}
