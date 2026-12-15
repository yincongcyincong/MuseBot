package robot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/contract"
	wx "github.com/ArtisanCloud/PowerWeChat/v3/src/work/server/handlers/models"
	"github.com/bwmarrin/discordgo"
	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	im "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tencent-connect/botgo/dto"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/param"
)

type routingEvent struct{ contract.EventInterface }

func (routingEvent) GetFromUserName() string { return "sender" }

func TestPlatformRouting(t *testing.T) {
	chat, msg, user := "chat", "msg", "user"
	lark := &im.P2MessageReceiveV1{Event: &im.P2MessageReceiveV1Data{
		Message: &im.EventMessage{ChatId: &chat, MessageId: &msg},
		Sender:  &im.EventSender{SenderId: &im.UserId{UserId: &user}},
	}}
	post := &tg.Message{Chat: &tg.Chat{ID: -10}, MessageID: 21}
	callback := &tg.CallbackQuery{From: &tg.User{ID: 12}, Message: &tg.Message{Chat: &tg.Chat{ID: 11}, MessageID: 22}}
	webhook := &discordgo.MessageCreate{Message: &discordgo.Message{ChannelID: chat, ID: msg}}
	inter := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		ChannelID: "channel", User: &discordgo.User{ID: "guest"}, Member: &discordgo.Member{User: &discordgo.User{ID: user}},
	}}
	for _, tc := range []struct {
		name                      string
		bot                       Robot
		platform, chat, msg, user string
	}{
		{"unset", nil, "unknown", "", "", ""},
		{"telegram post without sender", &TelegramRobot{Update: tg.Update{Message: post}}, param.Telegram, "-10", "21", ""},
		{"telegram inline", &TelegramRobot{Update: tg.Update{CallbackQuery: &tg.CallbackQuery{From: &tg.User{ID: 12}}}}, param.Telegram, "", "", "12"},
		{"telegram callback wins", &TelegramRobot{Update: tg.Update{Message: post, CallbackQuery: callback}}, param.Telegram, "11", "22", "12"},
		{"discord webhook", &DiscordRobot{Msg: webhook}, param.Discord, chat, msg, ""},
		{"discord member wins", &DiscordRobot{Msg: webhook, Inter: inter}, param.Discord, "channel", msg, user},
		{"slack slash command", &SlackRobot{Event: &slackevents.MessageEvent{EventTimeStamp: msg}, CmdEvent: &slack.SlashCommand{ChannelID: chat, UserID: user}}, param.Slack, chat, msg, user},
		{"lark", &LarkRobot{Message: lark}, param.Lark, chat, msg, user},
		{"ding", &DingRobot{Message: &chatbot.BotCallbackDataModel{ConversationId: chat, MsgId: msg, SenderId: user}}, param.Ding, chat, msg, user},
		{"work wechat", &ComWechatRobot{Event: routingEvent{}, TextMsg: &wx.MessageText{MsgID: msg}}, param.ComWechat, "sender", msg, "sender"},
		{"wechat voice wins", &WechatRobot{Event: routingEvent{}, ImageMsg: &wx.MessageImage{MsgID: "image"}, VoiceMsg: &wx.MessageVoice{MsgID: msg}}, param.Wechat, "sender", msg, "sender"},
		{"qq guild", &QQRobot{ATMessage: &dto.WSATMessageData{GuildID: chat, ID: msg, Author: &dto.User{ID: user}}}, param.QQ, chat, msg, user},
		{"personal qq", &PersonalQQRobot{Msg: &QQMessage{Raw: RawMessage{PeerUid: chat}, MessageID: msg, UserID: user}}, param.PersonalQQ, chat, msg, user},
		{"web", &Web{RealUserId: user}, "web", user, user, user},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := &RobotInfo{Robot: tc.bot, Ctx: t.Context()}
			assert.Equal(t, tc.platform, info.GetPlatform())
			c, m, u := info.GetChatIdAndMsgIdAndUserID()
			assert.Equal(t, [3]string{tc.chat, tc.msg, tc.user}, [3]string{c, m, u})
		})
	}
}

func TestRoutingSendMsg(t *testing.T) {
	recorder := httptest.NewRecorder()
	info := &RobotInfo{Robot: &Web{W: recorder, Flusher: recorder}, Ctx: t.Context()}
	assert.Empty(t, info.SendMsg("", "web reply", "", "", nil))
	assert.True(t, recorder.Flushed)
	assert.Equal(t, "web reply", recorder.Body.String())

	keyboard := tg.NewInlineKeyboardMarkup(tg.NewInlineKeyboardRow(tg.NewInlineKeyboardButtonData("Gemini", "gemini")))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/bottest/sendMessage", r.URL.Path)
		assert.Equal(t, "-10", r.FormValue("chat_id"))
		assert.Equal(t, "21", r.FormValue("reply_to_message_id"))
		assert.Equal(t, tg.ModeMarkdown, r.FormValue("parse_mode"))
		assert.Equal(t, "*reply*", r.FormValue("text"))
		var got tg.InlineKeyboardMarkup
		assert.NoError(t, json.Unmarshal([]byte(r.FormValue("reply_markup")), &got))
		assert.Equal(t, keyboard, got)
		fmt.Fprint(w, `{"ok":true,"result":{"message_id":22}}`)
	}))
	defer srv.Close()
	bot := &tg.BotAPI{Token: "test", Client: srv.Client()}
	bot.SetAPIEndpoint(srv.URL + "/bot%s/%s")
	info.Robot = &TelegramRobot{Bot: bot}
	assert.Equal(t, "22", info.SendMsg("-10", "*reply*", "21", tg.ModeMarkdown, &keyboard))
}

func TestRoutingPassiveWechatReply(t *testing.T) {
	old := conf.BaseConfInfo.WechatActive
	conf.BaseConfInfo.WechatActive = false
	t.Cleanup(func() { conf.BaseConfInfo.WechatActive = old })
	const id = "test-passive-wechat"
	TencentMsgMap.Store(id, &TencentWechatMessage{Status: msgHandling})
	t.Cleanup(func() { TencentMsgMap.Delete(id) })
	w := &WechatRobot{TextMsg: &wx.MessageText{MsgID: id}}
	w.Robot = &RobotInfo{Robot: w, Ctx: t.Context()}
	w.Robot.SendMsg("", "see https://example.com", "", "", nil)
	value, ok := TencentMsgMap.Load(id)
	require.True(t, ok)
	reply := value.(*TencentWechatMessage)
	assert.Equal(t, msgFinished, reply.Status)
	assert.Equal(t, "see example.com", reply.Msg)
}
