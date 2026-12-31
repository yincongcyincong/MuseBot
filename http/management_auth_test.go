package http

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestManagementAccess(t *testing.T) {
	handler := requireManagementAccess(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	for _, tc := range []struct {
		name, host, peer, origin string
		fetch                    map[string]string
		verified                 bool
		want                     int
	}{
		{"local", "localhost:36060", "127.0.0.1:1234", "", nil, false, 204},
		{"remote", "localhost:36060", "192.0.2.10:1234", "", nil, false, 403},
		{"nonlocal host", "example.com", "127.0.0.1:1234", "", nil, false, 403},
		{"browser origin", "localhost", "127.0.0.1:1234", "https://example.com", nil, false, 403},
		{"browser address bar", "127.0.0.1:36060", "127.0.0.1:1234", "", map[string]string{"Sec-Fetch-Site": "none", "Sec-Fetch-Mode": "navigate"}, false, 403},
		{"same origin page fetch", "localhost:36060", "127.0.0.1:1234", "", map[string]string{"Sec-Fetch-Site": "same-origin"}, false, 403},
		{"browser image load", "localhost:36060", "127.0.0.1:1234", "", map[string]string{"Sec-Fetch-Dest": "image"}, false, 403},
		{"verified TLS", "bot.example.com", "192.0.2.10:1234", "", nil, true, 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/", nil)
			r.RemoteAddr = tc.peer
			r.Header.Set("Origin", tc.origin)
			for name, value := range tc.fetch {
				r.Header.Set(name, value)
			}
			if tc.verified {
				r.TLS = &tls.ConnectionState{VerifiedChains: [][]*x509.Certificate{{{}}}}
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Errorf("got status %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestValidRagFileName(t *testing.T) {
	if !validRagFileName("部署手册.txt") {
		t.Fatal("expected a plain filename to be valid")
	}
	for _, name := range []string{"", ".", "..", "folder/file.txt", "folder\\file.txt", "/file.txt"} {
		if validRagFileName(name) {
			t.Errorf("unexpectedly accepted non-flat filename %q", name)
		}
	}
}

func TestManagementRejectsBrowserNavigation(t *testing.T) {
	server := httptest.NewServer(newHTTPHandler())
	defer server.Close()
	for _, path := range []string{"/conf/get", "/restart?params=-admin_user_ids=1", "/stop"} {
		req, _ := http.NewRequest(http.MethodGet, server.URL+path, nil)
		req.Header.Set("Sec-Fetch-Site", "none")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Dest", "document")
		req.Header.Set("Sec-Fetch-User", "?1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: browser navigation got %d, want 403", path, resp.StatusCode)
		}
	}
	resp, err := http.Get(server.URL + "/pong")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("/pong got %d", resp.StatusCode)
	}
}
