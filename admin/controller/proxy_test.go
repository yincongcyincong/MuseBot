package controller

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	adminConf "github.com/yincongcyincong/MuseBot/admin/conf"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestProxyRequestsInheritCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), "log_id", "test"))
	request := GetRequest(ctx, http.MethodGet, "http://localhost/pong", nil)
	stream := GetSSERequest(ctx, http.MethodGet, "http://localhost/log", nil)
	cancel()
	assert.ErrorIs(t, request.Context().Err(), context.Canceled)
	assert.ErrorIs(t, stream.Context().Err(), context.Canceled)
}

func TestBotProxyRoutes(t *testing.T) {
	old := adminConf.RegisterConfInfo.Type
	adminConf.RegisterConfInfo.Type = "etcd"
	t.Cleanup(func() { adminConf.RegisterConfInfo.Type = old })
	for _, tc := range []struct {
		handler      http.HandlerFunc
		method, path string
	}{
		{AddUserToken, "POST", "/user/token/add"},
		{GetBotUser, "GET", "/user/list?page=2&page_size=7&user_id=42"},
		{GetBotUserRecord, "GET", "/record/list?page=2&page_size=7&user_id=42&record_type=0,1,2,4"},
		{UpdateBotConf, "POST", "/conf/update"},
		{GetBotMCPConf, "GET", "/mcp/get"},
		{UpdateBotMCPConf, "POST", "/mcp/update?name=docs"},
		{DeleteBotMCPConf, "GET", "/mcp/delete?name=docs"},
		{DisableBotMCPConf, "GET", "/mcp/disable?disable=true&name=docs"},
		{SyncMCPServer, "POST", "/mcp/sync"},
		{InsertUserRecord, "POST", "/user/insert/record"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			payload := ""
			if tc.method == "POST" {
				payload = `{"value":"test"}`
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.method, r.Method)
				assert.Equal(t, tc.path, r.RequestURI)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				assert.Equal(t, "proxy-test", r.Header.Get("LogId"))
				body, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				assert.Equal(t, payload, string(body))
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, "response body")
			}))
			defer server.Close()
			req := httptest.NewRequest(http.MethodPost, "/?id="+url.QueryEscape(server.URL+"/")+"&page=2&pageSize=7&userId=42&name=docs&disable=true", strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(context.WithValue(req.Context(), "log_id", "proxy-test"))
			w := httptest.NewRecorder()
			tc.handler(w, req)
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "response body", w.Body.String())
		})
	}
}

func TestBotProxyEscapesName(t *testing.T) {
	old := adminConf.RegisterConfInfo.Type
	adminConf.RegisterConfInfo.Type = "etcd"
	t.Cleanup(func() { adminConf.RegisterConfInfo.Type = old })
	name := "daily news & weather 天气"
	for path, handler := range map[string]http.HandlerFunc{"/cron/list": ListCrons, "/rag/list": ListRagFiles} {
		t.Run(path, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, path, r.URL.Path)
				assert.Equal(t, name, r.FormValue("name"))
				_, _ = io.WriteString(w, "response body")
			}))
			defer server.Close()
			w := httptest.NewRecorder()
			handler(w, getQuery("/?id="+url.QueryEscape(server.URL)+"&page=1&name="+url.QueryEscape(name)))
			assert.Equal(t, "response body", w.Body.String())
		})
	}
}

func TestBotProxyErrors(t *testing.T) {
	old := adminConf.RegisterConfInfo.Type
	adminConf.RegisterConfInfo.Type = "etcd"
	t.Cleanup(func() { adminConf.RegisterConfInfo.Type = old })
	for path, code := range map[string]int{"/": param.CodeDBQueryFail, "/?id=invalid": param.CodeServerFail} {
		w := httptest.NewRecorder()
		GetBotMCPConf(w, postJSON(path, ""))
		assert.EqualValues(t, code, decodeResponse(w).Code)
	}
}
