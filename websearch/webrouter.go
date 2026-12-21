package websearch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const webRouterStderrMaxBytes = 64 * 1024

// webRouterEnvironment lists the variables the webrouter command keeps from
// MuseBot's environment. Everything else, including LLM and search API keys,
// is left out, so WebRouter runs on its keyless backends only.
var webRouterEnvironment = []string{
	"PATH", "HOME", "USERPROFILE", "TMPDIR", "TEMP", "TMP",
	"LANG", "LC_ALL", "SYSTEMROOT", "APPDATA", "LOCALAPPDATA", "XDG_CACHE_HOME",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
	"SSL_CERT_FILE", "SSL_CERT_DIR", "UV_CACHE_DIR",
}

// runWebRouter relies on the caller's deadline. Give the CLI five seconds
// less so it can report a backend error before the process is cancelled.
func runWebRouter(ctx context.Context, method, input string, limit int, options ...string) ([]byte, error) {
	command := strings.Fields(os.Getenv("WEBROUTER_COMMAND"))
	if len(command) == 0 {
		command = []string{"webrouter"}
	}
	args := append(command[1:], method)
	args = append(args, options...)
	// Keep inputs starting with a dash out of the option parser.
	args = append(args, "--timeout", strconv.Itoa(int((timeout-5*time.Second)/time.Second)), "--", input)
	cmd := exec.CommandContext(ctx, command[0], args...)
	cmd.Env = webRouterCommandEnvironment()
	stdout := &cappedBuffer{limit: limit}
	stderr := &cappedBuffer{limit: webRouterStderrMaxBytes}
	cmd.Stdout, cmd.Stderr = stdout, stderr

	runErr := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("WebRouter %s stopped: %w", method, ctxErr)
	}
	if runErr != nil {
		return nil, webRouterError(method, runErr, stderr.Bytes())
	}
	if stdout.overflow {
		return nil, fmt.Errorf("WebRouter %s response exceeds %d bytes", method, limit)
	}
	return stdout.Bytes(), nil
}

func webRouterCommandEnvironment() []string {
	environment := make([]string, 0, len(webRouterEnvironment))
	for _, name := range webRouterEnvironment {
		if value, ok := os.LookupEnv(name); ok {
			environment = append(environment, name+"="+value)
		}
	}
	return environment
}

// webRouterError reads the JSON error the command prints on stderr and names
// its exit status: 2 refused before sending, 3 not set up on this machine.
func webRouterError(method string, runErr error, stderr []byte) error {
	if errors.Is(runErr, exec.ErrNotFound) {
		return fmt.Errorf("WebRouter %s: command not found; install it with `pip install webrouter` or set WEBROUTER_COMMAND", method)
	}
	var body struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	// The error object is the last line; warnings may come before it.
	lines := bytes.Split(bytes.TrimSpace(stderr), []byte("\n"))
	for i := len(lines) - 1; i >= 0 && body.Error.Message == ""; i-- {
		_ = json.Unmarshal(bytes.TrimSpace(lines[i]), &body)
	}
	message := body.Error.Message
	if message == "" {
		message = runErr.Error()
	} else if body.Error.Type != "" {
		message = body.Error.Type + ": " + message
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		switch exitErr.ExitCode() {
		case 2:
			return fmt.Errorf("WebRouter %s was refused: %s", method, message)
		case 3:
			return fmt.Errorf("WebRouter is not set up for %s: %s", method, message)
		}
	}
	return fmt.Errorf("WebRouter %s failed: %s", method, message)
}

// cappedBuffer keeps the first limit bytes and drops the rest, so a large
// output cannot grow memory and the command is never blocked on a full pipe.
// The buffer is a field, not embedded, so io.Copy cannot bypass Write.
type cappedBuffer struct {
	buffer   bytes.Buffer
	limit    int
	overflow bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - b.buffer.Len(); room < len(p) {
		b.overflow = true
		if room > 0 {
			b.buffer.Write(p[:room])
		}
		return len(p), nil
	}
	return b.buffer.Write(p)
}

func (b *cappedBuffer) Bytes() []byte {
	return b.buffer.Bytes()
}
