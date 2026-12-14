package websearch

import (
	"fmt"
	"strings"
	"testing"
)

func TestSearchNormalize(t *testing.T) {
	items := []Result{
		{URL: "https:///missing-host"},
		{URL: "ftp://example.org"},
		{URL: "https://example.org", Snippet: "first"},
		{URL: "https://example.org", Title: "duplicate"},
	}
	for i := 0; i < 10; i++ {
		items = append(items, Result{URL: fmt.Sprintf("http://example.org/%d", i), Title: "example"})
	}
	got := normalize(items)
	if len(got) != 8 || got[0] != (Result{URL: "https://example.org", Title: "https://example.org", Snippet: "first"}) || got[7].URL != "http://example.org/6" {
		t.Fatalf("unexpected search results: %+v", got)
	}
}

func TestSearchQueryLimit(t *testing.T) {
	for _, name := range Providers() {
		_, err := Search(t.Context(), name, Request{Query: strings.Repeat("搜", 257)})
		if err == nil || err.Error() != "query exceeds 256 characters" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSearchParallelSession(t *testing.T) {
	s := NewSession("existing")
	if s.ID() != "existing" {
		t.Fatal("session ID changed")
	}
	_, err := Search(t.Context(), " Parallel ", Request{Query: "test"})
	if err == nil || err.Error() != "web search session is not initialized" {
		t.Fatalf("unexpected session error: %v", err)
	}
}
