package http

import (
	"encoding/base64"
	"net/http"

	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type UserToken struct {
	UserID string `json:"user_id"`
	Token  int    `json:"token"`
}

func AddUserToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userToken := &UserToken{}
	if !readJSON(w, r, userToken) {
		return
	}

	err := db.AddAvailToken(userToken.UserID, userToken.Token)
	if err != nil {
		logger.ErrorCtx(ctx, "add user token error", "err", err)
		utils.Failure(ctx, w, r, param.CodeDBWriteFail, param.MsgDBWriteFail, err)
		return
	}

	utils.Success(ctx, w, r, "success")
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !parseForm(w, r) {
		return
	}
	page := utils.ParseInt(r.FormValue("page"))
	pageSize := utils.ParseInt(r.FormValue("page_size"))
	userId := r.FormValue("user_id")

	users, err := db.GetUserByPage(page, pageSize, userId)
	if err != nil {
		logger.ErrorCtx(ctx, "get user error", "err", err)
		utils.Failure(ctx, w, r, param.CodeDBQueryFail, param.MsgDBQueryFail, err)
		return
	}

	total, err := db.GetUserCount(userId)
	if err != nil {
		logger.ErrorCtx(ctx, "get user count error", "err", err)
		utils.Failure(ctx, w, r, param.CodeDBQueryFail, param.MsgDBWriteFail, err)
		return
	}

	result := map[string]interface{}{
		"list":  users,
		"total": total,
	}

	utils.Success(ctx, w, r, result)
}

func GetRecords(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()
	page := utils.ParseInt(query.Get("page"))
	pageSize := utils.ParseInt(query.Get("page_size"))
	isDeleted := -1
	if query.Get("is_deleted") != "" {
		isDeleted = utils.ParseInt(query.Get("is_deleted"))
	}
	userId := query.Get("user_id")
	recordTypeStr := query.Get("record_type")

	if page <= 0 {
		page = 1
	}

	if pageSize <= 0 {
		pageSize = 10
	}

	total, err := db.GetRecordCount(userId, isDeleted, recordTypeStr)
	if err != nil {
		logger.ErrorCtx(ctx, "get record count error", "err", err)
		utils.Failure(ctx, w, r, param.CodeDBQueryFail, param.MsgDBQueryFail, err)
		return
	}

	list, err := db.GetRecordList(userId, page, pageSize, isDeleted, recordTypeStr)
	if err != nil {
		logger.ErrorCtx(ctx, "get record list error", "err", err)
		utils.Failure(ctx, w, r, param.CodeDBQueryFail, param.MsgDBQueryFail, err)
		return
	}

	for i := range list {
		list[i].Answer = mediaPathToDataURI(list[i].Answer)
		list[i].Content = mediaPathToDataURI(list[i].Content)
	}

	result := map[string]interface{}{
		"list":  list,
		"total": total,
	}

	utils.Success(ctx, w, r, result)
}

func mediaPathToDataURI(p string) string {
	if !utils.IsMediaPath(p) {
		return p
	}

	data, err := utils.ReadMediaFile(p)
	if err != nil {
		return p
	}

	mimeType := getMimeType(p)
	if mimeType == "application/octet-stream" {
		mimeType = "image/png"
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func InsertUserRecords(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userRecords := &db.UserRecords{}
	if !readJSON(w, r, userRecords) {
		return
	}

	err := db.InsertUserRecords(userRecords)
	if err != nil {
		logger.ErrorCtx(ctx, "change user mode error", "err", err)
		utils.Failure(ctx, w, r, param.CodeDBWriteFail, param.MsgDBWriteFail, err)
		return
	}

	for _, aq := range userRecords.Records {
		db.InsertMsgRecord(ctx, userRecords.UserId, aq, false)
	}

	utils.Success(ctx, w, r, "success")

}
