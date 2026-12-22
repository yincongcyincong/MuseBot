package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"
)

const (
	webRouterReadMaxRunes = 20000
	webRouterReadMaxBytes = 4 * 1024 * 1024
)

type WebReadResponse struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Truncated bool   `json:"truncated,omitempty"`
}

func WebRouterReadPage(ctx context.Context, pageURL string) (string, error) {
	pageURL = strings.TrimSpace(pageURL)
	if err := checkWebReadURL(pageURL); err != nil {
		return "", err
	}
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	data, err := runWebRouter(ctx, "extract", pageURL, webRouterReadMaxBytes, "--format", "markdown")
	if err != nil {
		return "", err
	}
	return parseWebRouterExtract(pageURL, data)
}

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
