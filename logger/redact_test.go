package logger

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

const fixtureTelegramToken = "123456789:AAFixtureTokenValueForRedactionTest"

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	orig := Logger.logger
	t.Cleanup(func() { Logger.logger = orig })
	Logger.logger = zerolog.New(redactWriter{zerolog.MultiLevelWriter(&buf)})
	return &buf
}

func TestLogsRedactTelegramToken(t *testing.T) {
	buf := captureLogs(t)
	Error("request failed", "err", `Post "https://api.telegram.org/bot`+fixtureTelegramToken+`/getUpdates": unexpected EOF`)
	Info("download", "url", "https://api.telegram.org/file/bot"+fixtureTelegramToken+"/photos/a.jpg")

	out := buf.String()
	if strings.Contains(out, fixtureTelegramToken) || strings.Contains(out, "AAFixture") {
		t.Fatalf("token leaked: %s", out)
	}
	if strings.Count(out, "bot<redacted>") != 2 || !strings.Contains(out, "/getUpdates") || !strings.Contains(out, "/photos/a.jpg") {
		t.Fatalf("redaction removed surrounding context: %s", out)
	}
}

func TestTelegramLogger(t *testing.T) {
	buf := captureLogs(t)
	TelegramLogger{}.Println(`Post "https://api.telegram.org/bot` + fixtureTelegramToken + `/getUpdates": unexpected EOF`)
	out := buf.String()
	if strings.Contains(out, fixtureTelegramToken) || !strings.Contains(out, `"level":"warn"`) || !strings.Contains(out, "telegram: Post") {
		t.Fatalf("Println not redacted at warn: %s", out)
	}

	buf.Reset()
	TelegramLogger{}.Printf("Endpoint: %s, params: %v\n", "getUpdates", map[string]string{"offset": "1"})
	if buf.Len() != 0 {
		t.Fatalf("SDK request dumps should stay at debug level: %s", buf.String())
	}
}

func TestSecretAndDSN(t *testing.T) {
	if Secret("") != "" || Secret("sk-live") != "<redacted>" {
		t.Fatal("Secret should hide set values and keep empty ones visible")
	}
	for dsn, want := range map[string]string{
		"root:pa:ss@tcp(127.0.0.1:3306)/muse?charset=utf8mb4": "root:xxxxx@tcp(127.0.0.1:3306)/muse?charset=utf8mb4",
		"http://user:secret@127.0.0.1:7890":                   "http://user:xxxxx@127.0.0.1:7890",
		"./data/muse_bot.db":                                  "./data/muse_bot.db",
		"http://127.0.0.1:7890":                               "http://127.0.0.1:7890",
		"":                                                    "",
	} {
		if got := RedactDSN(dsn); got != want {
			t.Errorf("RedactDSN(%q) = %q, want %q", dsn, got, want)
		}
	}
}
