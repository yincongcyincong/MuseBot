package websearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type httpProvider struct {
	name        string
	bearerEnv   string
	secretURL   bool
	build       func(context.Context, string) (*http.Request, error)
	decode      func([]byte) ([]Result, error)
	statusError func(*http.Request, int, []byte) error
}

var searchHTTPClient = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		origin := via[0].URL
		if len(via) >= 10 || req.URL.Scheme != origin.Scheme || !strings.EqualFold(req.URL.Host, origin.Host) {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

var noRedirectSearchHTTPClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func postJSON(ctx context.Context, endpoint string, payload any) (*http.Request, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func (p httpProvider) search(ctx context.Context, input Request) ([]Result, error) {
	var key string
	if p.bearerEnv != "" {
		key = strings.TrimSpace(os.Getenv(p.bearerEnv))
		if key == "" {
			return nil, fmt.Errorf("%s is not set", p.bearerEnv)
		}
	}
	req, err := p.build(ctx, input.Query)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "MuseBot/"+p.name+"Search")
	client := searchHTTPClient
	if p.secretURL {
		client = noRedirectSearchHTTPClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, p.requestError(ctx, "request", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return nil, fmt.Errorf("%s search returned HTTP %d: redirect refused", p.name, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, p.requestError(ctx, "response read", err)
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("%s search response exceeds %d bytes", p.name, maxBytes)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, p.statusError(req, resp.StatusCode, data)
	}
	items, err := p.decode(data)
	if err != nil {
		return nil, fmt.Errorf("decode %s search results: %w", p.name, err)
	}
	return apiResults(p.name, items)
}

func (p httpProvider) requestError(ctx context.Context, action string, err error) error {
	if !p.secretURL {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return fmt.Errorf("%s search %s failed", p.name, action)
}
