package controller

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/yincongcyincong/MuseBot/admin/conf"
	"github.com/yincongcyincong/MuseBot/admin/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

var (
	sessionStore *sessions.CookieStore
	sessionName  = "MuseBot-session"
)

func InitSessionStore() {
	sessionStore = sessions.NewCookieStore([]byte(conf.BaseConfInfo.SessionKey))
	sessionStore.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 30,
		HttpOnly: true,
		Secure:   conf.BaseConfInfo.SessionSecure,
		SameSite: http.SameSiteLaxMode,
	}
}

func UserLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var u User
	err := utils.HandleJsonBody(r, &u)
	if err != nil {
		logger.ErrorCtx(ctx, "create user error", "user", u)
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, err)
		return
	}
	if u.Username == "" || u.Password == "" {
		logger.ErrorCtx(ctx, "login error", "reason", "empty username or password")
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, nil)
		return
	}

	user, err := db.GetUserByUsername(u.Username)
	if err != nil {
		logger.ErrorCtx(ctx, "login error", "reason", "user not found", "username", u.Username, "err", err)
		utils.Failure(ctx, w, r, param.CodeLoginFail, param.MsgLoginFail, nil)
		return
	}

	passwordOk, isLegacyHash := db.VerifyPassword(u.Password, user.Password)
	if !passwordOk {
		logger.ErrorCtx(ctx, "login error", "reason", "wrong password", "username", u.Username)
		utils.Failure(ctx, w, r, param.CodeLoginFail, param.MsgLoginFail, nil)
		return
	}

	// transparently upgrade legacy unsalted MD5 hashes to bcrypt
	if isLegacyHash {
		if err := db.UpdateUserPassword(user.ID, u.Password); err != nil {
			logger.ErrorCtx(ctx, "upgrade password hash error", "err", err)
		} else {
			logger.Info("password hash upgraded to bcrypt", "username", u.Username)
		}
	}

	session, _ := sessionStore.Get(r, sessionName)
	session.Values["user_id"] = user.ID
	session.Values["username"] = user.Username
	err = session.Save(r, w)
	if err != nil {
		logger.ErrorCtx(ctx, "save session error", "err", err)
		utils.Failure(ctx, w, r, param.CodeServerFail, param.MsgServerFail, err)
		return
	}

	// 登录成功，返回用户信息（不含密码）
	resp := map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
	}
	utils.Success(ctx, w, r, resp)
}

func RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		session, err := sessionStore.Get(r, sessionName)
		if err != nil {
			utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
			logger.ErrorCtx(ctx, "get session error", "err", err)
			return
		}
		userID, ok := session.Values["user_id"]
		if !ok || userID == nil {
			utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
			logger.ErrorCtx(ctx, "get session error", "err", err)
			return
		}

		// the cookie is only cryptographically bound to the session key;
		// re-check the user against the database so a leaked key cannot mint
		// cookies for arbitrary or deleted users
		id, ok := userID.(int)
		if !ok || id <= 0 {
			utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
			logger.ErrorCtx(ctx, "get session error", "err", "invalid user id in session")
			return
		}
		if _, err := db.GetUserByID(id); err != nil {
			utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
			logger.ErrorCtx(ctx, "session user no longer exists", "userId", id, "err", err)
			return
		}
		next.ServeHTTP(w, r)
	}
}

func GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session, err := sessionStore.Get(r, sessionName)
	if err != nil {
		utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
		logger.ErrorCtx(ctx, "get session error", "err", err)
		return
	}
	userIDValue, ok := session.Values["user_id"]
	if !ok || userIDValue == nil {
		utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
		logger.ErrorCtx(ctx, "get session error", "userId", userIDValue)
		return
	}

	userName, ok := session.Values["username"]
	if !ok || userName == nil {
		utils.Failure(ctx, w, r, param.CodeNotLogin, param.MsgNotLogin, nil)
		logger.ErrorCtx(ctx, "get session error", "userName", userName)
		return
	}

	res := map[string]interface{}{
		"user_id":  userIDValue,
		"username": userName,
	}

	// the UI prompts for a password change when the account still carries the
	// default admin/admin password. GetUserByID deliberately omits the hash,
	// so look the account up by username, which includes it.
	isDefault := false
	if name, _ := userName.(string); name != "" {
		if u, err := db.GetUserByUsername(name); err == nil {
			isDefault = db.HasDefaultPassword(u)
		}
	}
	res["is_default_password"] = isDefault

	utils.Success(ctx, w, r, res)
}

func UserLogout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	session, err := sessionStore.Get(r, sessionName)
	if err != nil {
		logger.ErrorCtx(ctx, "get session error", "err", err)
		utils.Failure(ctx, w, r, param.CodeServerFail, param.MsgServerFail, err)
		return
	}
	session.Options.MaxAge = -1
	err = session.Save(r, w)
	if err != nil {
		logger.ErrorCtx(ctx, "save session error", "err", err)
		utils.Failure(ctx, w, r, param.CodeServerFail, param.MsgServerFail, err)
		return
	}

	utils.Success(ctx, w, r, "success")
}

// RequireWriteMethod prevents safe browser navigations from changing state.
// Origin protection is applied to the complete Admin router.
func RequireWriteMethod(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodDelete {
			w.Header().Set("Allow", "POST, DELETE")
			http.Error(w, "Use POST or DELETE for this operation", http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}
