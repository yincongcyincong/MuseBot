package robot

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"text/template"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/db"
)

func TestStateTemplateShowsInputAndOutputTokens(t *testing.T) {
	data := stateTemplateData(
		db.TokenUsage{Total: 30, Prompt: 20, Completion: 10},
		db.TokenUsage{Total: 9, Prompt: 6, Completion: 3},
		db.TokenUsage{Total: 18, Prompt: 12, Completion: 6},
		db.TokenUsage{Total: 27, Prompt: 18, Completion: 9},
	)
	for lang, want := range map[string][]string{
		"en": {"Total tokens: 30 (input 20 / output 10)", "Today: 9 (input 6 / output 3)", "Last 7 days: 18 (input 12 / output 6)", "Last 30 days: 27 (input 18 / output 9)"},
		"zh": {"总 Token：30（输入 20 / 输出 10）", "今天：9（输入 6 / 输出 3）", "近 7 天：18（输入 12 / 输出 6）", "近 30 天：27（输入 18 / 输出 9）"},
		"ru": {"Всего токенов: 30 (ввод 20 / вывод 10)", "Сегодня: 9 (ввод 6 / вывод 3)", "За 7 дней: 18 (ввод 12 / вывод 6)", "За 30 дней: 27 (ввод 18 / вывод 9)"},
	} {
		raw, err := os.ReadFile("../conf/i18n/i18n." + lang + ".json")
		require.NoError(t, err)
		var messages map[string]any
		require.NoError(t, json.Unmarshal(raw, &messages))
		text, ok := messages["state_content"].(string)
		require.True(t, ok, lang)

		tmpl, err := template.New(lang).Option("missingkey=error").Parse(text)
		require.NoError(t, err, lang)
		var out strings.Builder
		require.NoError(t, tmpl.Execute(&out, data), lang)
		for _, line := range want {
			require.Contains(t, out.String(), line, lang)
		}
	}
}
