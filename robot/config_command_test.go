package robot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/param"
)

func TestConversationCommandAllowed(t *testing.T) {
	oldAllowedCommands := conf.ToolsConfInfo.AllowedCommands
	defer func() {
		conf.ToolsConfInfo.AllowedCommands = oldAllowedCommands
		conf.RuntimeBoundaryFileOverride = filepath.Join(t.TempDir(), "boundary.json")
		conf.ResetRuntimeBoundaryForTest()
	}()
	conf.RuntimeBoundaryFileOverride = filepath.Join(t.TempDir(), "boundary.json")
	conf.ResetRuntimeBoundaryForTest()

	conf.ToolsConfInfo.AllowedCommands = "git,/usr/bin/printf"
	if !conf.IsCommandAllowed("/usr/local/bin/git") {
		t.Error("expected basename allowlist entry to match")
	}
	if !conf.IsCommandAllowed("/usr/bin/printf") {
		t.Error("expected absolute allowlist entry to match")
	}
	if conf.IsCommandAllowed("/bin/sh") {
		t.Error("expected non-allowlisted command to be rejected")
	}

	conf.AddAllowedCommand("ls")
	if !conf.IsCommandAllowed("/bin/ls") {
		t.Error("expected runtime-approved command to match")
	}
}

func TestSecureConversationFilePathRejectsEscapeAndSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	oldFileRoot := conf.ToolsConfInfo.FileRootPath
	defer func() {
		conf.ToolsConfInfo.FileRootPath = oldFileRoot
	}()
	conf.ToolsConfInfo.FileRootPath = &root

	if _, err := secureConversationFilePath("../outside.txt", false); err == nil {
		t.Fatal("expected parent traversal to be rejected")
	}
	if _, err := secureConversationFilePath("link", true); err == nil {
		t.Fatal("expected symlink escape to be rejected")
	}
}

func TestRuntimeImmutableSystemBoundaryConfig(t *testing.T) {
	for _, key := range []string{"allowed_commands", "mcp_conf_path", "file_root_path"} {
		action := &param.ConversationConfigAction{
			ConfigType: "tools",
			Operation:  "set",
			Key:        key,
			Value:      []byte(`"/tmp/other"`),
		}
		robotInfo := new(RobotInfo)
		_, err := robotInfo.executeConfigAction(action, func(string, string, string) (bool, error) { return true, nil })
		if err == nil || !strings.Contains(err.Error(), "cannot be changed at runtime") {
			t.Fatalf("%s: expected runtime change to be rejected, got %v", key, err)
		}
	}
}

type coerceTestConfig struct {
	Switch  bool    `json:"switch"`
	Count   int     `json:"count"`
	Ratio   float64 `json:"ratio"`
	Caption string  `json:"caption"`
}

func TestSetConversationConfigFieldCoercesScalarStrings(t *testing.T) {
	cfg := &coerceTestConfig{}

	if err := setConversationConfigField(cfg, "switch", json.RawMessage(`"false"`)); err != nil {
		t.Fatalf("quoted bool: %v", err)
	}
	if cfg.Switch {
		t.Error("switch should be false")
	}
	if err := setConversationConfigField(cfg, "count", json.RawMessage(`"10"`)); err != nil {
		t.Fatalf("quoted int: %v", err)
	}
	if cfg.Count != 10 {
		t.Errorf("count = %d, want 10", cfg.Count)
	}
	if err := setConversationConfigField(cfg, "ratio", json.RawMessage(`"1.5"`)); err != nil {
		t.Fatalf("quoted float: %v", err)
	}
	if cfg.Ratio != 1.5 {
		t.Errorf("ratio = %v, want 1.5", cfg.Ratio)
	}

	if err := setConversationConfigField(cfg, "caption", json.RawMessage(`5`)); err != nil {
		t.Fatalf("unquoted string: %v", err)
	}
	if cfg.Caption != "5" {
		t.Errorf("caption = %q, want \"5\"", cfg.Caption)
	}

	if err := setConversationConfigField(cfg, "switch", json.RawMessage(`true`)); err != nil {
		t.Fatalf("plain bool: %v", err)
	}
	if !cfg.Switch {
		t.Error("switch should be true")
	}

	if err := setConversationConfigField(cfg, "switch", json.RawMessage(`"maybe"`)); err == nil {
		t.Error("expected error for non-boolean string")
	}
}
