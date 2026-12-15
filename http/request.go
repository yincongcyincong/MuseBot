package http

import (
	"net/http"

	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

// On failure the request helpers write the response. Callers must return immediately.
func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := utils.HandleJsonBody(r, target); err != nil {
		logger.ErrorCtx(r.Context(), "parse json body error", "err", err)
		utils.Failure(r.Context(), w, r, param.CodeParamError, param.MsgParamError, err)
		return false
	}
	return true
}

func parseForm(w http.ResponseWriter, r *http.Request) bool {
	if err := r.ParseForm(); err != nil {
		logger.ErrorCtx(r.Context(), "parse form error", "err", err)
		utils.Failure(r.Context(), w, r, param.CodeParamError, param.MsgParamError, err)
		return false
	}
	return true
}

type statusChange struct {
	ID     int64 `json:"id"`
	Status int   `json:"status"`
}

func readStatusChange(w http.ResponseWriter, r *http.Request) *statusChange {
	var req statusChange
	if !readJSON(w, r, &req) {
		return nil
	}
	if req.ID == 0 || (req.Status != 0 && req.Status != 1) {
		utils.Failure(r.Context(), w, r, param.CodeParamError, "Invalid ID or Status", nil)
		return nil
	}
	return &req
}

func readDeleteID(w http.ResponseWriter, r *http.Request) int64 {
	if !parseForm(w, r) {
		return 0
	}
	id := utils.ParseInt(r.FormValue("id"))
	if id == 0 {
		utils.Failure(r.Context(), w, r, param.CodeParamError, "ID is required for delete", nil)
	}
	return int64(id)
}
