package conf

import (
	"flag"

	"github.com/sashabaranov/go-openai"
)

type PhotoConf struct {
	ReqKey          string  `json:"req_key"`
	ModelVersion    string  `json:"model_version"`
	ReqScheduleConf string  `json:"req_schedule_conf"`
	Seed            int     `json:"seed"`
	Scale           float64 `json:"scale"`
	DDIMSteps       int     `json:"ddim_steps"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	UsePreLLM       bool    `json:"use_pre_llm"`
	UseSr           bool    `json:"use_sr"`
	ReturnUrl       bool    `json:"return_url"`
	AddLogo         bool    `json:"add_logo"`
	Position        string  `json:"position"`
	Language        int     `json:"language"`
	Opacity         float64 `json:"opacity"`
	LogoTextContent string  `json:"logo_text_content"`

	VolImageModel string `json:"vol_image_model"`
	VolRecModel   string `json:"vol_rec_model"`

	GeminiImageModel string `json:"gemini_image_model"`
	GeminiRecModel   string `json:"gemini_rec_model"`

	OpenAIImageModel string `json:"openai_image_model"`
	OpenAIRecModel   string `json:"openai_rec_model"`
	OpenAIImageSize  string `json:"openai_image_size"`
	OpenAIImageStyle string `json:"openai_image_style"`

	AliyunImageModel string `json:"aliyun_image_model"`
	AliyunRecModel   string `json:"aliyun_rec_model"`
}

var PhotoConfInfo = new(PhotoConf)

func InitPhotoConf() {
	flag.StringVar(&PhotoConfInfo.ReqKey, "req_key", "high_aes_general_v21_L", "request key")
	flag.StringVar(&PhotoConfInfo.ModelVersion, "model_version", "general_v2.1_L", "model version")
	flag.StringVar(&PhotoConfInfo.ReqScheduleConf, "req_schedule_conf", "general_v20_9B_pe", "request schedule conf")

	flag.IntVar(&PhotoConfInfo.Seed, "seed", -1, "seed for random seed")
	flag.Float64Var(&PhotoConfInfo.Scale, "scale", 3.5, "scale factor")
	flag.IntVar(&PhotoConfInfo.DDIMSteps, "ddim_steps", 25, "ddim steps")
	flag.IntVar(&PhotoConfInfo.Width, "width", 512, "width of the image")
	flag.IntVar(&PhotoConfInfo.Height, "height", 512, "height of the image")

	flag.BoolVar(&PhotoConfInfo.UsePreLLM, "use_pre_llm", true, "use pre llm")
	flag.BoolVar(&PhotoConfInfo.UseSr, "use_sr", true, "use super resolution")
	flag.BoolVar(&PhotoConfInfo.ReturnUrl, "return_url", true, "return url")
	flag.BoolVar(&PhotoConfInfo.AddLogo, "add_logo", false, "add logo")

	flag.StringVar(&PhotoConfInfo.Position, "position", "", "position")
	flag.IntVar(&PhotoConfInfo.Language, "language", 1, "language")
	flag.Float64Var(&PhotoConfInfo.Opacity, "opacity", 0.3, "opacity")
	flag.StringVar(&PhotoConfInfo.LogoTextContent, "logo_text_content", "", "logo text content")

	flag.StringVar(&PhotoConfInfo.GeminiImageModel, "gemini_image_model", "gemini-3.1-flash-image", "gemini create photo model")
	flag.StringVar(&PhotoConfInfo.GeminiRecModel, "gemini_rec_model", "gemini-3.5-flash-lite", "gemini recognize photo model")

	flag.StringVar(&PhotoConfInfo.OpenAIRecModel, "openai_rec_model", "gpt-5.2", "openai recognize photo model")
	flag.StringVar(&PhotoConfInfo.OpenAIImageModel, "openai_image_model", "gpt-image-2.6-sunburst", "openai create photo model")
	flag.StringVar(&PhotoConfInfo.OpenAIImageSize, "openai_image_size", openai.CreateImageSize1024x1024, "openai image size")
	flag.StringVar(&PhotoConfInfo.OpenAIImageStyle, "openai_image_style", "", "openai image style")

	flag.StringVar(&PhotoConfInfo.VolImageModel, "vol_image_model", "doubao-seed-2-0-lite-260428", "vol image model")
	flag.StringVar(&PhotoConfInfo.VolRecModel, "vol_rec_model", "doubao-seed-2-0-lite-260428", "vol recognize photo model")

	flag.StringVar(&PhotoConfInfo.AliyunImageModel, "aliyun_image_model", "qwen-image-plus", "aliyun image model")
	flag.StringVar(&PhotoConfInfo.AliyunRecModel, "aliyun_rec_model", "qwen-vl-max-latest", "aliyun recognize photo model")

}

func EnvPhotoConf() {
	envString(&PhotoConfInfo.ReqKey, "REQ_KEY")
	envString(&PhotoConfInfo.ModelVersion, "MODEL_VERSION")
	envString(&PhotoConfInfo.ReqScheduleConf, "REQ_SCHEDULE_CONF")
	envInt(&PhotoConfInfo.Seed, "SEED")
	envFloat(&PhotoConfInfo.Scale, "SCALE")
	envInt(&PhotoConfInfo.DDIMSteps, "DDIM_Steps")
	envInt(&PhotoConfInfo.Width, "WIDTH")
	envInt(&PhotoConfInfo.Height, "HEIGHT")
	envBool(&PhotoConfInfo.UsePreLLM, "USE_PRE_LLM")
	envBool(&PhotoConfInfo.UseSr, "USE_SR")
	envBool(&PhotoConfInfo.ReturnUrl, "RETURN_URL")
	envBool(&PhotoConfInfo.AddLogo, "ADD_LOGO")
	envString(&PhotoConfInfo.Position, "POSITION")
	envInt(&PhotoConfInfo.Language, "PHOTO_LANGUAGE")
	envFloat(&PhotoConfInfo.Opacity, "OPACITY")
	envString(&PhotoConfInfo.LogoTextContent, "LOGO_TEXT_CONTENT")
	envString(&PhotoConfInfo.GeminiImageModel, "GEMINI_IMAGE_MODEL")
	envString(&PhotoConfInfo.GeminiRecModel, "GEMINI_REC_MODEL")
	envString(&PhotoConfInfo.OpenAIRecModel, "OPENAI_REC_MODEL")
	envString(&PhotoConfInfo.OpenAIImageModel, "OPENAI_IMAGE_MODEL")
	envString(&PhotoConfInfo.OpenAIImageSize, "OPENAI_IMAGE_SIZE")
	envString(&PhotoConfInfo.OpenAIImageStyle, "OPENAI_IMAGE_STYLE")
	envString(&PhotoConfInfo.VolImageModel, "VOL_IMAGE_MODEL")
	envString(&PhotoConfInfo.VolRecModel, "VOL_REC_MODEL")
	envString(&PhotoConfInfo.AliyunImageModel, "ALIYUN_IMAGE_MODEL")
	envString(&PhotoConfInfo.AliyunRecModel, "ALIYUN_REC_MODEL")
}
