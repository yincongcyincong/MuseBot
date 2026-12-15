package robot

import (
	"maps"
	"slices"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

// Telegram always offers buttons. Other channels can set the provider directly.
func (r *RobotInfo) handleProviderCommand(cmd, prompt string, show func([]string)) {
	var update RobotModel
	var available func() []string
	switch commandName(cmd) {
	case param.TxtType:
		update.TxtType, available = prompt, utils.GetAvailTxtType
	case param.PhotoType:
		update.ImgType, available = prompt, utils.GetAvailImgType
	case param.VideoType:
		update.VideoType, available = prompt, utils.GetAvailVideoType
	case param.RecType:
		update.RecType, available = prompt, utils.GetAvailRecType
	case param.TtsType:
		update.TTSType, available = prompt, utils.GetAvailTTSType
	default:
		return
	}
	if prompt != "" {
		r.handleModelUpdate(&update)
		return
	}
	show(available())
}

func (r *RobotInfo) changeType(cmd string) {
	r.handleProviderCommand(cmd, r.Robot.getPrompt(), r.sendChoices)
}

func (r *RobotInfo) sendChoices(names []string) {
	chatID, msgID, _ := r.GetChatIdAndMsgIdAndUserID()
	var content strings.Builder
	for _, name := range names {
		content.WriteString(name)
		content.WriteString("\n\n")
	}
	r.SendMsg(chatID, content.String(), msgID, "", nil)
}

type modelMenu struct {
	models map[string]bool
	link   string
}

func (m modelMenu) names() []string { return slices.Collect(maps.Keys(m.models)) }

var (
	openAIMenu = modelMenu{link: "https://platform.openai.com/"}
	ollamaMenu = modelMenu{link: "https://ollama.com/"}
)

func (r *RobotInfo) changeModel(cmd string) {
	r.handleModelCommand(cmd, r.sendModelList)
}

func (r *RobotInfo) handleModelCommand(cmd string, show func(string, modelMenu)) {
	prompt := r.Robot.getPrompt()
	var update RobotModel
	var provider func(*param.LLMConfig) string
	var menus map[string]modelMenu
	switch commandName(cmd) {
	case param.TxtModel:
		update.TxtModel = prompt
		provider = utils.GetTxtType
		menus = map[string]modelMenu{
			param.DeepSeek: {models: param.DeepseekModels},
			param.Gemini:   {models: param.GeminiModels},
			param.Aliyun:   {models: param.AliyunModel},
			param.Vol:      {models: param.VolModels},
			param.OpenAi:   openAIMenu,
			param.Ollama:   ollamaMenu,
		}
	case param.PhotoModel:
		update.ImgModel = prompt
		provider = utils.GetImgType
		menus = map[string]modelMenu{
			param.Gemini: {models: param.GeminiImageModels},
			param.Aliyun: {models: param.AliyunImageModels},
			param.Vol:    {models: param.VolImageModels},
			param.OpenAi: openAIMenu,
			param.Ollama: ollamaMenu,
		}
	case param.VideoModel:
		update.VideoModel = prompt
		provider = utils.GetVideoType
		menus = map[string]modelMenu{
			param.Gemini: {models: param.GeminiVideoModels},
			param.Aliyun: {models: param.AliyunVideoModels},
			param.Vol:    {models: param.VolVideoModels},
		}
	case param.RecModel:
		update.RecModel = prompt
		provider = utils.GetRecType
		menus = map[string]modelMenu{
			param.Gemini: {models: param.GeminiRecModels},
			param.Aliyun: {models: param.AliyunRecModels},
			param.Vol:    {models: param.VolRecModels},
			param.OpenAi: openAIMenu,
		}
	case param.TtsModel:
		update.TTSModel = prompt
		provider = utils.GetTTSType
		menus = map[string]modelMenu{
			param.Gemini: {models: param.GeminiTTSModels},
			param.Aliyun: {models: param.AliyunTTSModels},
			param.Vol:    {models: param.VolTTSModels},
			param.OpenAi: openAIMenu,
		}
	default:
		return
	}
	if prompt != "" {
		r.handleModelUpdate(&update)
		return
	}
	show(cmd, menus[provider(db.GetCtxUserInfo(r.Ctx).LLMConfigRaw)])
}

func (r *RobotInfo) sendModelList(_ string, menu modelMenu) {
	if menu.link != "" {
		chatID, msgID, _ := r.GetChatIdAndMsgIdAndUserID()
		r.SendMsg(chatID, i18n.GetMessage("mix_mode_choose", map[string]any{"link": menu.link}), msgID, tgbotapi.ModeMarkdown, nil)
		return
	}
	r.sendChoices(menu.names())
}
