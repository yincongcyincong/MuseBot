package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	webRouterReadMaxRunes = 20000
	webRouterReadMaxBytes = 4 * 1024 * 1024
)

// WebReadResponse is what the web_read tool returns to the task model.
type WebReadResponse struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Truncated bool   `json:"truncated,omitempty"`
}

// WebRouterReadPage runs `webrouter extract` to read one public page as
// markdown, so a task can read the full text behind a search result instead of
// its snippet. Like WebRouterWebSearch it uses WEBROUTER_COMMAND when set and a
// minimal environment without MuseBot's API keys, so only WebRouter's keyless
// extract backends are used; WebRouter moves to the next keyless backend when
// one fails. If every backend fails, the error is returned to the task, which
// still has the search snippets.
func WebRouterReadPage(ctx context.Context, pageURL string) (string, error) {
	pageURL = strings.TrimSpace(pageURL)
	if err := checkWebReadURL(pageURL); err != nil {
		return "", err
	}
	command := strings.Fields(os.Getenv("WEBROUTER_COMMAND"))
	if len(command) == 0 {
		command = []string{webRouterDefaultCommand}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, webSearchTimeout)
	defer cancel()

	args := append(append([]string{}, command[1:]...), "extract",
		"--format", "markdown",
		"--timeout", strconv.Itoa(int((webSearchTimeout-5*time.Second)/time.Second)),
		"--", pageURL)
	cmd := exec.CommandContext(ctx, command[0], args...)
	cmd.Env = webRouterCommandEnvironment()
	stdout := &cappedBuffer{limit: webRouterReadMaxBytes}
	stderr := &cappedBuffer{limit: webRouterStderrMaxBytes}
	cmd.Stdout, cmd.Stderr = stdout, stderr

	runErr := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", fmt.Errorf("WebRouter extract stopped: %w", ctxErr)
	}
	if runErr != nil {
		return "", webRouterError("extract", runErr, stderr.Bytes())
	}
	if stdout.overflow {
		return "", fmt.Errorf("WebRouter extract response exceeds %d bytes", webRouterReadMaxBytes)
	}
	return parseWebRouterExtract(pageURL, stdout.Bytes())
}

// checkWebReadURL accepts only public http(s) URLs. Local and private hosts are
// refused before the command runs; a public name that resolves to a private
// address is not detected here.
func checkWebReadURL(pageURL string) error {
	if pageURL == "" {
		return fmt.Errorf("url is required")
	}
	if len(pageURL) > 2048 {
		return fmt.Errorf("url exceeds 2048 characters")
	}
	parsed, err := url.Parse(pageURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return fmt.Errorf("url must be an absolute http or https URL")
	}
	if parsed.User != nil {
		return fmt.Errorf("url must not contain credentials")
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") || (!strings.Contains(host, ".") && net.ParseIP(host) == nil) {
		return fmt.Errorf("url must point to a public host")
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()) {
		return fmt.Errorf("url must point to a public host")
	}
	return nil
}

func parseWebRouterExtract(pageURL string, content []byte) (string, error) {
	var response struct {
		Documents []struct {
			URL     string `json:"url"`
			Title   string `json:"title"`
			Content string `json:"content"`
		} `json:"documents"`
		Failures []struct {
			URL   string `json:"url"`
			Error string `json:"error"`
		} `json:"failures"`
	}
	if err := json.Unmarshal(content, &response); err != nil {
		return "", fmt.Errorf("decode WebRouter extract result: %w", err)
	}
	for _, document := range response.Documents {
		text := strings.TrimSpace(document.Content)
		if text == "" {
			continue
		}
		output := WebReadResponse{URL: pageURL, Title: strings.TrimSpace(document.Title), Content: text}
		if output.Title == "" {
			output.Title = pageURL
		}
		if runes := []rune(text); len(runes) > webRouterReadMaxRunes {
			output.Content = string(runes[:webRouterReadMaxRunes])
			output.Truncated = true
		}
		encoded, err := json.Marshal(output)
		return string(encoded), err
	}
	for _, failure := range response.Failures {
		if failure.Error != "" {
			return "", fmt.Errorf("WebRouter extract failed: %s", failure.Error)
		}
	}
	return "", fmt.Errorf("WebRouter extract returned no page text")
}
