package robot

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

func TestMenuCommandDispatch(t *testing.T) {
	r := &RobotInfo{Ctx: t.Context(), Robot: &Web{}}
	check := func(cmd, want string) {
		t.Helper()
		var got string
		r.ExecCmd(cmd, func() { got = "default" }, func(s string) { got = "model:" + s }, func(s string) { got = "type:" + s })
		if got != want {
			t.Errorf("dispatch %q: got %q, want %q", cmd, got, want)
		}
	}
	for kind, names := range map[string][]string{
		"model": {param.TxtModel, param.PhotoModel, param.VideoModel, param.RecModel, param.TtsModel},
		"type":  {param.TxtType, param.PhotoType, param.VideoType, param.RecType, param.TtsType},
	} {
		for _, name := range names {
			for _, prefix := range []string{"", "/", "$"} {
				check(prefix+name, kind+":"+prefix+name)
			}
		}
	}
	for _, cmd := range []string{"//txt_type", "$$photo_model", "/$txt_type", "$/photo_model", "unknown", ""} {
		check(cmd, "default")
	}
}

func TestProviderMenuText(t *testing.T) {
	old := conf.BaseConfInfo
	conf.BaseConfInfo = &conf.BaseConf{GeminiToken: "test", AliyunToken: "test", VolToken: "test"}
	t.Cleanup(func() { conf.BaseConfInfo = old })
	for cmd, providers := range map[string][]string{
		param.TxtType:         utils.GetAvailTxtType(),
		"/" + param.PhotoType: utils.GetAvailImgType(),
		"$" + param.VideoType: utils.GetAvailVideoType(),
		param.RecType:         utils.GetAvailRecType(),
		param.TtsType:         utils.GetAvailTTSType(),
	} {
		w := httptest.NewRecorder()
		r := &RobotInfo{Ctx: t.Context(), Robot: &Web{W: w, Flusher: w}}
		r.changeType(cmd)
		if got, want := w.Body.String(), strings.Join(providers, "\n\n")+"\n\n"; got != want {
			t.Errorf("%s: %q, want %q", cmd, got, want)
		}
	}
}
