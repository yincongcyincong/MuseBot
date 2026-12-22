package i18n

import (
	"encoding/json"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	botUtils "github.com/yincongcyincong/MuseBot/utils"
	"golang.org/x/text/language"
)

var (
	ruLocalizer *i18n.Localizer
	enLocalizer *i18n.Localizer
	zhLocalizer *i18n.Localizer
)

const (
	ru = "ru"
	en = "en"
	zh = "zh"
)

func InitI18n() {
	bundle := i18n.NewBundle(language.English)

	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	if _, err := bundle.LoadMessageFile(botUtils.GetAbsPath("conf/i18n/i18n.ru.json")); err != nil {
		logger.Error("Failed to load Russian translation file", "err", err)
	}
	if _, err := bundle.LoadMessageFile(botUtils.GetAbsPath("conf/i18n/i18n.en.json")); err != nil {
		logger.Error("Failed to load English translation file", "err", err)
	}
	if _, err := bundle.LoadMessageFile(botUtils.GetAbsPath("conf/i18n/i18n.zh.json")); err != nil {
		logger.Error("Failed to load Chinese translation file", "err", err)
	}

	ruLocalizer = i18n.NewLocalizer(bundle, ru)
	enLocalizer = i18n.NewLocalizer(bundle, en)
	zhLocalizer = i18n.NewLocalizer(bundle, zh)
}

func GetMessage(messageID string, templateData map[string]interface{}) string {
	var localizer *i18n.Localizer
	switch conf.BaseConfInfo.Lang {
	case ru:
		localizer = ruLocalizer
	case zh:
		localizer = zhLocalizer
	default:
		localizer = enLocalizer
	}

	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: templateData,
	})
	if err != nil {
		logger.Warn("Failed to localize message", "tag", conf.BaseConfInfo.Lang, "messageID", messageID, "err", err)
		return ""
	}
	return msg
}
