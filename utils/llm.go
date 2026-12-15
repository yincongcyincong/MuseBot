package utils

import (
	"maps"
	"slices"

	"github.com/devinyf/dashscopego/qwen"
	"github.com/goccy/go-json"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/param"
)

// GetDefaultLLMConfig builds the config assigned to first-time users. An
// empty txtType falls back to the default chain; a non-empty pair (usually
// the last successful conversation, passed by the caller from db) is used
// as-is, because a completed conversation proves the pair is served here.
func GetDefaultLLMConfig(txtType, txtModel string) string {
	if txtType == "" {
		txtType = GetDefaultTxtType()
	}
	if txtModel == "" {
		txtModel = GetTxtModel(txtType)
	}
	llmConf := param.LLMConfig{
		TxtType:    txtType,
		ImgType:    conf.BaseConfInfo.MediaType,
		VideoType:  conf.BaseConfInfo.MediaType,
		TTSType:    conf.AudioConfInfo.TTSType,
		TxtModel:   txtModel,
		ImgModel:   GetImgModel(conf.BaseConfInfo.MediaType),
		VideoModel: GetVideoModel(conf.BaseConfInfo.MediaType),
		TTSModel:   GetTTSModel(conf.AudioConfInfo.TTSType),
	}
	b, _ := json.Marshal(llmConf)
	return string(b)
}

// GetDefaultTxtType returns the first txt type whose token is configured,
// and finally the configured base type.
func GetDefaultTxtType() string {
	if aType := GetAvailTxtType(); len(aType) > 0 {
		return aType[0]
	}
	return conf.BaseConfInfo.Type
}

// GetTxtType returns the txt type stored in the user config. The config is
// written to db with a valid type, so the stored value is trusted instead of
// being re-derived from available tokens on every read.
func GetTxtType(llmConf *param.LLMConfig) string {
	if llmConf == nil || llmConf.TxtType == "" {
		return GetDefaultTxtType()
	}

	return llmConf.TxtType
}

// Text trusts a stored provider. Media requires a currently available one.
func mediaProvider(preferred string, available []string, fallback string) string {
	if slices.Contains(available, preferred) {
		return preferred
	}
	if len(available) > 0 {
		return available[0]
	}
	return fallback
}

func GetImgType(llmConf *param.LLMConfig) string {
	if llmConf == nil {
		return conf.BaseConfInfo.MediaType
	}
	return mediaProvider(llmConf.ImgType, GetAvailImgType(), conf.BaseConfInfo.MediaType)
}

func GetVideoType(llmConf *param.LLMConfig) string {
	if llmConf == nil {
		return conf.BaseConfInfo.MediaType
	}
	return mediaProvider(llmConf.VideoType, GetAvailVideoType(), conf.BaseConfInfo.MediaType)
}

func GetTTSType(llmConf *param.LLMConfig) string {
	if llmConf == nil {
		return conf.AudioConfInfo.TTSType
	}
	return mediaProvider(llmConf.TTSType, GetAvailTTSType(), conf.AudioConfInfo.TTSType)
}

func GetRecType(llmConf *param.LLMConfig) string {
	if llmConf == nil {
		return conf.BaseConfInfo.MediaType
	}
	return mediaProvider(llmConf.RecType, GetAvailRecType(), conf.BaseConfInfo.MediaType)
}

func GetImgModel(t string) string {
	switch t {
	case param.Gemini:
		return conf.PhotoConfInfo.GeminiImageModel
	case param.OpenAi, param.ChatAnyWhere:
		return conf.PhotoConfInfo.OpenAIImageModel
	case param.Aliyun:
		return conf.PhotoConfInfo.AliyunImageModel
	case param.Vol:
		return conf.PhotoConfInfo.VolImageModel
	}

	return ""
}

func GetVideoModel(t string) string {
	switch t {
	case param.Gemini:
		return conf.VideoConfInfo.GeminiVideoModel
	case param.Aliyun:
		return conf.VideoConfInfo.AliyunVideoModel
	case param.Vol:
		return conf.VideoConfInfo.VolVideoModel
	}

	return ""
}

func GetTTSModel(t string) string {
	switch t {
	case param.Gemini:
		return conf.AudioConfInfo.GeminiAudioModel
	case param.Aliyun:
		return conf.AudioConfInfo.AliyunAudioModel
	case param.Vol:
		return conf.AudioConfInfo.VolAudioTTSCluster
	case param.OpenAi:
		return conf.AudioConfInfo.OpenAIAudioModel
	}

	return ""
}

func GetTxtModel(t string) string {
	if conf.BaseConfInfo.DefaultModel != "" {
		return conf.BaseConfInfo.DefaultModel
	}

	if set, ok := modelCatalog[param.TxtModel][t]; ok {
		return set.fallback
	}
	switch t {
	case param.OpenAi:
		return param.ModelGPT52
	case param.Ollama:
		return "deepseek-r1"
	case param.ChatAnyWhere:
		return param.ModelGPT6Luna
	}

	return param.ModelDeepseekFlash
}

// Order is also the fallback priority when the user's choice is unavailable.
func GetAvailTxtType() []string {
	return availableProviders(param.TxtType, param.DeepSeek, param.Gemini, param.OpenAi, param.Aliyun, param.Vol, param.ChatAnyWhere, param.Ollama)
}

func GetAvailImgType() []string {
	return availableProviders(param.PhotoType, param.Gemini, param.OpenAi, param.Aliyun, param.Vol, param.ChatAnyWhere)
}

func GetAvailVideoType() []string {
	return availableProviders(param.VideoType, param.Gemini, param.Aliyun, param.Vol)
}

func GetAvailTTSType() []string {
	return availableProviders(param.TtsType, param.Gemini, param.Aliyun, param.Vol, param.OpenAi)
}

func GetAvailRecType() []string {
	return availableProviders(param.RecType, param.Gemini, param.OpenAi, param.Aliyun, param.Vol)
}

func availableProviders(kind string, order ...string) []string {
	base := conf.BaseConfInfo
	available := make([]string, 0, len(order))
	for _, provider := range order {
		var enabled bool
		switch provider {
		case param.DeepSeek:
			enabled = base.DeepseekToken != ""
		case param.Gemini:
			enabled = base.GeminiToken != ""
		case param.OpenAi:
			enabled = base.OpenAIToken != ""
		case param.Aliyun:
			enabled = base.AliyunToken != ""
		case param.ChatAnyWhere:
			enabled = base.ChatAnyWhereToken != ""
		case param.Ollama:
			enabled = base.Type == param.Ollama
		case param.Vol:
			if kind == param.TtsType || kind == param.RecType {
				audio := conf.AudioConfInfo
				enabled = audio.VolAudioAppID != "" && audio.VolAudioToken != ""
			} else {
				enabled = base.VolToken != ""
			}
		}
		if enabled {
			available = append(available, provider)
		}
	}
	return available
}

type modelSet struct {
	models   map[string]bool
	fallback string
}

// Only providers with a fixed model list belong here. Relay names are open-ended.
var modelCatalog = map[string]map[string]modelSet{
	param.TxtModel: {
		param.DeepSeek: {param.DeepseekModels, param.ModelDeepseekFlash},
		param.Gemini:   {param.GeminiModels, param.ModelGemini38Flash},
		param.Vol:      {param.VolModels, param.DoubaoSeed20Lite},
		param.Aliyun:   {param.AliyunModel, qwen.QwenMax},
	},
	param.PhotoModel: {
		param.Gemini: {param.GeminiImageModels, param.GeminiImage31Flash},
		param.Aliyun: {param.AliyunImageModels, param.QwenImagePlus},
		param.Vol:    {param.VolImageModels, param.DoubaoSeed20Lite},
	},
	param.VideoModel: {
		param.Gemini: {param.GeminiVideoModels, param.GeminiVideoOmni12Flash},
		param.Aliyun: {param.AliyunVideoModels, param.Wan2_5T2VPreview},
		param.Vol:    {param.VolVideoModels, param.DoubaoSeedance20Mini},
	},
	param.RecModel: {
		param.Gemini: {param.GeminiRecModels, param.ModelGemini35FlashLite},
		param.Aliyun: {param.AliyunRecModels, param.QwenVlMax},
		param.Vol:    {param.VolRecModels, param.DoubaoSeed20Lite},
	},
	param.TtsModel: {
		param.Gemini: {param.GeminiTTSModels, param.Gemini38FlashTTS},
		param.Vol:    {param.VolTTSModels, param.VolTTS},
		param.Aliyun: {param.AliyunTTSModels, param.Qwen3TTSFlash},
	},
}

// ModelNames returns the menu choices without exposing the shared map.
func ModelNames(command, provider string) []string {
	return slices.Collect(maps.Keys(modelCatalog[command][provider].models))
}

func resolveModel(command, provider, model string) string {
	set, ok := modelCatalog[command][provider]
	if !ok {
		if command == param.VideoModel {
			return ""
		}
		return model
	}
	if set.models[model] {
		return model
	}
	return set.fallback
}

func GetUsingImgModel(provider, model string) string {
	if provider == param.OpenAi || provider == param.ChatAnyWhere {
		if replacement, ok := param.DeprecatedOpenAIImageModels[model]; ok {
			return replacement
		}
		if model == "" {
			return conf.PhotoConfInfo.OpenAIImageModel
		}
	}
	return resolveModel(param.PhotoModel, provider, model)
}

func GetUsingVideoModel(provider, model string) string {
	return resolveModel(param.VideoModel, provider, model)
}

func GetUsingRecModel(provider, model string) string {
	return resolveModel(param.RecModel, provider, model)
}

func GetUsingTxtModel(provider, model string) string {
	if provider == param.OpenAi || provider == param.ChatAnyWhere {
		if replacement, ok := param.DeprecatedOpenAITxtModels[model]; ok {
			return replacement
		}
	}
	return resolveModel(param.TxtModel, provider, model)
}

func GetUsingTTSModel(provider, model string) string {
	if provider == param.OpenAi {
		if replacement, ok := param.DeprecatedOpenAITTSModels[model]; ok {
			return replacement
		}
	}
	return resolveModel(param.TtsModel, provider, model)
}
