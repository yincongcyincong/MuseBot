package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/robfig/cron/v3"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/robot"
	"github.com/yincongcyincong/MuseBot/utils"
)

func TestCronLifecycle(t *testing.T) {
	old := robot.Cron
	// Do not start the scheduler. Inspect real entries without firing jobs.
	robot.Cron = cron.New(cron.WithSeconds())
	t.Cleanup(func() { robot.Cron = old })
	call := func(h http.HandlerFunc, path string, body any, code int) any {
		t.Helper()
		b, err := json.Marshal(body)
		require.NoError(t, err)
		w := httptest.NewRecorder()
		h(w, testWebhookRequest(http.MethodPost, path, b))
		var res utils.Response
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		require.Equal(t, code, res.Code, w.Body.String())
		return res.Data
	}
	create := func(req CronRequest) int64 {
		t.Helper()
		data := call(CreateCron, "/cron/create", req, param.CodeSuccess)
		id := int64(data.(map[string]any)["id"].(float64))
		t.Cleanup(func() { _, err := db.DB.Exec("DELETE FROM cron WHERE id = ?", id); require.NoError(t, err) })
		return id
	}
	req := CronRequest{CronName: "lifecycle", CronSpec: "0 0 8 * * *", TargetID: "12", Prompt: "report", Type: param.Telegram, CreateBy: "34"}
	req.ID = create(req)
	check := func() int64 {
		t.Helper()
		row, err := db.GetCronByID(req.ID)
		require.NoError(t, err)
		require.Equal(t, 1, row.Status)
		require.Equal(t, req.Prompt, row.Prompt)
		entries := robot.Cron.Entries()
		require.Len(t, entries, 1)
		require.EqualValues(t, row.CronJobId, entries[0].ID)
		return row.CronJobId
	}
	first := check()
	status := func(value int) {
		call(UpdateCronStatus, "/cron/update_status", map[string]any{"id": req.ID, "status": value}, param.CodeSuccess)
	}
	status(1)
	require.Equal(t, first, check())
	req.Prompt = "updated"
	req.CronSpec = "0 0 9 * * *"
	call(UpdateCron, "/cron/update", req, param.CodeSuccess)
	second := check()
	require.NotEqual(t, first, second)
	status(0)
	status(0)
	require.Empty(t, robot.Cron.Entries())
	call(UpdateCron, "/cron/update", req, param.CodeSuccess)
	require.Empty(t, robot.Cron.Entries())
	status(1)
	require.NotEqual(t, second, check())
	call(DeleteCron, fmt.Sprintf("/cron/delete?id=%d", req.ID), nil, param.CodeSuccess)
	require.Empty(t, robot.Cron.Entries())
	_, err := db.GetCronByID(req.ID)
	require.Error(t, err)

	req.TargetID, req.GroupID = "", "-1"
	req.ID = create(req)
	require.Empty(t, robot.Cron.Entries(), "HTTP creation requires a direct target")
	call(UpdateCron, "/cron/update", req, param.CodeSuccess)
	check()
	req.CronSpec = "invalid"
	call(UpdateCron, "/cron/update", req, param.CodeServerFail)
	require.Empty(t, robot.Cron.Entries())
	robot.Cron = nil
	req.TargetID = "12"
	create(req)
}
