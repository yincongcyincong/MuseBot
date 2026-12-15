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
