package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yincongcyincong/MuseBot/admin/db"
	"github.com/yincongcyincong/MuseBot/param"
)

func loginRequest(remote, username, password string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/user/login",
		strings.NewReader(`{"username":"`+username+`","password":"`+password+`"}`))
	r.RemoteAddr = remote
	ctx := context.WithValue(r.Context(), "log_id", "test")
	ctx = context.WithValue(ctx, "start_time", time.Now())
	return r.WithContext(ctx)
}

func withLoginGuard(t *testing.T, now func() time.Time) {
	t.Helper()
	previous := loginGuard
	loginGuard = newLoginLimiter(now)
	t.Cleanup(func() { loginGuard = previous })
}

func TestUserLoginLocksAfterRepeatedFailures(t *testing.T) {
	clock := time.Unix(1_800_000_000, 0)
	withLoginGuard(t, func() time.Time { return clock })
	if err := db.CreateUser("limit_user", "right-password"); err != nil {
		t.Fatalf("create user fail: %v", err)
	}
	u, err := db.GetUserByUsername("limit_user")
	if err != nil {
		t.Fatalf("get user fail: %v", err)
	}
	defer func() { _ = db.DeleteUser(u.ID) }()

	for i := 0; i < loginIPLimit; i++ {
		w := httptest.NewRecorder()
		UserLogin(w, loginRequest("192.0.2.1:1000", "limit_user", "wrong"))
		if res := decodeResponse(w); res == nil || res.Code != param.CodeLoginFail {
			t.Fatalf("attempt %d: want login fail, got %+v", i, res)
		}
	}

	w := httptest.NewRecorder()
	UserLogin(w, loginRequest("192.0.2.1:1000", "limit_user", "right-password"))
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("locked IP: want 429 with Retry-After, got %d", w.Code)
	}
	if res := decodeResponse(w); res == nil || res.Code != param.CodeLoginFail || !strings.Contains(res.Message, "try again") {
		t.Fatalf("locked IP: want a JSON login failure the UI can show, got %+v", res)
	}

	w = httptest.NewRecorder()
	UserLogin(w, loginRequest("192.0.2.2:1000", "limit_user", "right-password"))
	if res := decodeResponse(w); res == nil || res.Code != param.CodeSuccess {
		t.Fatalf("another IP should still log in, got %+v", res)
	}

	clock = clock.Add(loginLockout + time.Second)
	w = httptest.NewRecorder()
	UserLogin(w, loginRequest("192.0.2.1:1000", "limit_user", "right-password"))
	if res := decodeResponse(w); res == nil || res.Code != param.CodeSuccess {
		t.Fatalf("lock should expire, got %+v", res)
	}
}

func TestLoginLimiterLocksAccountAcrossIPs(t *testing.T) {
	clock := time.Unix(1_800_000_000, 0)
	limiter := newLoginLimiter(func() time.Time { return clock })
	for i := 0; i < loginAccountLimit; i++ {
		limiter.fail(loginKeys(&http.Request{RemoteAddr: "198.51.100." + string(rune('a'+i)) + ":1"}, "Admin"))
	}
	if limiter.retryAfter(loginKeys(&http.Request{RemoteAddr: "203.0.113.9:1"}, "admin")) <= 0 {
		t.Fatal("account should be locked for every IP after too many failures")
	}
	if limiter.retryAfter(loginKeys(&http.Request{RemoteAddr: "203.0.113.9:1"}, "other")) > 0 {
		t.Fatal("other accounts should not be locked")
	}
}

func TestLoginLimiterForgetsOldFailures(t *testing.T) {
	clock := time.Unix(1_800_000_000, 0)
	limiter := newLoginLimiter(func() time.Time { return clock })
	keys := loginKeys(&http.Request{RemoteAddr: "192.0.2.7:1"}, "admin")
	for i := 0; i < loginIPLimit-1; i++ {
		limiter.fail(keys)
	}
	clock = clock.Add(loginWindow + time.Second)
	limiter.fail(keys)
	if limiter.retryAfter(keys) > 0 {
		t.Fatal("failures outside the window should not count")
	}
}
