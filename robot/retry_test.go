package robot

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/utils"
)

func setupRetryTest(t *testing.T, question string) (busyChats chan string, client *http.Client) {
	t.Helper()
	setupCronTest(t)
	i18n.InitI18n()
	conf.BaseConfInfo.MaxUserChat = 1
	require.False(t, utils.CheckUserChatExceed("7"))
	for _, q := range []string{"first", question} {
		db.InsertMsgRecord(t.Context(), "7", &db.AQ{Question: q, Answer: "ok"}, false)
	}
	t.Cleanup(func() { db.MsgRecord.Delete("7"); utils.DecreaseUserChat("7") })
	busyChats = make(chan string, 10)
	return busyChats, &http.Client{Transport: replyTransport(func(r *http.Request) (*http.Response, error) {
		busyChats <- r.PostFormValue("chat_id") + r.PostFormValue("channel")
		return replyResponse(200, `{"ok":true,"result":{"message_id":2},"channel":"room","ts":"1.2"}`), nil
	})}
}

func TestTelegramRetryAsksOnce(t *testing.T) {
	user := &tg.User{ID: 7}
	command := func(text string, chat *tg.Chat) tg.Update {
		return tg.Update{Message: &tg.Message{MessageID: 1, From: user, Chat: chat, Text: text,
			Entities: []tg.MessageEntity{{Type: "bot_command", Length: len(text)}}}}
	}
	private, group := &tg.Chat{ID: 7, Type: "private"}, &tg.Chat{ID: -9, Type: "supergroup"}
	for _, tc := range []struct {
		name, chat string
		update     tg.Update
	}{
		{"private", "7", command("/retry", private)},
		{"group", "-9", command("/retry@TestBot", group)},
		{"button", "7", tg.Update{CallbackQuery: &tg.CallbackQuery{
			From: user, Data: "retry", Message: &tg.Message{MessageID: 1, Chat: private}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			busyChats, client := setupRetryTest(t, "hello")
			bot := NewTelegramRobot(tc.update, &tg.BotAPI{Self: tg.User{UserName: "TestBot"}, Client: client})
			bot.Bot.SetAPIEndpoint(tg.APIEndpoint)
			bot.Robot = NewRobot(WithRobot(bot))
			defer bot.Robot.Cancel()
			bot.Robot.Exec()
			select {
			case chat := <-busyChats:
				require.Equal(t, tc.chat, chat)
				require.Equal(t, "hello", bot.Prompt)
				require.Empty(t, busyChats)
			case <-time.After(5 * time.Second):
				t.Fatal("retry did not ask the question")
			}
		})
	}
}

func TestSlackRetryRestoresQuestion(t *testing.T) {
	for stored, want := range map[string]string{
		"is https://example.com worth $5?": "is https://example.com worth $5?",
		"/chat hello":                      "hello",
		"/retry hello":                     "hello",
	} {
		t.Run(stored, func(t *testing.T) {
			busyChats, client := setupRetryTest(t, stored)
			bot := &SlackRobot{
				Client: slack.New("test", slack.OptionHTTPClient(client)),
				Event:  &slackevents.MessageEvent{User: "7", Channel: "room", Text: "/retry"},
			}
			bot.Robot = NewRobot(WithRobot(bot))
			defer bot.Robot.Cancel()
			bot.Robot.Exec()
			require.Len(t, busyChats, 1)
			require.Equal(t, "room", <-busyChats)
			require.Equal(t, want, bot.Prompt)
		})
	}
}

func TestWebRetryDoesNotRecurse(t *testing.T) {
	setupRetryTest(t, "hello")
	w := httptest.NewRecorder()
	web := NewWeb("/retry", 7, "7", "", "/retry", "", nil, w, w)
	defer web.Robot.Cancel()
	web.Robot.Exec()
	require.Empty(t, web.Command)
	require.Equal(t, "hello", web.Prompt)
}
