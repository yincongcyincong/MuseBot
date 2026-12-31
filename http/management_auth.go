package http

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func requireManagementAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil && len(r.TLS.VerifiedChains) > 0 {
			next(w, r)
			return
		}

		peer, _, _ := net.SplitHostPort(r.RemoteAddr)
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		if isLoopback(peer) && (strings.EqualFold(host, "localhost") || isLoopback(host)) && !fromBrowser(r) {
			next(w, r)
			return
		}
		http.Error(w, "Management API requires local access or a verified client certificate", http.StatusForbidden)
	}
}

func fromBrowser(r *http.Request) bool {
	if r.Header.Get("Origin") != "" {
		return true
	}
	for _, name := range []string{"Sec-Fetch-Site", "Sec-Fetch-Mode", "Sec-Fetch-Dest", "Sec-Fetch-User"} {
		if r.Header.Get(name) != "" {
			return true
		}
	}
	return false
}

func isLoopback(host string) bool {
	ip, err := netip.ParseAddr(strings.Trim(host, "[]"))
	return err == nil && ip.Unmap().IsLoopback()
}
