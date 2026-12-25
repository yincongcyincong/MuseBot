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

func TestBotProxyEscapesQueryValues(t *testing.T) {
	old := adminConf.RegisterConfInfo.Type
	adminConf.RegisterConfInfo.Type = "etcd"
	t.Cleanup(func() { adminConf.RegisterConfInfo.Type = old })
	const tricky = "a+b & c=d #天气"
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		path    string
		query   map[string]string
		want    map[string]string
	}{
		{"cron list", ListCrons, "/cron/list", map[string]string{"page": "1", "page_size": "9", "name": tricky}, map[string]string{"page": "1", "page_size": "9", "name": tricky}},
		{"cron delete", DeleteCron, "/cron/delete", map[string]string{"cron_id": "7&id=8"}, map[string]string{"id": "7&id=8"}},
		{"rag list", ListRagFiles, "/rag/list", map[string]string{"page": "1", "pageSize": "9", "name": tricky}, map[string]string{"page": "1", "page_size": "9", "name": tricky}},
		{"rag get", GetRagFile, "/rag/get", map[string]string{"file_name": "a+b&c #1.txt"}, map[string]string{"file_name": "a+b&c #1.txt"}},
		{"rag delete", DeleteRagFile, "/rag/delete", map[string]string{"file_name": "a+b&c #1.txt"}, map[string]string{"file_name": "a+b&c #1.txt"}},
		{"user list", GetBotUser, "/user/list", map[string]string{"page": "1", "pageSize": "9", "userId": "u+1&x=2"}, map[string]string{"page": "1", "page_size": "9", "user_id": "u+1&x=2"}},
		{"user records", GetBotUserRecord, "/record/list", map[string]string{"page": "1", "pageSize": "9", "userId": "u+1&x=2"}, map[string]string{"user_id": "u+1&x=2", "record_type": "0,1,2,4"}},
		{"user mode", UpdateUserMode, "/user/mode/update", map[string]string{"userId": "u+1&x=2", "mode": "a b&c"}, map[string]string{"userId": "u+1&x=2", "mode": "a b&c"}},
		{"mcp update", UpdateBotMCPConf, "/mcp/update", map[string]string{"name": tricky}, map[string]string{"name": tricky}},
		{"mcp delete", DeleteBotMCPConf, "/mcp/delete", map[string]string{"name": tricky}, map[string]string{"name": tricky}},
		{"mcp disable", DisableBotMCPConf, "/mcp/disable", map[string]string{"name": tricky, "disable": "true&x=1"}, map[string]string{"name": tricky, "disable": "true&x=1"}},
		{"dashboard", Dashboard, "/dashboard", map[string]string{"day": "7&x=1"}, map[string]string{"day": "7&x=1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hits := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				assert.Equal(t, tc.path, r.URL.Path)
				for key, value := range tc.want {
					assert.Equal(t, []string{value}, r.URL.Query()[key], key)
				}
				assert.NotContains(t, r.URL.Query(), "x")
				_, _ = io.WriteString(w, "response body")
			}))
			defer server.Close()
			query := url.Values{"id": {server.URL}}
			for key, value := range tc.query {
				query.Set(key, value)
			}
			w := httptest.NewRecorder()
			tc.handler(w, getQuery("/?"+query.Encode()))
			assert.Equal(t, 1, hits)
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
