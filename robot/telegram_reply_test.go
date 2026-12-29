package robot

import (
	"net/http"
	"sync"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/param"
)

type deletedReplyTelegram struct {
	mu    sync.Mutex
	sent  []string
	calls int
}

func (f *deletedReplyTelegram) bot(t *testing.T) *tgbotapi.BotAPI {
	t.Helper()
	bot := &tgbotapi.BotAPI{Self: tgbotapi.User{UserName: "TestBot"}, Client: &http.Client{Transport: replyTransport(func(r *http.Request) (*http.Response, error) {
		require.NoError(t, r.ParseForm())
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls++
		if r.PostForm.Get("reply_to_message_id") != "" && r.PostForm.Get("allow_sending_without_reply") != "true" {
			return replyResponse(400, `{"ok":false,"error_code":400,"description":"Bad Request: message to be replied not found"}`), nil
		}
		f.sent = append(f.sent, r.PostForm.Get("text"))
		return replyResponse(200, `{"ok":true,"result":{"message_id":42,"chat":{"id":7}}}`), nil
	})}}
	bot.SetAPIEndpoint(tgbotapi.APIEndpoint)
	return bot
}

func (f *deletedReplyTelegram) result() ([]string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sent...), f.calls
}

func deletedReplyRobot(bot *tgbotapi.BotAPI) *TelegramRobot {
	update := tgbotapi.Update{Message: &tgbotapi.Message{MessageID: 99, From: &tgbotapi.User{ID: 7}, Chat: &tgbotapi.Chat{ID: 7, Type: "private"}}}
	robot := NewTelegramRobot(update, bot)
	robot.Robot = &RobotInfo{Robot: robot}
	return robot
}

func TestTelegramRepliesWhenTheOriginalMessageIsGone(t *testing.T) {
	t.Run("reply", func(t *testing.T) {
		fake := new(deletedReplyTelegram)
		robot := deletedReplyRobot(fake.bot(t))
		robot.Robot.Ctx = t.Context()

		require.Equal(t, "42", robot.Robot.SendMsg("7", "help text", "99", "", nil))
		sent, calls := fake.result()
		require.Equal(t, []string{"help text"}, sent)
		require.Equal(t, 1, calls)
	})

	t.Run("stream", func(t *testing.T) {
		fake := new(deletedReplyTelegram)
		robot := deletedReplyRobot(fake.bot(t))
		robot.Robot.Ctx = t.Context()
		messages := &MsgChan{NormalMessageChan: make(chan *param.MsgInfo, 1)}
		messages.NormalMessageChan <- &param.MsgInfo{Content: "streamed answer"}
		close(messages.NormalMessageChan)

		robot.sendTextStream(messages)
		sent, calls := fake.result()
		require.Equal(t, []string{"streamed answer"}, sent)
		require.Equal(t, 1, calls, "the first send succeeds without retries")
	})

	t.Run("force reply", func(t *testing.T) {
		i18n.InitI18n()
		fake := new(deletedReplyTelegram)
		require.NoError(t, ForceReply(7, 99, "chat_empty_content", fake.bot(t)))
		sent, calls := fake.result()
		require.Equal(t, []string{i18n.GetMessage("chat_empty_content", nil)}, sent)
		require.Equal(t, 1, calls)
	})
}
