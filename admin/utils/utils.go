package utils

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/yincongcyincong/MuseBot/admin/db"
	"github.com/yincongcyincong/MuseBot/logger"
)

func GetCrtClient(bot *db.Bot) *http.Client {
	return newCrtClient(bot, time.Minute)
}

// Streaming responses inherit cancellation from the incoming request, while
// connection establishment and response headers retain bounded timeouts.
func GetSSECrtClient(bot *db.Bot) *http.Client {
	return newCrtClient(bot, 0)
}

func newCrtClient(bot *db.Bot, timeout time.Duration) *http.Client {
	transport := &http.Transport{
		TLSClientConfig:       &tls.Config{},
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}

	if bot.KeyFile != "" && bot.CrtFile != "" && bot.CaFile != "" {
		clientCert, err := tls.X509KeyPair([]byte(bot.CrtFile), []byte(bot.KeyFile))
		if err != nil {
			logger.Error("Failed to load client cert/key", "err", err)
			return client
		}

		// Load CA cert from memory into cert pool
		caCertPool := x509.NewCertPool()
		if ok := caCertPool.AppendCertsFromPEM([]byte(bot.CaFile)); !ok {
			logger.Error("Failed to append CA certificate to pool")
			return client
		}

		// TLS config with mTLS
		tlsConfig := &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      caCertPool,
		}
		transport.TLSClientConfig = tlsConfig
	}

	return client
}

func NormalizeAddress(addr string) string {
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}
	return "http://" + addr
}

func ParseCommand(str string) map[string]string {
	str = strings.ReplaceAll(str, "\n", " ")

	parts := strings.Fields(str)
	m := make(map[string]string)

	for _, part := range parts {
		if strings.HasPrefix(part, "-") {
			kv := strings.SplitN(part[1:], "=", 2)
			if len(kv) == 2 {
				m[kv[0]] = strings.ReplaceAll(kv[1], "'", "")
			}
		}
	}

	return m
}
