package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
)

func TestUpdateConfParsesAdminValues(t *testing.T) {
	before := *conf.BaseConfInfo
	beforeLLM := *conf.LLMConfInfo
	t.Cleanup(func() { *conf.BaseConfInfo = before; *conf.LLMConfInfo = beforeLLM })
	for _, tc := range []struct {
		body string
		ok   bool
	}{
		{`{"type":"base","key":"llm_retry_times","value":"5"}`, true},
		{`{"type":"base","key":"is_streaming","value":"true"}`, true},
		{`{"type":"base","key":"is_streaming","value":"false"}`, true},
		{`{"type":"llm","key":"temperature","value":"0.5"}`, true},
		{`{"type":"base","key":"llm_retry_times","value":6}`, true},
		{`{"type":"base","key":"llm_retry_times","value":"invalid"}`, false},
		{`{"type":"base","key":"llm_retry_times","value":1.5}`, false},
		{`{"type":"base","key":"llm_retry_times","value":"999999999999999999999"}`, false},
		{`{"type":"base","key":"is_streaming","value":"invalid"}`, false},
		{`{"type":"base","key":"is_streaming","value":null}`, false},
		{`{"type":"base","key":"admin_user_ids","value":null}`, false},
		{`{"type":"llm","key":"stop","value":false}`, false},
	} {
		r := httptest.NewRequest(http.MethodPost, "/conf/update", bytes.NewBufferString(tc.body))
		r = r.WithContext(context.WithValue(r.Context(), "start_time", time.Now()))
		w := httptest.NewRecorder()
		UpdateConf(w, r)
		var result struct{ Code int }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
		assert.Equal(t, tc.ok, result.Code == 0, tc.body)
	}
	assert.Equal(t, 6, conf.BaseConfInfo.LLMRetryTimes)
	assert.False(t, conf.BaseConfInfo.IsStreaming)
}
