package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yincongcyincong/MuseBot/admin/controller"
)

func TestAdminWriteProtection(t *testing.T) {
	calls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/bot/stop", controller.RequireWriteMethod(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	}))
	handler := http.NewCrossOriginProtection().Handler(mux)
	for _, tc := range []struct {
		name, method, origin, site string
		want                       int
	}{
		{"navigation", "GET", "", "cross-site", 405},
		{"head", "HEAD", "", "", 405},
		{"cross-site form", "POST", "https://other.example", "cross-site", 403},
		{"origin fallback", "POST", "https://other.example", "", 403},
		{"same origin", "POST", "http://admin.example", "same-origin", 204},
		{"delete", "DELETE", "http://admin.example", "same-origin", 204},
		{"API client", "POST", "", "", 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := calls
			r := httptest.NewRequest(tc.method, "http://admin.example/bot/stop", nil)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Sec-Fetch-Site", tc.site)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Errorf("status %d, want %d", w.Code, tc.want)
			}
			if tc.want != 204 && calls != before {
				t.Error("rejected request reached state-changing handler")
			}
		})
	}
}
