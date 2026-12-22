package clients

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/mcpclient/param"
)

const (
	clientImplName      = "MuseBot"
	clientImplVersion   = "1.0.0"
	pingInterval        = 10 * time.Second
	pingTimeout         = 10 * time.Second
	newProtocolVersion  = "2026-07-28"
	maxReconnectBackoff = 5 * time.Minute
)

var mcpClients sync.Map

type MCPClient struct {
	Conf *param.MCPClientConf

	mu            sync.RWMutex
	session       *mcp.ClientSession
	tools         []*mcp.Tool
	keepaliveCtx  context.Context
	stopKeepalive context.CancelFunc
	closeStderr   func()

	reconnectAttempts int
	nextReconnect     time.Time
}

func ReadConfigFile(configFilePath string) (*param.McpClientGoConfig, error) {
	data, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, err
	}

	config := new(param.McpClientGoConfig)
	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

func InitByConfFile(configFilePath string) ([]*param.MCPClientConf, error) {
	config, err := ReadConfigFile(configFilePath)
	if err != nil {
		return nil, err
	}

	mcs := make([]*param.MCPClientConf, 0, len(config.McpServers))
	for mcpName, mcpConf := range config.McpServers {
		if clientConf := GetOneMCPClient(mcpName, mcpConf); clientConf != nil {
			mcs = append(mcs, clientConf)
		}
	}
	return mcs, nil
}

func GetOneMCPClient(mcpName string, mcpConf *param.MCPConfig) *param.MCPClientConf {
	if mcpConf == nil || mcpConf.Disabled {
		return nil
	}

	switch getMcpType(mcpConf) {
	case param.StdioConfigType:
		return &param.MCPClientConf{
			Name:        mcpName,
			Description: mcpConf.Description,
			ClientType:  param.StdioType,
			StdioConf: &param.StdioClientConfig{
				Command: mcpConf.Command,
				Env:     changeEnvMapToSlice(mcpConf.Env),
				Args:    mcpConf.Args,
			},
		}
	case param.HTTPConfigType:
		httpType, err := checkSSEOrHTTP(mcpConf.Url)
		if err != nil {
			logger.Error("check mcp url transport fail", "server", mcpName, "url", mcpConf.Url, "err", err)
			return nil
		}
		return &param.MCPClientConf{
			Name:        mcpName,
			Description: mcpConf.Description,
			ClientType:  httpType,
			URL:         mcpConf.Url,
			Headers:     mcpConf.Headers,
			OAuth:       mcpConf.OAuth,
		}
	default:
		logger.Error("mcp type not exist", "server", mcpName, "type", mcpConf.Type)
		return nil
	}
}

func RegisterMCPClient(ctx context.Context, params []*param.MCPClientConf) map[string]error {
	errs := make(map[string]error)
	if len(params) == 0 {
		return errs
	}

	var (
		wg    sync.WaitGroup
		mutex sync.Mutex
	)
	for _, clientParam := range params {
		wg.Add(1)
		go func(cp *param.MCPClientConf) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					mutex.Lock()
					errs[cp.Name] = fmt.Errorf("panic: %v", r)
					mutex.Unlock()
					logger.Error("mcp client panic", "server", cp.Name, "panic", r)
				}
			}()
			if err := connectMCPClient(ctx, cp); err != nil {
				mutex.Lock()
				errs[cp.Name] = err
				mutex.Unlock()
			}
		}(clientParam)
	}
	wg.Wait()
	return errs
}

func connectMCPClient(ctx context.Context, conf *param.MCPClientConf) error {
	transport, closeStderr, err := buildTransport(conf)
	if err != nil {
		return err
	}

	session, err := connectSession(ctx, transport)
	if err != nil {
		if closeStderr != nil {
			closeStderr()
		}
		return err
	}

	mc := &MCPClient{Conf: conf, session: session, closeStderr: closeStderr}
	tools, err := mc.GetAllTools(ctx)
	if err != nil {
		_ = session.Close()
		if closeStderr != nil {
			closeStderr()
		}
		return err
	}
	mc.tools = tools

	if old, ok := mcpClients.Load(conf.Name); ok {
		old.(*MCPClient).Close()
	}

	mc.keepaliveCtx, mc.stopKeepalive = context.WithCancel(context.Background())
	mcpClients.Store(conf.Name, mc)
	go mc.handlePing()
	logger.Info("mcp client registered", "server", conf.Name, "type", conf.ClientType, "tools", len(tools))
	return nil
}

func connectSession(ctx context.Context, transport mcp.Transport) (*mcp.ClientSession, error) {
	client := mcp.NewClient(&mcp.Implementation{
		Name:    clientImplName,
		Version: clientImplVersion,
	}, nil)
	return client.Connect(ctx, transport, nil)
}

func buildTransport(conf *param.MCPClientConf) (mcp.Transport, func(), error) {
	switch conf.ClientType {
	case param.StdioType:
		if conf.StdioConf == nil {
			return nil, nil, fmt.Errorf("stdio server %s has no command", conf.Name)
		}
		cmd := exec.Command(conf.StdioConf.Command, conf.StdioConf.Args...)
		cmd.Env = append(os.Environ(), conf.StdioConf.Env...)
		closeStderr, err := captureStderr(cmd, conf.Name)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CommandTransport{Command: cmd}, closeStderr, nil

	case param.SSEType:
		return &mcp.SSEClientTransport{
			Endpoint:   conf.URL,
			HTTPClient: headerHTTPClient(conf.Headers, nil),
		}, nil, nil

	case param.HTTPStreamer:
		return &mcp.StreamableClientTransport{
			Endpoint:     conf.URL,
			HTTPClient:   headerHTTPClient(conf.Headers, nil),
			OAuthHandler: newOAuthHandler(conf.OAuth),
		}, nil, nil

	default:
		return nil, nil, fmt.Errorf("unsupported mcp client type %q", conf.ClientType)
	}
}

func captureStderr(cmd *exec.Cmd, name string) (func(), error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = w
	go func() {
		defer r.Close()
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			logger.Info("mcp server stderr", "server", name, "msg", scanner.Text())
		}
	}()
	return func() { _ = w.Close() }, nil
}

func headerHTTPClient(headers map[string]string, base *http.Client) *http.Client {
	if len(headers) == 0 {
		if base == nil {
			return nil
		}
		return base
	}
	inner := http.DefaultTransport
	if base != nil && base.Transport != nil {
		inner = base.Transport
	}
	return &http.Client{
		Transport: &headerRoundTripper{base: inner, headers: headers},
		Timeout:   0,
	}
}

type headerRoundTripper struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	for key, value := range t.headers {
		clone.Header.Set(key, value)
	}
	return t.base.RoundTrip(clone)
}

func GetMCPClient(name string) (*MCPClient, error) {
	v, ok := mcpClients.Load(name)
	if !ok {
		return nil, fmt.Errorf("client %s not found", name)
	}
	return v.(*MCPClient), nil
}

func GetMCPClientByToolName(toolName string) (*MCPClient, error) {
	var match *MCPClient
	var ambiguous bool
	mcpClients.Range(func(_, value any) bool {
		client := value.(*MCPClient)
		for _, tool := range client.Tools() {
			if tool.Name == toolName {
				if match != nil {
					ambiguous = true
					return false
				}
				match = client
				break
			}
		}
		return true
	})
	if ambiguous {
		return nil, fmt.Errorf("ambiguous MCP tool %q", toolName)
	}
	if match == nil {
		return nil, fmt.Errorf("tool %s not found", toolName)
	}
	return match, nil
}

func ResolveToolName(toolName string) string {
	if _, err := GetMCPClientByToolName(toolName); err == nil {
		return toolName
	}
	if idx := strings.LastIndex(toolName, "__"); idx >= 0 && idx+2 < len(toolName) {
		suffix := toolName[idx+2:]
		if _, err := GetMCPClientByToolName(suffix); err == nil {
			return suffix
		}
	}
	return toolName
}

func (m *MCPClient) Tools() []*mcp.Tool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]*mcp.Tool(nil), m.tools...)
}

func (m *MCPClient) GetAllTools(ctx context.Context) ([]*mcp.Tool, error) {
	m.mu.RLock()
	session := m.session
	m.mu.RUnlock()
	if session == nil {
		return nil, fmt.Errorf("mcp client %s is not connected", m.Conf.Name)
	}

	return listSessionTools(ctx, session)
}

func listSessionTools(ctx context.Context, session *mcp.ClientSession) ([]*mcp.Tool, error) {
	var all []*mcp.Tool
	var cursor string
	for {
		result, err := session.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			return nil, err
		}
		all = append(all, result.Tools...)
		if result.NextCursor == "" {
			return all, nil
		}
		cursor = result.NextCursor
	}
}

func (m *MCPClient) ExecTools(ctx context.Context, name string, params map[string]interface{}) (string, error) {
	m.mu.RLock()
	session := m.session
	var useTool *mcp.Tool
	for _, tool := range m.tools {
		if tool.Name == name {
			useTool = tool
			break
		}
	}
	m.mu.RUnlock()

	if useTool == nil {
		return "", fmt.Errorf("tool %s not found", name)
	}
	_, required := inputSchemaParts(useTool.InputSchema)
	for _, reqParam := range required {
		if _, ok := params[reqParam]; !ok {
			return "", fmt.Errorf("required parameter %s not found", reqParam)
		}
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: params})
	if err != nil && isConnectionError(err) {
		if m.rebuildSession(fmt.Sprintf("call %s failed: %v", name, err)) {
			m.mu.RLock()
			session = m.session
			m.mu.RUnlock()
			result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: params})
		}
	}
	if err != nil {
		return "", err
	}
	content := ResultString(result)
	if result != nil && result.IsError {
		if content == "" {
			return "", fmt.Errorf("mcp tool %s failed", name)
		}
		return "", fmt.Errorf("mcp tool %s failed: %s", name, content)
	}
	return content, nil
}

func (m *MCPClient) handlePing() {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("mcp keepalive panic", "server", m.Conf.Name, "panic", r)
		}
	}()

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.restartMCPServer()
		case <-m.keepaliveCtx.Done():
			return
		}
	}
}

func pingParams(session *mcp.ClientSession) *mcp.PingParams {
	params := &mcp.PingParams{}
	initResult := session.InitializeResult()
	if initResult == nil || initResult.ProtocolVersion < newProtocolVersion {
		return params
	}
	params.Meta = mcp.Meta{
		mcp.MetaKeyProtocolVersion: initResult.ProtocolVersion,
		mcp.MetaKeyClientInfo: &mcp.Implementation{
			Name:    clientImplName,
			Version: clientImplVersion,
		},
		mcp.MetaKeyClientCapabilities: map[string]any{
			"roots": map[string]any{"listChanged": true},
		},
	}
	return params
}

func isMethodNotFound(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "method not found")
}

func isConnectionError(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, mcp.ErrConnectionClosed) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, os.ErrClosed) ||
		strings.Contains(err.Error(), "connection reset by peer")
}

func reconnectBackoff(attempts int) time.Duration {
	if attempts <= 1 {
		return pingInterval
	}
	if attempts > 6 {
		return maxReconnectBackoff
	}
	backoff := pingInterval << (attempts - 1)
	if backoff > maxReconnectBackoff || backoff <= 0 {
		return maxReconnectBackoff
	}
	return backoff
}

func (m *MCPClient) restartMCPServer() {
	m.mu.RLock()
	session := m.session
	m.mu.RUnlock()
	if session == nil {
		return
	}

	pingCtx, cancel := context.WithTimeout(m.keepaliveCtx, pingTimeout)
	err := session.Ping(pingCtx, pingParams(session))
	cancel()
	if err == nil || m.keepaliveCtx.Err() != nil {
		m.mu.Lock()
		m.reconnectAttempts = 0
		m.nextReconnect = time.Time{}
		m.mu.Unlock()
		return
	}
	if isMethodNotFound(err) {
		logger.Debug("mcp ping not supported by server, connection alive", "server", m.Conf.Name)
		return
	}

	m.rebuildSession(fmt.Sprintf("ping fail: %v", err))
}

func (m *MCPClient) rebuildSession(reason string) bool {
	now := time.Now()
	m.mu.Lock()
	if now.Before(m.nextReconnect) {
		attempt, retryIn := m.reconnectAttempts, time.Until(m.nextReconnect)
		m.mu.Unlock()
		logger.Debug("mcp reconnect gated by backoff", "server", m.Conf.Name,
			"attempt", attempt, "retryIn", retryIn.Round(time.Second))
		return false
	}
	session := m.session
	if session == nil {
		m.mu.Unlock()
		return false
	}
	m.reconnectAttempts++
	attempt := m.reconnectAttempts
	m.nextReconnect = now.Add(reconnectBackoff(attempt))
	m.mu.Unlock()

	logger.Warn("mcp reconnecting", "server", m.Conf.Name, "reason", reason, "attempt", attempt)

	transport, closeStderr, tErr := buildTransport(m.Conf)
	if tErr != nil {
		logger.Error("mcp rebuild transport fail", "server", m.Conf.Name, "err", tErr)
		return false
	}
	newSession, err := connectSession(m.keepaliveCtx, transport)
	if err != nil {
		logger.Error("mcp reconnect fail", "server", m.Conf.Name, "err", err)
		if closeStderr != nil {
			closeStderr()
		}
		return false
	}

	tools, err := listSessionTools(m.keepaliveCtx, newSession)
	m.mu.Lock()
	if err != nil || m.keepaliveCtx.Err() != nil || m.session != session {
		m.mu.Unlock()
		_ = newSession.Close()
		if closeStderr != nil {
			closeStderr()
		}
		if err != nil && m.keepaliveCtx.Err() == nil {
			logger.Error("mcp list tools after reconnect fail", "server", m.Conf.Name, "err", err)
		}
		return false
	}
	oldCloseStderr := m.closeStderr
	m.session = newSession
	m.closeStderr = closeStderr
	m.tools = tools
	m.mu.Unlock()

	_ = session.Close()
	if oldCloseStderr != nil {
		oldCloseStderr()
	}
	logger.Info("mcp client reconnected", "server", m.Conf.Name, "tools", len(tools))
	return true
}

func (m *MCPClient) Close() {
	if m.stopKeepalive != nil {
		m.stopKeepalive()
	}
	m.mu.Lock()
	session := m.session
	closeStderr := m.closeStderr
	m.session = nil
	m.closeStderr = nil
	m.tools = nil
	m.mu.Unlock()
	if session != nil {
		_ = session.Close()
	}
	if closeStderr != nil {
		closeStderr()
	}
}

func RemoveMCPClient(name string) error {
	c, err := GetMCPClient(name)
	if err != nil {
		return err
	}
	c.Close()
	mcpClients.Delete(name)
	return nil
}

func ClearAllMCPClient() {
	mcpClients.Range(func(key, value any) bool {
		value.(*MCPClient).Close()
		mcpClients.Delete(key)
		return true
	})
}

func getMcpType(conf *param.MCPConfig) string {
	if conf.Type != "" {
		return conf.Type
	}
	if conf.Command != "" {
		return param.StdioConfigType
	}
	return param.HTTPConfigType
}

func changeEnvMapToSlice(env map[string]string) []string {
	if len(env) == 0 {
		return nil
	}
	res := make([]string, 0, len(env))
	for k, v := range env {
		res = append(res, k+"="+v)
	}
	return res
}

func checkSSEOrHTTP(url string) (string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if strings.EqualFold(resp.Header.Get("Content-Type"), "text/event-stream") {
		return param.SSEType, nil
	}
	return param.HTTPStreamer, nil
}
