package logger

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/rs/zerolog"
)

var telegramTokenPattern = regexp.MustCompile(`bot[0-9]{5,}:[A-Za-z0-9_-]{20,}`)

var redactedTelegramToken = []byte("bot<redacted>")

func RedactTelegramToken(s string) string {
	return telegramTokenPattern.ReplaceAllString(s, string(redactedTelegramToken))
}

type redactWriter struct {
	out zerolog.LevelWriter
}

func (w redactWriter) Write(p []byte) (int, error) {
	return w.WriteLevel(zerolog.NoLevel, p)
}

func (w redactWriter) WriteLevel(level zerolog.Level, p []byte) (int, error) {
	if !bytes.Contains(p, []byte("bot")) || !telegramTokenPattern.Match(p) {
		return w.out.WriteLevel(level, p)
	}
	if _, err := w.out.WriteLevel(level, telegramTokenPattern.ReplaceAll(p, redactedTelegramToken)); err != nil {
		return 0, err
	}
	return len(p), nil
}

func Secret(value string) string {
	if value == "" {
		return ""
	}
	return "<redacted>"
}

var dsnPasswordPattern = regexp.MustCompile(`^([^:@/]*):[^@]*@`)

func RedactDSN(dsn string) string {
	if u, err := url.Parse(dsn); err == nil && u.Scheme != "" && u.User != nil {
		return u.Redacted()
	}
	return dsnPasswordPattern.ReplaceAllString(dsn, "$1:xxxxx@")
}

type TelegramLogger struct{}

func (TelegramLogger) Println(v ...interface{}) {
	Logger.logger.Warn().Msg("telegram: " + RedactTelegramToken(strings.TrimSuffix(fmt.Sprintln(v...), "\n")))
}

func (TelegramLogger) Printf(format string, v ...interface{}) {
	Logger.logger.Debug().Msg("telegram: " + RedactTelegramToken(strings.TrimSuffix(fmt.Sprintf(format, v...), "\n")))
}
