package robot

import (
	"context"
	"maps"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestModelMenuUsesProviderForEachModality(t *testing.T) {
	previous := conf.BaseConfInfo
	conf.BaseConfInfo = &conf.BaseConf{GeminiToken: "test", AliyunToken: "test", VolToken: "test"}
	t.Cleanup(func() { conf.BaseConfInfo = previous })
	user := &db.User{LLMConfigRaw: &param.LLMConfig{
		TxtType: param.DeepSeek, ImgType: param.Gemini, VideoType: param.Vol,
		RecType: param.Aliyun, TTSType: param.Gemini,
	}}
	ctx := context.WithValue(t.Context(), "user_info", user)
	for _, tc := range []struct {
		cmd    string
		models map[string]bool
	}{
		{param.TxtModel, param.DeepseekModels},
		{"/" + param.PhotoModel, param.GeminiImageModels},
		{"$" + param.VideoModel, param.VolVideoModels},
		{param.RecModel, param.AliyunRecModels},
		{param.TtsModel, param.GeminiTTSModels},
	} {
		t.Run(tc.cmd, func(t *testing.T) {
			w := httptest.NewRecorder()
			info := &RobotInfo{Ctx: ctx, Robot: &Web{W: w, Flusher: w}}
			info.changeModel(tc.cmd)
			body := w.Body.String()
			got := strings.Split(strings.TrimSuffix(body, "\n\n"), "\n\n")
			slices.Sort(got)
			if !w.Flushed || !strings.HasSuffix(body, "\n\n") || !slices.Equal(got, slices.Sorted(maps.Keys(tc.models))) {
				t.Fatalf("unexpected menu %q", body)
			}
		})
	}
}

func TestModelMenuRelayLinks(t *testing.T) {
	base, audio := conf.BaseConfInfo, conf.AudioConfInfo
	t.Cleanup(func() { conf.BaseConfInfo, conf.AudioConfInfo = base, audio })
	const openAI = "https://platform.openai.com/"
	const ollama = "https://ollama.com/"
	for _, tc := range []struct {
		provider string
		links    map[string]string
	}{
		{param.OpenAi, map[string]string{param.TxtModel: openAI, param.PhotoModel: openAI, param.RecModel: openAI, param.TtsModel: openAI}},
		{param.Ollama, map[string]string{param.TxtModel: ollama, param.PhotoModel: ollama}},
		{param.ChatAnyWhere, nil},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			conf.BaseConfInfo = &conf.BaseConf{Type: tc.provider, MediaType: tc.provider}
			conf.AudioConfInfo = &conf.AudioConf{TTSType: tc.provider}
			user := &db.User{LLMConfigRaw: &param.LLMConfig{TxtType: tc.provider}}
			info := &RobotInfo{Ctx: context.WithValue(t.Context(), "user_info", user), Robot: &Web{}}
			for _, command := range []string{param.TxtModel, param.PhotoModel, param.VideoModel, param.RecModel, param.TtsModel} {
				var gotCmd, link string
				info.handleModelCommand("/"+command, func(cmd string, menu modelMenu) { gotCmd, link = cmd, menu.link })
				if gotCmd != "/"+command || link != tc.links[command] {
					t.Errorf("%s: got command %q and link %q, want %q", command, gotCmd, link, tc.links[command])
				}
			}
		})
	}
}
