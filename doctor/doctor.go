package doctor

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yincongcyincong/MuseBot/logger"
)

type Level int

const (
	OK Level = iota
	Warn
	Fail
)

func (l Level) String() string {
	switch l {
	case Fail:
		return "FAIL"
	case Warn:
		return "WARN"
	}
	return "OK"
}

type Finding struct {
	Level  Level
	Check  string
	Detail string
	Fix    string
}

type Input struct {
	AllowedUsers    map[string]bool
	AllowedGroups   map[string]bool
	AdminUsers      map[string]bool
	TaskAutoApprove bool
	Commands        []string
	FileRoots       []string
	HTTPHost        string
	HasClientCA     bool
	OpenAIAPIKeys   string
	EnableWebhook   bool
	SecretFiles     []string
	LogFiles        []string
}

var shellLikeCommands = []string{"bash", "sh", "zsh", "fish", "dash", "ksh", "csh", "tcsh", "env", "sudo", "su", "doas", "xargs", "nohup", "python", "python3", "node", "perl", "ruby", "php", "osascript", "powershell", "pwsh", "cmd"}

func Check(in Input) []Finding {
	var findings []Finding
	add := func(level Level, check, detail, fix string) {
		findings = append(findings, Finding{Level: level, Check: check, Detail: detail, Fix: fix})
	}

	open := len(in.AllowedUsers) == 0 && len(in.AllowedGroups) == 0
	if open {
		add(Warn, "access", "allowed_user_ids and allowed_group_ids are empty, so anyone who can message the bot can use it",
			"set allowed_user_ids (and allowed_group_ids for groups) to the people who should use the bot")
	} else {
		add(OK, "access", "only allowed users or groups can use the bot", "")
	}

	admins := activeIDs(in.AdminUsers)
	if len(admins) == 0 {
		add(OK, "shell", "no admin_user_ids, so the shell and bot_config tools are off for everyone", "")
	} else {
		add(OK, "shell", fmt.Sprintf("only admin_user_ids (%s) can run the shell and bot_config tools", strings.Join(admins, ", ")), "")
		if open {
			add(Warn, "admins", "admins are set but the bot is open to everyone; admin IDs are the only barrier to the shell tool",
				"also set allowed_user_ids so strangers cannot reach the bot at all")
		}
	}

	interpreters := shellLike(in.Commands)
	switch {
	case len(admins) > 0 && in.TaskAutoApprove && len(interpreters) > 0:
		add(Fail, "commands", fmt.Sprintf("task_auto_approve is on and the allowlist has %s, so an admin chat (or a prompt injected through a web page, file or MCP result) can run any command without a prompt",
			strings.Join(interpreters, ", ")),
			"turn off task_auto_approve, or remove these entries from allowed_commands and data/runtime_boundary.json")
	case len(admins) > 0 && len(interpreters) > 0:
		add(Warn, "commands", fmt.Sprintf("the allowlist has %s, which can run any other command", strings.Join(interpreters, ", ")),
			"remove them from allowed_commands and data/runtime_boundary.json unless you approve every call")
	case len(admins) > 0 && in.TaskAutoApprove:
		add(Warn, "approval", "task_auto_approve is on, so allowlisted commands and file writes run without asking", "turn off task_auto_approve")
	default:
		add(OK, "commands", "no shell interpreter is allowlisted without approval", "")
	}

	for _, root := range in.FileRoots {
		if broad := broadRoot(root); broad != "" {
			add(Warn, "files", fmt.Sprintf("file tool root %s is %s", root, broad), "point file_root_path at a dedicated directory such as data/agent_files")
		}
	}

	if exposed(in.HTTPHost) && !in.HasClientCA {
		detail := fmt.Sprintf("http_host %q listens on every interface", in.HTTPHost)
		var public []string
		if in.OpenAIAPIKeys != "" {
			public = append(public, "/v1/chat/completions")
		}
		if in.EnableWebhook {
			public = append(public, "/webhook/{token}")
		}
		if len(public) > 0 {
			verb := " is"
			if len(public) > 1 {
				verb = " are"
			}
			detail += "; " + strings.Join(public, " and ") + verb + " reachable from the network"
		}
		add(Warn, "network", detail, "bind to 127.0.0.1:36060 and put a reverse proxy in front, or configure ca_file for mTLS")
	} else {
		add(OK, "network", "the HTTP server is local only or requires client certificates", "")
	}

	for _, path := range in.SecretFiles {
		if mode, ok := worldReadable(path); ok {
			add(Warn, "files", fmt.Sprintf("%s holds secrets and is readable by other users (%s)", path, mode), "chmod 600 "+path)
		}
	}
	for _, path := range in.LogFiles {
		if leaks, err := hasTelegramToken(path); err == nil && leaks > 0 {
			add(Fail, "logs", fmt.Sprintf("%s contains %d line(s) with a full Telegram bot token, written before log redaction", path, leaks),
				"revoke the token in BotFather, then delete or rotate the log file")
		}
	}
	return findings
}

func Print(w io.Writer, findings []Finding) int {
	worst := OK
	for _, f := range findings {
		fmt.Fprintf(w, "[%s] %s: %s\n", f.Level, f.Check, f.Detail)
		if f.Fix != "" && f.Level != OK {
			fmt.Fprintf(w, "       fix: %s\n", f.Fix)
		}
		worst = max(worst, f.Level)
	}
	switch worst {
	case Fail:
		fmt.Fprintln(w, "\ndoctor found problems that need fixing")
		return 1
	case Warn:
		fmt.Fprintln(w, "\ndoctor found warnings")
	default:
		fmt.Fprintln(w, "\ndoctor found no problems")
	}
	return 0
}

func activeIDs(ids map[string]bool) []string {
	if ids["0"] {
		return nil
	}
	var out []string
	for id, on := range ids {
		if on && id != "" {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func shellLike(commands []string) []string {
	var out []string
	for _, command := range commands {
		name := strings.ToLower(filepath.Base(strings.TrimSpace(command)))
		name = strings.TrimSuffix(name, ".exe")
		if slices.Contains(shellLikeCommands, name) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func broadRoot(root string) string {
	clean := filepath.Clean(root)
	if clean == string(filepath.Separator) {
		return "the filesystem root"
	}
	if home, err := os.UserHomeDir(); err == nil && clean == filepath.Clean(home) {
		return "your home directory"
	}
	return ""
}

func exposed(host string) bool {
	if host == "" {
		return true
	}
	name, _, err := net.SplitHostPort(host)
	if err != nil {
		name = host
	}
	if name == "" || name == "0.0.0.0" || name == "::" {
		return true
	}
	if strings.EqualFold(name, "localhost") {
		return false
	}
	ip := net.ParseIP(name)
	return ip == nil || !ip.IsLoopback()
}

func worldReadable(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	mode := info.Mode().Perm()
	return mode.String(), mode&0o004 != 0
}

func LogFindings(findings []Finding) {
	for _, f := range findings {
		switch f.Level {
		case Fail:
			logger.Error("doctor: "+f.Detail, "check", f.Check, "fix", f.Fix)
		case Warn:
			logger.Warn("doctor: "+f.Detail, "check", f.Check, "fix", f.Fix)
		}
	}
}
