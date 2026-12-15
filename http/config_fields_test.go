package http

import (
	"flag"
	"testing"
)

func TestConfigCommandFields(t *testing.T) {
	old := flag.CommandLine
	t.Cleanup(func() { flag.CommandLine = old })
	flag.CommandLine = flag.NewFlagSet("render", flag.ContinueOnError)
	flag.String("bot_name", "sample", "")
	flag.String("http_host", ":9000", "")
	flag.Int("max_tokens", 10, "")
	flag.Bool("use_tools", false, "")
	cfg := struct {
		Name      string          `json:"bot_name"`
		Unchanged int             `json:"max_tokens"`
		Internal  string          `json:"-"`
		Host      string          `json:"http_host"`
		IDs       map[string]bool `json:"allowed_user_ids"`
		Enabled   bool            `json:"use_tools"`
		Extra     string          `json:"extra"`
	}{"sample", 10, "skip", ":9000", map[string]bool{"42": true}, true, "space here"}
	want := "-bot_name=sample\n-http_host=:9000\n-allowed_user_ids=42\n-use_tools=true\n-extra=space here\n"
	if got := CompareFlagsWithStructTags(&cfg); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
