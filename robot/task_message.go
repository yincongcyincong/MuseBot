package robot

import (
	"context"
	"encoding/json"
	"iter"
	"strings"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/models"
	serverModel "github.com/ArtisanCloud/PowerWeChat/v3/src/work/server/handlers/models"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/open-dingtalk/dingtalk-stream-sdk-go/chatbot"
	"github.com/slack-go/slack/slackevents"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

func taskIDs(list string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for raw := range strings.SplitSeq(list, ",") {
			if id := strings.TrimSpace(raw); id != "" && !yield(id) {
				return
			}
		}
	}
}

// Cron and webhooks use the same platform messages. Every recipient needs its
// own conversation state, while the trace context belongs to the whole run.
func dispatchTask(ctx context.Context, c *db.Cron, run func(*RobotInfo)) {
	text := c.Command + " " + c.Prompt
	newMessage := func() *RobotInfo {
		return NewRobot(WithCtx(ctx), WithSkipCheck(true), WithUseRecord(false))
	}
	switch c.Type {
	case param.Telegram:
		bot := GetTelegramBot()
		if bot == nil {
			logger.ErrorCtx(ctx, "telegram bot client is nil")
			return
		}
		send := func(ids string, group bool) {
			for id := range taskIDs(ids) {
				chat := int64(utils.ParseInt(id))
				if chat == 0 {
					logger.WarnCtx(ctx, "invalid telegram recipient, skip", "cron_id", c.ID, "id", id, "group", group)
					continue
				}
				sender := chat
				if group {
					sender = int64(utils.ParseInt(c.CreateBy))
				}
				info := newMessage()
				info.Robot = &TelegramRobot{Robot: info, Bot: bot, Update: tgbotapi.Update{Message: &tgbotapi.Message{
					From: &tgbotapi.User{ID: sender}, Chat: &tgbotapi.Chat{ID: chat}, Text: text,
				}}}
				run(info)
			}
		}
		send(c.TargetID, false)
		send(c.GroupID, true)
	case param.PersonalQQ:
		send := func(ids, kind string) {
			for id := range taskIDs(ids) {
				msg := &QQMessage{MessageType: kind, UserID: id, Message: []MessageItem{{Type: "text", Data: MessageItemData{Text: text}}}}
				if kind == "group" {
					msg.GroupId, msg.UserID = id, c.CreateBy
				}
				info := newMessage()
				info.Robot = &PersonalQQRobot{Robot: info, Msg: msg}
				run(info)
			}
		}
		send(c.GroupID, "group")
		send(c.TargetID, "private")
	case param.Ding:
		if DingBotClient == nil {
			logger.ErrorCtx(ctx, "dingbot client is nil")
			return
		}
		// Ding targets are raw session webhook strings, not account IDs.
		for id := range strings.SplitSeq(c.TargetID, ",") {
			info := newMessage()
			info.Robot = &DingRobot{Robot: info, Client: DingBotClient, Message: &chatbot.BotCallbackDataModel{
				SenderId: c.CreateBy, Text: chatbot.BotCallbackDataTextModel{Content: text}, Msgtype: "text", SessionWebhook: id,
			}}
			run(info)
		}
	case param.Lark:
		if LarkBotClient == nil {
			logger.ErrorCtx(ctx, "larkbot client is nil")
			return
		}
		encoded, _ := json.Marshal(MessageText{Text: text})
		for id := range taskIDs(c.TargetID) {
			info := newMessage()
			content, kind := string(encoded), larkim.MsgTypeText
			event := &larkim.P2MessageReceiveV1Data{
				Message: &larkim.EventMessage{Content: &content, MessageType: &kind, ChatId: &id},
				Sender:  &larkim.EventSender{SenderId: &larkim.UserId{UserId: &c.CreateBy}},
			}
			info.Robot = &LarkRobot{Robot: info, Client: LarkBotClient, Message: &larkim.P2MessageReceiveV1{Event: event}}
			run(info)
		}
	case param.Slack:
		if SlackClient == nil {
			logger.ErrorCtx(ctx, "slack client is nil")
			return
		}
		for id := range taskIDs(c.TargetID) {
			info := newMessage()
			info.Robot = &SlackRobot{Robot: info, Client: SlackClient, Event: &slackevents.MessageEvent{User: c.CreateBy, Channel: id, Text: text}}
			run(info)
		}
	case param.Wechat, param.ComWechat:
		if c.Type == param.Wechat && OfficialAccountApp == nil {
			logger.WarnCtx(ctx, "official account app is nil")
			return
		}
		if c.Type == param.ComWechat && ComWechatApp == nil {
			logger.WarnCtx(ctx, "com wechat app is nil")
			return
		}
		for id := range taskIDs(c.TargetID) {
			info := newMessage()
			header := models.CallbackMessageHeader{FromUserName: id, MsgType: models.CALLBACK_MSG_TYPE_TEXT}
			msg := &serverModel.MessageText{Content: text}
			if c.Type == param.Wechat {
				info.Robot = &WechatRobot{Robot: info, Event: header, App: OfficialAccountApp, TextMsg: msg}
			} else {
				info.Robot = &ComWechatRobot{Robot: info, Event: header, App: ComWechatApp, TextMsg: msg}
			}
			run(info)
		}
	}
}
