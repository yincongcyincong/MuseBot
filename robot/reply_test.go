package robot

import (
	"context"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/slack-go/slack"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tencent-connect/botgo/dto"
	"github.com/tencent-connect/botgo/openapi"
	"github.com/tencent-connect/botgo/openapi/options"
	"github.com/yincongcyincong/MuseBot/param"
)

type qqReplyAPI struct {
	openapi.OpenAPI
	destinations []string
	message      dto.APIMessage
	err          error
}

func (a *qqReplyAPI) record(target string, msg dto.APIMessage) (*dto.Message, error) {
	a.destinations = append(a.destinations, target)
	a.message = msg
	if a.err != nil {
		return nil, a.err
	}
	return &dto.Message{ID: "sent"}, nil
}

func (a *qqReplyAPI) PostC2CMessage(_ context.Context, id string, msg dto.APIMessage, _ ...options.Option) (*dto.Message, error) {
	return a.record("user/"+id, msg)
}

func (a *qqReplyAPI) PostGroupMessage(_ context.Context, id string, msg dto.APIMessage, _ ...options.Option) (*dto.Message, error) {
	return a.record("group/"+id, msg)
}

func (a *qqReplyAPI) PostMessage(_ context.Context, id string, msg *dto.MessageToCreate, _ ...options.Option) (*dto.Message, error) {
	return a.record("guild/"+id, msg)
}

func TestQQReply(t *testing.T) {
	const text = "https://example.com and http://example.org"
	for _, tc := range []struct {
		name   string
		bot    *QQRobot
		target string
	}{
		{"direct", &QQRobot{C2CMessage: &dto.WSC2CMessageData{Author: &dto.User{ID: "alice"}}}, "user/alice"},
		{"group", &QQRobot{GroupAtMessage: &dto.WSGroupATMessageData{GroupID: "team"}}, "group/team"},
		{"guild", &QQRobot{ATMessage: &dto.WSATMessageData{GuildID: "guild-id"}}, "guild/guild-id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := new(qqReplyAPI)
			tc.bot.QQApi = api
			tc.bot.Robot = &RobotInfo{Ctx: t.Context(), Robot: tc.bot}
			assert.Equal(t, "sent", tc.bot.Robot.SendMsg("ignored", text, "source", "", nil))
			require.Equal(t, []string{tc.target}, api.destinations)
			msg, ok := api.message.(*dto.MessageToCreate)
			require.True(t, ok)
			assert.Equal(t, "example.com and example.org", msg.Content)
			assert.Equal(t, "source", msg.MsgID)
			assert.Equal(t, crc32.ChecksumIEEE([]byte(text)), msg.MsgSeq)
			assert.Equal(t, &dto.MessageReference{MessageID: "source", IgnoreGetMessageError: true}, msg.MessageReference)
			api.err = errors.New("send failed")
			assert.Empty(t, tc.bot.Robot.SendMsg("ignored", text, "source", "", nil))
		})
	}
}

type replyTransport func(*http.Request) (*http.Response, error)

func (f replyTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func replyResponse(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestDiscordReply(t *testing.T) {
	for _, tc := range []struct {
		name, mode, replyTo, method, path, wantID string
		status                                    int
	}{
		{"reply", "", "source", "POST", "/channels/room/messages", "sent", 200},
		{"plain", "", "", "POST", "/channels/room/messages", "sent", 200},
		{"rejected", "", "", "POST", "/channels/room/messages", "", 403},
		{"respond", param.DiscordNewMode, "", "POST", "/interactions/event/token/callback", "", 204},
		{"edit", "", "", "PATCH", "/webhooks/app/token/messages/@original", "", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session, err := discordgo.New("Bot test")
			require.NoError(t, err)
			calls := 0
			session.Client = &http.Client{Transport: replyTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				assert.Equal(t, tc.method, r.Method)
				assert.True(t, strings.HasSuffix(r.URL.Path, tc.path), "unexpected Discord path %s", r.URL.Path)
				var body struct {
					Content   string
					Reference *discordgo.MessageReference `json:"message_reference"`
					Type      discordgo.InteractionResponseType
					Data      *discordgo.InteractionResponseData
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				if tc.mode == param.DiscordNewMode {
					assert.Equal(t, discordgo.InteractionResponseChannelMessageWithSource, body.Type)
					require.NotNil(t, body.Data)
					assert.Equal(t, "hello", body.Data.Content)
				} else {
					assert.Equal(t, "hello", body.Content)
				}
				if tc.replyTo == "" {
					assert.Nil(t, body.Reference)
				} else {
					require.NotNil(t, body.Reference)
					assert.Equal(t, tc.replyTo, body.Reference.MessageID)
					assert.Equal(t, "room", body.Reference.ChannelID)
				}
				return replyResponse(tc.status, `{"id":"sent"}`), nil
			})}
			bot := &DiscordRobot{Session: session}
			if strings.HasPrefix(tc.path, "/channels/") {
				bot.Msg = &discordgo.MessageCreate{}
			} else {
				bot.Inter = &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{ID: "event", AppID: "app", Token: "token"}}
			}
			info := &RobotInfo{Ctx: t.Context(), Robot: bot}
			assert.Equal(t, tc.wantID, info.SendMsg("room", "hello", tc.replyTo, tc.mode, nil))
			assert.Equal(t, 1, calls)
		})
	}
}

func TestSlackReply(t *testing.T) {
	for _, tc := range []struct{ name, response, want string }{
		{"sent", `{"ok":true,"channel":"team","ts":"123.456"}`, "123.456"},
		{"rejected", `{"ok":false,"error":"channel_not_found"}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := slack.New("test", slack.OptionHTTPClient(&http.Client{Transport: replyTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				assert.Equal(t, "/api/chat.postMessage", r.URL.Path)
				assert.Equal(t, "team", r.FormValue("channel"))
				assert.Equal(t, "a & b", r.FormValue("text"))
				return replyResponse(200, tc.response), nil
			})}))
			info := &RobotInfo{Ctx: t.Context(), Robot: &SlackRobot{Client: client}}
			assert.Equal(t, tc.want, info.SendMsg("team", "a & b", "", "", nil))
			assert.Equal(t, 1, calls)
		})
	}
}
