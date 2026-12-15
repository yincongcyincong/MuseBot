package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

func TestManagementInputErrors(t *testing.T) {
	jsonHandlers := map[string]http.HandlerFunc{
		"config": UpdateConf, "mcp": UpdateMCPConf, "token": AddUserToken, "records": InsertUserRecords, "rag": CreateRagFile,
		"cronCreate": CreateCron, "cronUpdate": UpdateCron, "cronStatus": UpdateCronStatus,
		"hookCreate": CreateWebhook, "hookUpdate": UpdateWebhook, "hookStatus": UpdateWebhookStatus,
	}
	formHandlers := map[string]http.HandlerFunc{
		"users": GetUsers, "tasks": GetTaskList, "rag": GetRagFile, "content": GetRagFileContent, "ragDelete": DeleteRagFile,
		"cron": GetCronByID, "cronDelete": DeleteCron, "crons": GetCrons, "hookDelete": DeleteWebhook, "hooks": GetWebhooks,
	}
	check := func(name string, handler http.HandlerFunc, query, body, message string, data any) {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/manage"+query, strings.NewReader(body))
			r.Pattern = "/manage"
			ctx := context.WithValue(r.Context(), "start_time", time.Now())
			r = r.WithContext(context.WithValue(ctx, "log_id", "request-test"))
			w := httptest.NewRecorder()
			counter := metrics.HTTPResponseCount.WithLabelValues(r.Pattern, strconv.Itoa(param.CodeParamError))
			before := testutil.ToFloat64(counter)
			handler(w, r)
			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, "application/json", w.Header().Get("Content-Type"))
			want, err := json.Marshal(utils.Response{Code: param.CodeParamError, Message: message, Data: data, LogId: "request-test"})
			require.NoError(t, err)
			require.JSONEq(t, string(want), w.Body.String())
			require.Equal(t, before+1, testutil.ToFloat64(counter))
		})
	}
	for name, h := range jsonHandlers {
		check("json/"+name, h, "", "{", param.MsgParamError, map[string]int{"Offset": 1})
	}
	for name, h := range formHandlers {
		check("form/"+name, h, "?id=%zz", "", param.MsgParamError, "%zz")
	}
	for name, h := range map[string]http.HandlerFunc{"cron": UpdateCronStatus, "hook": UpdateWebhookStatus} {
		check(name+"/missing", h, "", "{}", "Invalid ID or Status", nil)
		check(name+"/status", h, "", `{"id":1,"status":2}`, "Invalid ID or Status", nil)
	}
	check("deleteCron", DeleteCron, "", "", "ID is required for delete", nil)
	check("deleteWebhook", DeleteWebhook, "", "", "ID is required for delete", nil)
}

func TestManagementConfigSections(t *testing.T) {
	old := conf.BaseConfInfo
	t.Cleanup(func() { conf.BaseConfInfo = old })
	conf.BaseConfInfo = &conf.BaseConf{}
	call := func(handler http.HandlerFunc, body string) utils.Response {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/conf", strings.NewReader(body))
		w := httptest.NewRecorder()
		handler(w, r.WithContext(context.WithValue(r.Context(), "start_time", time.Now())))
		var res utils.Response
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		return res
	}
	for _, name := range []string{"tools", "register", "unknown"} {
		res := call(UpdateConf, `{"type":"`+name+`","key":"bot_name","value":"test"}`)
		require.Equal(t, param.CodeParamError, res.Code)
		require.Nil(t, res.Data)
	}
	require.Equal(t, param.CodeSuccess, call(UpdateConf, `{"type":"base","key":"bot_name","value":"test"}`).Code)
	res := call(GetConf, "")
	require.Equal(t, param.CodeSuccess, res.Code)
	sections := res.Data.(map[string]any)
	require.Len(t, sections, 6)
	for _, name := range []string{"base", "llm", "audio", "photo", "video", "rag"} {
		require.Contains(t, sections, name)
	}
	require.Equal(t, "test", sections["base"].(map[string]any)["bot_name"])
}
