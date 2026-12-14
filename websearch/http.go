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
	build       func(context.Context, string) (*http.Request, error)
	decode      func([]byte) ([]Result, error)
	statusError func(*http.Request, int, []byte) error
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
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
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
