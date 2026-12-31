package param

import (
	"github.com/cohesion-org/deepseek-go"
	"github.com/devinyf/dashscopego/qwen"
)

const (
	DeepSeek     = "deepseek"
	Ollama       = "ollama"
	ChatAnyWhere = "chatanywhere"

	Vol    = "vol"
	Aliyun = "aliyun"

	Gemini                        = "gemini"
	ModelGemini4Carbon     string = "gemini-4-carbon"
	ModelGemini4Argon      string = "gemini-4-argon"
	ModelGemini38Flash     string = "gemini-3.8-flash"
	ModelGemini36Flash     string = "gemini-3.6-flash"
	ModelGemini35FlashLite string = "gemini-3.5-flash-lite"
	ModelGemini31Pro       string = "gemini-3.1-pro-preview"
	ModelGemini30Flash     string = "gemini-3-flash-preview"
	ModelGemini25Pro       string = "gemini-2.5-pro"
	ModelGemini25Flash     string = "gemini-2.5-flash"

	ModelGeminiEmbedding001 string = "gemini-embedding-001"

	OpenAi = "openai"

	LLAVA = "llava:latest"

	DiscordNewMode = "new"

	ImageTokenUsage = 3000
	AudioTokenUsage = 500
	VideoTokenUsage = 5000
)

const (
	DoubaoSeed20Lite  = "doubao-seed-2-0-lite-260428"
	DoubaoSeed20Mini  = "doubao-seed-2-0-mini-260428"
	DoubaoSeed21Lite  = "doubao-seed-2-1-lite-260915"
	DeepseekV41Flash  = "deepseek-v4-1-flash-260910"
	DeepseekV4FlashGA = "deepseek-v4-flash-ga-260731"

	DoubaoSeedance20     = "doubao-seedance-2-0-260128"
	DoubaoSeedance20Fast = "doubao-seedance-2-0-fast-260128"
	DoubaoSeedance20Mini = "doubao-seedance-2-0-mini-260615"

	ModelDeepSeekR1 = "deepseek-r1"

	ModelDeepseekV3         = "deepseek-v3.1"
	ModelDeepSeekR1Qwen32bQ = "deepseek-r1-distill-qwen-32b"
	ModelDeepSeekR1Qwen7bQ  = "deepseek-r1-distill-qwen-7b"

	ModelDeepseekFlash = "deepseek-flash"
	ModelDeepseekV4Pro = "deepseek-v4-pro"

	AllRecordType      = -1
	TextRecordType     = 0
	ImageRecordType    = 1
	VideoRecordType    = 2
	WEBRecordType      = 3
	TalkRecordType     = 4
	SummaryRecordType  = 5
	DocumentRecordType = 6

	DefaultContextToken = 128000

	GeminiNanoBanana21     = "gemini-nano-banana-2.1"
	GeminiImage31Flash     = "gemini-3.1-flash-image"
	GeminiImage31FlashLite = "gemini-3.1-flash-lite-image"
	GeminiImage3Pro        = "gemini-3-pro-image"

	GeminiVideoOmni12Flash = "gemini-omni-1.2-flash"

	ModelGPT52    = "gpt-5.2"
	ModelGPT52Pro = "gpt-5.2-pro"
	ModelGPT51    = "gpt-5.1"
	ModelGPT5Mini = "gpt-5-mini"
	ModelGPT5Nano = "gpt-5-nano"
	ModelGPT6Luna = "gpt-6-luna"

	ModelImageGPT26Sunburst = "gpt-image-2.6-sunburst"
	ModelImageGPT26Flare    = "gpt-image-2.6-flare"

	ModelGPTRealtime21Mini = "gpt-realtime-2.1-mini"
	ModelGPTTranscribe     = "gpt-transcribe"

	QwenImagePlus   = "qwen-image-plus"
	QwenImageEdit   = "qwen-image-edit"
	QwenVlMaxLatest = "qwen-vl-max-latest"
	QwenVlMax       = "qwen-vl-max"
	QVQMax          = "qvq-max"
	QVQMaxLatest    = "qvq-max-latest"

	QwenAudioTurbo = "qwen-audio-turbo-latest"

	Wan2_5T2VPreview = "wan2.5-t2v-preview"

	VolTTS = "volcano_tts"
	VolIcl = "volcano_icl"

	Qwen3TTSFlash = "qwen3-tts-flash"

	Gemini38FlashTTS     = "gemini-3.8-flash-tts"
	Gemini38FlashLiteTTS = "gemini-3.8-flash-lite-tts"

	ComWechat  = "com_wechat"
	Ding       = "ding"
	Discord    = "discord"
	Lark       = "lark"
	PersonalQQ = "personal_qq"
	QQ         = "qq"
	Slack      = "slack"
	Telegram   = "telegram"
	Wechat     = "wechat"

	State      = "state"
	Clear      = "clear"
	Retry      = "retry"
	Stop       = "stop"
	Chat       = "chat"
	Photo      = "photo"
	EditPhoto  = "edit_photo"
	Video      = "video"
	Help       = "help"
	Task       = "task"
	Approve    = "y"
	Deny       = "n"
	Mcp        = "mcp"
	Mode       = "mode"
	TxtType    = "txt_type"
	TxtModel   = "txt_model"
	PhotoType  = "photo_type"
	PhotoModel = "photo_model"
	VideoType  = "video_type"
	VideoModel = "video_model"
	RecType    = "rec_type"
	RecModel   = "rec_model"
	TtsType    = "tts_type"
	TtsModel   = "tts_model"
	CronList   = "cron_list"
	CronDel    = "cron_del"
	CronClear  = "cron_clear"
)

var (
	DeepseekLocalModels = map[string]bool{
		LLAVA:                         true,
		deepseek.AzureDeepSeekR1:      true,
		deepseek.OpenRouterDeepSeekR1: true,
		deepseek.OpenRouterDeepSeekR1DistillLlama70B: true,
		deepseek.OpenRouterDeepSeekR1DistillLlama8B:  true,
		deepseek.OpenRouterDeepSeekR1DistillQwen14B:  true,
		deepseek.OpenRouterDeepSeekR1DistillQwen1_5B: true,
		deepseek.OpenRouterDeepSeekR1DistillQwen32B:  true,
	}

	GeminiModels = map[string]bool{
		ModelGemini4Carbon:     true,
		ModelGemini4Argon:      true,
		ModelGemini38Flash:     true,
		ModelGemini36Flash:     true,
		ModelGemini35FlashLite: true,
		ModelGemini31Pro:       true,
		ModelGemini30Flash:     true,
		ModelGemini25Pro:       true,
		ModelGemini25Flash:     true,
	}

	GeminiRecModels = map[string]bool{
		ModelGemini4Carbon:     true,
		ModelGemini4Argon:      true,
		ModelGemini38Flash:     true,
		ModelGemini36Flash:     true,
		ModelGemini35FlashLite: true,
		ModelGemini25Pro:       true,
		ModelGemini25Flash:     true,
	}

	GeminiTTSModels = map[string]bool{
		Gemini38FlashTTS:     true,
		Gemini38FlashLiteTTS: true,
	}

	VolImageModels = map[string]bool{
		DoubaoSeed20Lite: true,
	}

	VolVideoModels = map[string]bool{
		DoubaoSeedance20Mini: true,
		DoubaoSeedance20:     true,
		DoubaoSeedance20Fast: true,
	}

	VolRecModels = map[string]bool{
		DoubaoSeed20Lite: true,
	}

	VolTTSModels = map[string]bool{
		VolTTS: true,
		VolIcl: true,
	}

	AliyunImageModels = map[string]bool{
		QwenImagePlus: true,
		QwenImageEdit: true,
	}

	AliyunVideoModels = map[string]bool{
		Wan2_5T2VPreview: true,
	}

	AliyunRecModels = map[string]bool{
		QwenVlMax:       true,
		QwenAudioTurbo:  true,
		QwenVlMaxLatest: true,
		QVQMax:          true,
		QVQMaxLatest:    true,
	}

	AliyunTTSModels = map[string]bool{
		Qwen3TTSFlash: true,
	}

	DeprecatedOpenAIImageModels = map[string]string{
		"gpt-image-1":   ModelImageGPT26Sunburst,
		"gpt-image-1.5": ModelImageGPT26Sunburst,
	}

	DeprecatedOpenAITTSModels = map[string]string{
		"tts-1":           ModelGPTRealtime21Mini,
		"tts-1-hd":        ModelGPTRealtime21Mini,
		"gpt-4o-mini-tts": ModelGPTRealtime21Mini,
	}

	DeprecatedOpenAITxtModels = map[string]string{
		"gpt-4o-mini":       ModelGPT6Luna,
		"gpt-4o":            ModelGPT6Luna,
		"chatgpt-4o-latest": ModelGPT6Luna,
	}
	GeminiVideoModels = map[string]bool{
		GeminiVideoOmni12Flash: true,
	}

	GeminiImageModels = map[string]bool{
		GeminiNanoBanana21:     true,
		GeminiImage3Pro:        true,
		GeminiImage31Flash:     true,
		GeminiImage31FlashLite: true,
	}

	DeepseekModels = map[string]bool{
		ModelDeepseekFlash:        true,
		ModelDeepseekV4Pro:        true,
		deepseek.DeepSeekChat:     true,
		deepseek.DeepSeekReasoner: true,
	}

	VolModels = map[string]bool{
		DoubaoSeed21Lite: true,
		DoubaoSeed20Lite: true,
		DoubaoSeed20Mini: true,

		DeepseekV41Flash:  true,
		DeepseekV4FlashGA: true,
	}

	AliyunModel = map[string]bool{
		qwen.QwenLong:           true,
		qwen.QwenTurbo:          true,
		qwen.QwenPlus:           true,
		qwen.QwenMax:            true,
		qwen.QwenMax1201:        true,
		qwen.QwenMaxLongContext: true,

		qwen.QwenVLPlus:     true,
		qwen.QwenVLMax:      true,
		qwen.QwenAudioTurbo: true,

		"deepseek-r1-250528": true,
		ModelDeepSeekR1:      true,
		ModelDeepseekV3:      true,
	}
)

type MsgInfo struct {
	MsgId       string
	Content     string
	PartContent string
	SendLen     int
	Finished    bool
}

type ImgResponse struct {
	Code    int              `json:"code"`
	Data    *ImgResponseData `json:"data"`
	Message string           `json:"message"`
	Status  int              `json:"status"`
}

type ImgResponseData struct {
	AlgorithmBaseResp struct {
		StatusCode    int    `json:"status_code"`
		StatusMessage string `json:"status_message"`
	} `json:"algorithm_base_resp"`
	ImageUrls        []string `json:"image_urls"`
	PeResult         string   `json:"pe_result"`
	PredictTagResult string   `json:"predict_tag_result"`
	RephraserResult  string   `json:"rephraser_result"`
}

type LLMConfig struct {
	TxtType    string `json:"txt_type"`
	TxtModel   string `json:"txt_model"`
	ImgType    string `json:"img_type"`
	ImgModel   string `json:"img_model"`
	VideoType  string `json:"video_type"`
	VideoModel string `json:"video_model"`
	RecType    string `json:"rec_type"`
	RecModel   string `json:"rec_model"`
	TTSType    string `json:"tts_type"`
	TTSModel   string `json:"tts_model"`
}

type ContextState struct {
	Token           int
	PromptToken     int
	CompletionToken int
	RecordID        int64
	SkipCheck       bool
	UseRecord       bool
	External        bool
}

type DocInfo struct {
	FileName string
	Content  []byte
}

type MCPResp struct {
	Type     string `json:"type"`
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}
