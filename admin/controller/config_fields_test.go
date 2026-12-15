package controller

import (
	"reflect"
	"testing"
)

func TestConfigViewFields(t *testing.T) {
	cfg := struct {
		Bot      string `json:"bot"`
		Untagged string
		Hidden   string          `json:"-"`
		IDs      map[string]bool `json:"admin_user_ids"`
		Group    map[string]bool `json:"allowed_group_ids"`
		Limit    int             `json:"max_tokens"`
		Path     *string         `json:"path"`
	}{"omit", "omit", "omit", map[string]bool{"45": true}, nil, 0, nil}
	want := map[string]any{"admin_user_ids": "45", "allowed_group_ids": "", "max_tokens": "0", "path": "nil"}
	if got := CompareFlagsWithStructTags(cfg); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := CompareFlagsWithStructTags((*struct{})(nil)); got != nil {
		t.Fatalf("nil config returned %v", got)
	}
}
