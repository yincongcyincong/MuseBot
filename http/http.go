package http

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strconv"
	"time"

	"github.com/felixge/httpsnoop"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
)

var (
	FilterPath = map[string]bool{
		"/pong": true,
	}
)

type HTTPServer struct {
	Addr string
}

func InitHTTP() {
	initImg()
	pprofServer := NewHTTPServer(fmt.Sprintf("%s", conf.BaseConfInfo.HTTPHost))
	pprofServer.Start()
}

// NewHTTPServer create http server, listen 36060 port.
func NewHTTPServer(addr string) *HTTPServer {
	if addr == "" {
		addr = ":36060"
	}
	return &HTTPServer{
		Addr: addr,
	}
}

// Start pprof server
func (p *HTTPServer) Start() {
	go func() {
		logger.Info("Starting pprof server on", "addr", p.Addr)
		wrappedMux := newHTTPHandler()

		var err error
		if conf.BaseConfInfo.CrtFile == "" || conf.BaseConfInfo.KeyFile == "" {
			err = http.ListenAndServe(p.Addr, wrappedMux)
		} else {
			err = runTLSServer(wrappedMux)
		}
		if err != nil {
			logger.Fatal("pprof server failed", "err", err)
		}
	}()
}

func newHTTPHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	mux.HandleFunc("/user/token/add", requireManagementAccess(AddUserToken))

	mux.HandleFunc("/conf/update", requireManagementAccess(UpdateConf))
	mux.HandleFunc("/conf/get", requireManagementAccess(GetConf))
	mux.HandleFunc("/command/get", requireManagementAccess(GetCommand))
	mux.HandleFunc("/restart", requireManagementAccess(Restart))
	mux.HandleFunc("/stop", requireManagementAccess(Stop))
	mux.HandleFunc("/log", requireManagementAccess(Log))

	mux.HandleFunc("/mcp/get", requireManagementAccess(GetMCPConf))
	mux.HandleFunc("/mcp/update", requireManagementAccess(UpdateMCPConf))
	mux.HandleFunc("/mcp/disable", requireManagementAccess(DisableMCPConf))
	mux.HandleFunc("/mcp/delete", requireManagementAccess(DeleteMCPConf))
	mux.HandleFunc("/mcp/sync", requireManagementAccess(SyncMCPConf))

	mux.HandleFunc("/user/list", requireManagementAccess(GetUsers))
	mux.HandleFunc("/user/insert/record", requireManagementAccess(InsertUserRecords))
	mux.HandleFunc("/record/list", requireManagementAccess(GetRecords))

	mux.HandleFunc("/rag/list", requireManagementAccess(GetRagFile))
	mux.HandleFunc("/rag/delete", requireManagementAccess(DeleteRagFile))
	mux.HandleFunc("/rag/create", requireManagementAccess(CreateRagFile))
	mux.HandleFunc("/rag/get", requireManagementAccess(GetRagFileContent))
	mux.HandleFunc("/rag/clear", requireManagementAccess(ClearAllVectorData))

	mux.HandleFunc("/pong", PongHandler)
	mux.HandleFunc("/healthz", HealthzHandler)
	mux.HandleFunc("/readyz", ReadyzHandler)
	mux.HandleFunc("/dashboard", requireManagementAccess(DashboardHandler))

	mux.HandleFunc("/communicate", requireManagementAccess(Communicate))
	mux.HandleFunc("/com/wechat", ComWechatComm)
	mux.HandleFunc("/wechat", WechatComm)
	mux.HandleFunc("/qq", QQBotComm)
	mux.HandleFunc("/onebot", OneBot)

	mux.HandleFunc("/cron/create", requireManagementAccess(CreateCron))
	mux.HandleFunc("/cron/update", requireManagementAccess(UpdateCron))
	mux.HandleFunc("/cron/update_status", requireManagementAccess(UpdateCronStatus))
	mux.HandleFunc("/cron/delete", requireManagementAccess(DeleteCron))
	mux.HandleFunc("/cron/list", requireManagementAccess(GetCrons))

	mux.HandleFunc("/task/list", requireManagementAccess(GetTaskList))
	mux.HandleFunc("/task/get", requireManagementAccess(GetTaskRun))

	// webhook trigger: POST /webhook/{token}; the exact management routes
	// below win over the /webhook/ prefix pattern in ServeMux
	mux.HandleFunc("/webhook/", TriggerWebhook)
	mux.HandleFunc("/webhook/create", requireManagementAccess(CreateWebhook))
	mux.HandleFunc("/webhook/update", requireManagementAccess(UpdateWebhook))
	mux.HandleFunc("/webhook/update_status", requireManagementAccess(UpdateWebhookStatus))
	mux.HandleFunc("/webhook/delete", requireManagementAccess(DeleteWebhook))
	mux.HandleFunc("/webhook/list", requireManagementAccess(GetWebhooks))

	mux.HandleFunc("/image", imageHandler)

	return WithRequestContext(mux)
}

func runTLSServer(wrappedMux http.Handler) error {
	caCert, err := os.ReadFile(conf.BaseConfInfo.CaFile)
	if err != nil {
		return err
	}

	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	cert, err := tls.LoadX509KeyPair(conf.BaseConfInfo.CrtFile, conf.BaseConfInfo.KeyFile)
	if err != nil {
		return err
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
		MinVersion:   tls.VersionTLS12,
	}

	server := &http.Server{
		Addr:      fmt.Sprintf("%s", conf.BaseConfInfo.HTTPHost),
		TLSConfig: tlsConfig,
		Handler:   wrappedMux,
	}

	err = server.ListenAndServeTLS("", "")
	if err != nil {
		return err
	}

	return nil
}

func WithRequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		isSSE := r.Header.Get("Accept") == "text/event-stream"

		var cancel context.CancelFunc
		if !isSSE {
			ctx, cancel = context.WithTimeout(ctx, 15*time.Minute)
			defer cancel()
		}

		logID := r.Header.Get("LogId")
		if logID == "" {
			logID = uuid.New().String()
		}
		ctx = context.WithValue(ctx, "log_id", logID)

		if conf.BaseConfInfo.BotName != "" {
			ctx = context.WithValue(ctx, "bot_name", conf.BaseConfInfo.BotName)
		}

		ctx = context.WithValue(ctx, "start_time", time.Now())

		r = r.WithContext(ctx)

		if !FilterPath[r.URL.Path] {
			logger.InfoCtx(ctx, "request start", "path", r.URL.Path)
		}

		route := "unmatched"
		if mux, ok := next.(*http.ServeMux); ok {
			if _, pattern := mux.Handler(r); pattern != "" {
				route = pattern
			}
		}
		metrics.HTTPRequestCount.WithLabelValues(route).Inc()
		inFlight := metrics.HTTPInFlight.WithLabelValues(route)
		inFlight.Inc()
		defer inFlight.Dec()
		response := httpsnoop.CaptureMetrics(next, w, r)
		status := strconv.Itoa(response.Code)
		metrics.HTTPRequests.WithLabelValues(route, status).Inc()
		metrics.HTTPDuration.WithLabelValues(route, status).Observe(response.Duration.Seconds())
	})
}
