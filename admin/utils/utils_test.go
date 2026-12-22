package utils

import (
	"net/http"
	"testing"

	"github.com/yincongcyincong/MuseBot/admin/db"
)

func TestNormalizeAddress(t *testing.T) {
	tests := []struct {
		input, expected string
	}{
		{"example.com", "http://example.com"},
		{"http://example.com", "http://example.com"},
		{"https://secure.com", "https://secure.com"},
	}

	for _, tt := range tests {
		got := NormalizeAddress(tt.input)
		if got != tt.expected {
			t.Errorf("NormalizeAddress(%q) = %q; want %q", tt.input, got, tt.expected)
		}
	}
}

func TestParseCommand(t *testing.T) {
	input := "-a=1 -b=2 -c=hello"
	want := map[string]string{"a": "1", "b": "2", "c": "hello"}

	got := ParseCommand(input)
	if len(got) != len(want) {
		t.Fatalf("expected map of len %d, got %d", len(want), len(got))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("expected key %q value %q, got %q", k, v, got[k])
		}
	}
}

func TestGetCrtClient(t *testing.T) {
	t.Run("empty cert files", func(t *testing.T) {
		bot := &db.Bot{}
		client := GetCrtClient(bot)
		if client == nil {
			t.Fatal("expected non-nil http.Client")
		}
		if client.Transport == nil {
			t.Fatal("expected non-nil transport")
		}
	})

	t.Run("invalid cert content", func(t *testing.T) {
		bot := &db.Bot{
			KeyFile: "invalid-key",
			CrtFile: "invalid-cert",
			CaFile:  "invalid-ca",
		}
		client := GetCrtClient(bot)
		if client == nil {
			t.Fatal("expected non-nil client even if cert is invalid")
		}
		if _, ok := client.Transport.(*http.Transport); !ok {
			t.Errorf("expected http.Transport type")
		}
	})

	t.Run("valid empty tls config", func(t *testing.T) {
		bot := &db.Bot{}
		client := GetCrtClient(bot)
		tr, ok := client.Transport.(*http.Transport)
		if !ok {
			t.Fatal("transport should be *http.Transport")
		}
		tlsCfg := tr.TLSClientConfig
		if tlsCfg == nil {
			t.Fatal("expected non-nil tls.Config")
		}
	})
}

func TestProxyClientTimeouts(t *testing.T) {
	client := GetCrtClient(&db.Bot{})
	if client.Timeout <= 0 {
		t.Fatal("ordinary requests need an overall timeout")
	}
	stream := GetSSECrtClient(&db.Bot{})
	if stream.Timeout != 0 {
		t.Fatal("stream lifetime must follow its request context")
	}
	transport := stream.Transport.(*http.Transport)
	if transport.DialContext == nil || transport.TLSHandshakeTimeout <= 0 || transport.ResponseHeaderTimeout <= 0 {
		t.Fatal("stream connection and header waits need bounded timeouts")
	}
}
