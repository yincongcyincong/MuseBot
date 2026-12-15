package robot

import (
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
	models []string
	link   string
}

func modelMenuFor(command, provider string) modelMenu {
	textOrPhoto := command == param.TxtModel || command == param.PhotoModel
	switch {
	case provider == param.OpenAi && (textOrPhoto || command == param.RecModel || command == param.TtsModel):
		return modelMenu{link: "https://platform.openai.com/"}
	case provider == param.Ollama && textOrPhoto:
		return modelMenu{link: "https://ollama.com/"}
	default:
		return modelMenu{models: utils.ModelNames(command, provider)}
	}
}

func (r *RobotInfo) changeModel(cmd string) {
	r.handleModelCommand(cmd, r.sendModelList)
}

func (r *RobotInfo) handleModelCommand(cmd string, show func(string, modelMenu)) {
	prompt := r.Robot.getPrompt()
	var update RobotModel
	var provider func(*param.LLMConfig) string
	command := commandName(cmd)
	switch command {
	case param.TxtModel:
		update.TxtModel, provider = prompt, utils.GetTxtType
	case param.PhotoModel:
		update.ImgModel, provider = prompt, utils.GetImgType
	case param.VideoModel:
		update.VideoModel, provider = prompt, utils.GetVideoType
	case param.RecModel:
		update.RecModel, provider = prompt, utils.GetRecType
	case param.TtsModel:
		update.TTSModel, provider = prompt, utils.GetTTSType
	default:
		return
	}
	if prompt != "" {
		r.handleModelUpdate(&update)
		return
	}
	providerName := provider(db.GetCtxUserInfo(r.Ctx).LLMConfigRaw)
	show(cmd, modelMenuFor(command, providerName))
}

func (r *RobotInfo) sendModelList(_ string, menu modelMenu) {
	if menu.link != "" {
		chatID, msgID, _ := r.GetChatIdAndMsgIdAndUserID()
		r.SendMsg(chatID, i18n.GetMessage("mix_mode_choose", map[string]any{"link": menu.link}), msgID, tgbotapi.ModeMarkdown, nil)
		return
	}
	r.sendChoices(menu.models)
}
