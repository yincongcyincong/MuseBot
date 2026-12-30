package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func safeInput() Input {
	return Input{
		AllowedUsers: map[string]bool{"owner": true},
		AdminUsers:   map[string]bool{"owner": true},
		Commands:     []string{"ls", "git"},
		FileRoots:    []string{"/srv/musebot/files"},
		HTTPHost:     "127.0.0.1:36060",
	}
}

func levelOf(findings []Finding, check string) Level {
	worst := OK
	for _, f := range findings {
		if f.Check == check {
			worst = max(worst, f.Level)
		}
	}
	return worst
}

func TestCheckSafeConfigHasNoProblems(t *testing.T) {
	findings := Check(safeInput())
	for _, f := range findings {
		require.Equal(t, OK, f.Level, f.Detail)
	}
	var out bytes.Buffer
	require.Equal(t, 0, Print(&out, findings))
	require.Contains(t, out.String(), "no problems")
}

func TestCheckFlagsRiskyConfigs(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Input)
		check  string
		level  Level
	}{
		{"open bot", func(in *Input) { in.AllowedUsers = nil }, "access", Warn},
		{"open bot with admins", func(in *Input) { in.AllowedUsers = nil }, "admins", Warn},
		{"interpreter needs approval", func(in *Input) { in.Commands = []string{"/bin/bash"} }, "commands", Warn},
		{"interpreter auto approved", func(in *Input) {
			in.Commands = []string{"python3"}
			in.TaskAutoApprove = true
		}, "commands", Fail},
		{"auto approve only", func(in *Input) { in.TaskAutoApprove = true }, "approval", Warn},
		{"root file access", func(in *Input) { in.FileRoots = []string{"/"} }, "files", Warn},
		{"public listener", func(in *Input) { in.HTTPHost = ":36060" }, "network", Warn},
		{"public ipv4 listener", func(in *Input) { in.HTTPHost = "0.0.0.0:36060" }, "network", Warn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := safeInput()
			tc.change(&in)
			require.Equal(t, tc.level, levelOf(Check(in), tc.check))
		})
	}
}

func TestCheckIgnoresInterpretersWithoutAdmins(t *testing.T) {
	for name, admins := range map[string]map[string]bool{
		"none":     {},
		"disabled": {"0": true, "owner": true},
	} {
		t.Run(name, func(t *testing.T) {
			in := safeInput()
			in.AdminUsers = admins
			in.Commands = []string{"bash"}
			in.TaskAutoApprove = true
			require.Equal(t, OK, levelOf(Check(in), "commands"))
		})
	}
}

func TestCheckNetworkAllowsClientCertificates(t *testing.T) {
	in := safeInput()
	in.HTTPHost = ":36060"
	in.HasClientCA = true
	require.Equal(t, OK, levelOf(Check(in), "network"))
}

func TestCheckNetworkNamesPublicEndpoints(t *testing.T) {
	in := safeInput()
	in.HTTPHost = ":36060"
	in.OpenAIAPIKeys = "app:key"
	in.EnableWebhook = true
	var detail string
	for _, f := range Check(in) {
		if f.Check == "network" {
			detail = f.Detail
		}
	}
	require.Contains(t, detail, "/v1/chat/completions")
	require.Contains(t, detail, "/webhook/{token}")
}

func TestCheckSecretFilePermissions(t *testing.T) {
	dir := t.TempDir()
	open := filepath.Join(dir, "open.json")
	private := filepath.Join(dir, "private.json")
	require.NoError(t, os.WriteFile(open, []byte("{}"), 0o644))
	require.NoError(t, os.WriteFile(private, []byte("{}"), 0o600))
	require.NoError(t, os.Chmod(open, 0o644))

	in := safeInput()
	in.SecretFiles = []string{open, private, filepath.Join(dir, "missing.json")}
	var flagged []string
	for _, f := range Check(in) {
		if f.Check == "files" {
			flagged = append(flagged, f.Detail)
		}
	}
	require.Len(t, flagged, 1)
	require.Contains(t, flagged[0], open)
}

func TestCheckLogsWithTelegramToken(t *testing.T) {
	dir := t.TempDir()
	leaky := filepath.Join(dir, "leaky.log")
	clean := filepath.Join(dir, "clean.log")
	token := "bot123456789:" + strings.Repeat("A", 35)
	long := strings.Repeat("x", 200<<10)
	require.NoError(t, os.WriteFile(leaky, []byte("ok\nGET https://api.telegram.org/"+token+"/getMe\n"+long+"\n"+long+token+"\n"), 0o600))
	require.NoError(t, os.WriteFile(clean, []byte("GET https://api.telegram.org/bot***/getMe\n"), 0o600))

	leaks, err := hasTelegramToken(leaky)
	require.NoError(t, err)
	require.Equal(t, 2, leaks)

	in := safeInput()
	in.LogFiles = []string{leaky, clean}
	require.Equal(t, Fail, levelOf(Check(in), "logs"))

	var out bytes.Buffer
	require.Equal(t, 1, Print(&out, Check(in)))
	require.Contains(t, out.String(), "[FAIL] logs")
	require.NotContains(t, out.String(), token)
}
