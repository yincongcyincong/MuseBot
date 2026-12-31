package controller

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yincongcyincong/MuseBot/param"
)

const (
	loginWindow       = 15 * time.Minute
	loginLockout      = 15 * time.Minute
	loginIPLimit      = 5
	loginAccountLimit = 20
	loginMaxEntries   = 10000
)

type loginAttempts struct {
	failures    int
	firstFail   time.Time
	lockedUntil time.Time
}

type loginLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]*loginAttempts
}

var loginGuard = newLoginLimiter(time.Now)

func newLoginLimiter(now func() time.Time) *loginLimiter {
	return &loginLimiter{now: now, entries: make(map[string]*loginAttempts)}
}

func loginKeys(r *http.Request, username string) map[string]int {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return map[string]int{
		"ip:" + ip:                          loginIPLimit,
		"user:" + strings.ToLower(username): loginAccountLimit,
	}
}

func (l *loginLimiter) retryAfter(keys map[string]int) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	var wait time.Duration
	for key := range keys {
		if entry := l.entries[key]; entry != nil && now.Before(entry.lockedUntil) {
			wait = max(wait, entry.lockedUntil.Sub(now))
		}
	}
	return wait
}

func (l *loginLimiter) fail(keys map[string]int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.entries) >= loginMaxEntries {
		l.pruneLocked(now)
	}
	for key, limit := range keys {
		entry := l.entries[key]
		if entry == nil || now.Sub(entry.firstFail) > loginWindow {
			entry = &loginAttempts{firstFail: now}
			l.entries[key] = entry
		}
		entry.failures++
		if entry.failures >= limit {
			entry.lockedUntil = now.Add(loginLockout)
			entry.failures = 0
			entry.firstFail = now
		}
	}
}

func (l *loginLimiter) succeed(keys map[string]int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key := range keys {
		delete(l.entries, key)
	}
}

func (l *loginLimiter) pruneLocked(now time.Time) {
	for key, entry := range l.entries {
		if now.After(entry.lockedUntil) && now.Sub(entry.firstFail) > loginWindow {
			delete(l.entries, key)
		}
	}
}

func writeLoginLocked(w http.ResponseWriter, wait time.Duration) {
	seconds := int(wait.Round(time.Second).Seconds())
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":    param.CodeLoginFail,
		"message": fmt.Sprintf("too many failed logins, try again in %d seconds", seconds),
	})
}
