package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/yincongcyincong/MuseBot/metrics"
)

// TestNewPProfServer checks that the server is created with the correct address.
func TestNewPProfServer(t *testing.T) {
	// Case: with custom port
	server := NewHTTPServer(":12345")
	if server.Addr != ":12345" {
		t.Errorf("Expected address :12345, got %s", server.Addr)
	}

	// Case: with empty string (should fallback to :36060)
	server = NewHTTPServer("")
	if server.Addr != ":36060" {
		t.Errorf("Expected default address :36060, got %s", server.Addr)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	handler := newHTTPHandler()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "musebot_http_requests_in_flight") {
		t.Fatalf("expected MuseBot metrics, got HTTP %d with %d bytes", w.Code, w.Body.Len())
	}
}

func TestHTTPMetricsUseRouteAndPreserveFlushing(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/test-stream/", func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
	})
	handler := WithRequestContext(mux)

	for _, test := range []struct {
		path, route, status string
	}{
		{"/test-stream/token-one", "/test-stream/", "200"},
		{"/test-stream/token-two", "/test-stream/", "200"},
		{"/unknown-test-path", "unmatched", "404"},
	} {
		counter := metrics.HTTPRequests.WithLabelValues(test.route, test.status)
		before := testutil.ToFloat64(counter)
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, test.path, nil))
		if got := testutil.ToFloat64(counter); got != before+1 {
			t.Errorf("route %q status %q: count = %v, want %v", test.route, test.status, got, before+1)
		}
	}
}
