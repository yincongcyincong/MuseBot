package websearch

import (
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	webSearchPrimaryTimeout  = 10 * time.Second
	webSearchFallbackTimeout = 30 * time.Second

	// webSearchUserAgent mimics a regular desktop browser. DuckDuckGo and Bing
	// both answer obvious bot user agents with a bot-check page or with
	// irrelevant ad-heavy results, which made the built-in search unusable.
	webSearchUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

var (
	webSearchURL      = "https://lite.duckduckgo.com/lite/"
	bingWebSearchURL  = "https://www.bing.com/search?mkt=en-US&setlang=en-US&q="
	bingResult        = regexp.MustCompile(`(?is)<h2[^>]*>\s*<a[^>]+href=["']([^"']+)["'][^>]*>(.*?)</a>`)
	bingWebSearchNote = regexp.MustCompile(`(?is)<p[^>]+class=["'][^"']*b_lineclamp[^"']*["'][^>]*>(.*?)</p>`)

	// duckDuckGoBotCheckReg matches DuckDuckGo's anti-bot page. It contains no
	// results, so parsing it silently produced an empty and useless response.
	duckDuckGoBotCheckReg = regexp.MustCompile(`(?i)anomaly-modal|unusual (?:traffic|activity)`)
)

func defaultSearch(ctx context.Context, req Request) ([]Result, error) {
	content, err := duckDuckGoWebSearch(ctx, req.Query)
	if err == nil {
		results := htmlResults(findWebSearchLinks(content), webSearchSnippetReg.FindAllStringSubmatch(content, -1))
		if len(results) > 0 {
			return results, nil
		}
	}
	return bingWebSearch(ctx, req.Query)
}

func duckDuckGoWebSearch(ctx context.Context, query string) (string, error) {
	requestCtx, cancel := context.WithTimeout(ctx, webSearchPrimaryTimeout)
	defer cancel()

	form := url.Values{"q": {query}}
	request, err := http.NewRequestWithContext(requestCtx, http.MethodPost, webSearchURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("User-Agent", webSearchUserAgent)
	request.Header.Set("Accept-Language", "en-US,en;q=0.9")

	httpClient := &http.Client{Timeout: webSearchPrimaryTimeout}
	response, err := httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	// DuckDuckGo answers blocked clients with 202 plus a bot-check page. Treat it
	// as a failure so the caller falls back instead of parsing an empty page.
	if response.StatusCode == http.StatusAccepted {
		return "", fmt.Errorf("web search returned HTTP %d (bot check)", response.StatusCode)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("web search returned HTTP %d", response.StatusCode)
	}

	content, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(content)) > maxBytes {
		return "", fmt.Errorf("web search response exceeds %d bytes", maxBytes)
	}
	if duckDuckGoBotCheckReg.Match(content) {
		return "", fmt.Errorf("web search returned a bot-check page")
	}
	return string(content), nil
}

func bingWebSearch(ctx context.Context, query string) ([]Result, error) {
	requestCtx, cancel := context.WithTimeout(ctx, webSearchFallbackTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, bingWebSearchURL+url.QueryEscape(query), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", webSearchUserAgent)
	request.Header.Set("Accept-Language", "en-US,en;q=0.9")

	httpClient := &http.Client{Timeout: webSearchFallbackTimeout}
	response, err := httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("fallback web search returned HTTP %d", response.StatusCode)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > maxBytes {
		return nil, fmt.Errorf("fallback web search response exceeds %d bytes", maxBytes)
	}

	page := string(content)
	results := htmlResults(findBingWebSearchLinks(page), bingWebSearchNote.FindAllStringSubmatch(page, -1))
	if len(results) == 0 {
		return nil, fmt.Errorf("web search returned no results")
	}
	return results, nil
}

var (
	webSearchLinkReg     = regexp.MustCompile(`(?is)<a[^>]+class=["']?result-link["']?[^>]*href=["']([^"']+)["'][^>]*>(.*?)</a>|<a[^>]+href=["']([^"']+)["'][^>]*class=["']?result-link["']?[^>]*>(.*?)</a>`)
	webSearchSnippetReg  = regexp.MustCompile(`(?is)<td[^>]+class=['"]result-snippet['"][^>]*>(.*?)</td>`)
	webSearchTagReg      = regexp.MustCompile(`(?s)<[^>]*>`)
	webSearchSpacesReg   = regexp.MustCompile(`\s+`)
	webSearchRedirectReg = regexp.MustCompile(`[?&]uddg=([^&]+)`)
)

type webSearchLink struct {
	URL   string
	Title string
}

func htmlResults(links []webSearchLink, snippets [][]string) []Result {
	items := make([]Result, 0, len(links))
	for index, link := range links {
		title := stripWebSearchHTML(link.Title)
		if title == "" {
			continue
		}
		item := Result{Title: title, URL: link.URL}
		if index < len(snippets) {
			item.Snippet = stripWebSearchHTML(snippets[index][1])
		}
		items = append(items, item)
	}
	return normalize(items)
}

func findBingWebSearchLinks(content string) []webSearchLink {
	matches := bingResult.FindAllStringSubmatch(content, -1)
	links := make([]webSearchLink, 0, len(matches))
	for _, match := range matches {
		links = append(links, webSearchLink{
			URL:   decodeBingRedirectURL(html.UnescapeString(match[1])),
			Title: html.UnescapeString(match[2]),
		})
	}
	return links
}

func decodeBingRedirectURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() != "www.bing.com" || parsed.Path != "/ck/a" {
		return rawURL
	}
	encoded := strings.TrimPrefix(parsed.Query().Get("u"), "a1")
	if encoded == "" {
		return rawURL
	}
	for _, encoding := range []*base64.Encoding{base64.RawURLEncoding, base64.StdEncoding, base64.RawStdEncoding} {
		if decoded, decodeErr := encoding.DecodeString(encoded); decodeErr == nil {
			decodedURL := string(decoded)
			if strings.HasPrefix(decodedURL, "http") {
				return decodedURL
			}
		}
	}
	return rawURL
}

func findWebSearchLinks(content string) []webSearchLink {
	matches := webSearchLinkReg.FindAllStringSubmatch(content, -1)
	links := make([]webSearchLink, 0, len(matches))
	for _, match := range matches {
		rawURL, title := match[1], match[2]
		if rawURL == "" {
			rawURL, title = match[3], match[4]
		}
		parsed, err := url.Parse(html.UnescapeString(rawURL))
		if err == nil && parsed.Query().Has("uddg") {
			if redirect := webSearchRedirectReg.FindStringSubmatch(rawURL); redirect != nil {
				if decoded, decodeErr := url.QueryUnescape(redirect[1]); decodeErr == nil {
					rawURL = decoded
				}
			}
		}
		links = append(links, webSearchLink{URL: html.UnescapeString(rawURL), Title: html.UnescapeString(title)})
	}
	return links
}

func stripWebSearchHTML(value string) string {
	value = webSearchTagReg.ReplaceAllString(value, " ")
	value = html.UnescapeString(value)
	return webSearchSpacesReg.ReplaceAllString(strings.TrimSpace(value), " ")
}
