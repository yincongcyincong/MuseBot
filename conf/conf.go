package conf

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yincongcyincong/MuseBot/logger"
)

type BaseConf struct {
	StartTime int64 `json:"-"`
	ImageDay  int   `json:"-"`

	TelegramBotToken        string `json:"telegram_bot_token"`
	DiscordBotToken         string `json:"discord_bot_token"`
	SlackBotToken           string `json:"slack_bot_token"`
	SlackAppToken           string `json:"slack_app_token"`
	LarkAPPID               string `json:"lark_app_id"`
	LarkAppSecret           string `json:"lark_app_secret"`
	DingClientId            string `json:"ding_client_id"`
	DingClientSecret        string `json:"ding_client_secret"`
	ComWechatToken          string `json:"com_wechat_token"`
	ComWechatEncodingAESKey string `json:"com_wechat_encoding_aes_key"`
	ComWechatCorpID         string `json:"com_wechat_corp_id"`
	ComWechatSecret         string `json:"com_wechat_secret"`
	ComWechatAgentID        string `json:"com_wechat_agent_id"`
	WechatAppID             string `json:"wechat_app_id"`
	WechatAppSecret         string `json:"wechat_app_secret"`
	WechatToken             string `json:"wechat_token"`
	WechatEncodingAESKey    string `json:"wechat_encoding_aes_key"`
	WechatActive            bool   `json:"wechat_active"`
	QQAppID                 string `json:"qq_app_id"`
	QQAppSecret             string `json:"qq_app_secret"`
	QQOneBotReceiveToken    string `json:"qq_one_bot_receive_token"`
	QQOneBotSendToken       string `json:"qq_one_bot_send_token"`
	QQOneBotHttpServer      string `json:"qq_one_bot_http_server"`

	DeepseekToken     string `json:"deepseek_token"`
	OpenAIToken       string `json:"openai_token"`
	GeminiToken       string `json:"gemini_token"`
	VolToken          string `json:"vol_token"`
	AliyunToken       string `json:"aliyun_token"`
	ChatAnyWhereToken string `json:"chat_any_where_token"`
	ErnieAK           string `json:"ernie_ak"`
	ErnieSK           string `json:"ernie_sk"`

	BotName           string `json:"bot_name"`
	Type              string `json:"type"`
	MediaType         string `json:"media_type"`
	CustomUrl         string `json:"custom_url"`
	CustomPath        string `json:"custom_path"`
	OllamaUrl         string `json:"ollama_url"`
	VolcAK            string `json:"volc_ak"`
	VolcSK            string `json:"volc_sk"`
	DBType            string `json:"db_type"`
	DBConf            string `json:"db_conf"`
	LLMProxy          string `json:"llm_proxy"`
	RobotProxy        string `json:"robot_proxy"`
	Lang              string `json:"lang"`
	TokenPerUser      int    `json:"token_per_user"`
	MaxUserChat       int    `json:"max_user_chat"`
	HTTPHost          string `json:"http_host"`
	EnableWebhook     bool   `json:"enable_webhook"`
	WebhookPayloadMB  int    `json:"webhook_payload_mb"`
	UseTools          bool   `json:"use_tools"`
	MaxQAPair         int    `json:"max_qa_pair"`
	Character         string `json:"character"`
	SmartMode         bool   `json:"smart_mode"`
	ContextExpireTime int    `json:"context_expire_time"`

	EnableAutoCompress bool   `json:"enable_auto_compress"`
	CompressThreshold  int    `json:"compress_threshold"`
	CompressKeepPairs  int    `json:"compress_keep_pairs"`
	EnableMemory       bool   `json:"enable_memory"`
	MemoryMaxCount     int    `json:"memory_max_count"`
	MemoryInterval     int    `json:"memory_interval"`
	EnableTyping       bool   `json:"enable_typing"`
	EnableReaction     bool   `json:"enable_reaction"`
	EnableFailover     bool   `json:"enable_failover"`
	FailoverProviders  string `json:"failover_providers"`
	UtilityType        string `json:"utility_type"`
	UtilityModel       string `json:"utility_model"`
	Powered            string `json:"powered"`
	SendMcpRes         bool   `json:"send_mcp_res"`
	SendMcpMediaToLLM  bool   `json:"send_mcp_media_to_llm"`
	DefaultModel       string `json:"default_model"`
	LLMRetryTimes      int    `json:"llm_retry_times"`
	LLMRetryInterval   int    `json:"llm_retry_interval"`
	LLMOptionParam     bool   `json:"llm_option_param"`
	ImagePath          string `json:"image_path"`
	IsStreaming        bool   `json:"is_streaming"`
	TaskAutoApprove    bool   `json:"task_auto_approve"`
	TaskMaxExecLoops   int    `json:"task_max_execution_loops"`
	MediaRetentionDays int    `json:"media_retention_days"`

	CrtFile string `json:"crt_file"`
	KeyFile string `json:"key_file"`
	CaFile  string `json:"ca_file"`

	AllowedUserIds  map[string]bool `json:"allowed_user_ids"`
	AllowedGroupIds map[string]bool `json:"allowed_group_ids"`
	AdminUserIds    map[string]bool `json:"admin_user_ids"`
}

var (
	BaseConfInfo = new(BaseConf)
	AllConf      = make(map[string]interface{})
)

func InitConf() {
	BaseConfInfo.StartTime = time.Now().Unix()
	flag.StringVar(&BaseConfInfo.TelegramBotToken, "telegram_bot_token", "", "Telegram bot tokens")
	flag.StringVar(&BaseConfInfo.DiscordBotToken, "discord_bot_token", "", "Discord bot tokens")
	flag.StringVar(&BaseConfInfo.SlackBotToken, "slack_bot_token", "", "Slack bot tokens")
	flag.StringVar(&BaseConfInfo.SlackAppToken, "slack_app_token", "", "Slack app tokens")
	flag.StringVar(&BaseConfInfo.LarkAPPID, "lark_app_id", "", "Lark app id")
	flag.StringVar(&BaseConfInfo.LarkAppSecret, "lark_app_secret", "", "Lark app secret")
	flag.StringVar(&BaseConfInfo.DingClientId, "ding_client_id", "", "Dingding client id")
	flag.StringVar(&BaseConfInfo.DingClientSecret, "ding_client_secret", "", "Dingding app secret")
	flag.StringVar(&BaseConfInfo.ComWechatToken, "com_wechat_token", "", "ComWechat token")
	flag.StringVar(&BaseConfInfo.ComWechatEncodingAESKey, "com_wechat_encoding_aes_key", "", "ComWechat encoding aes key")
	flag.StringVar(&BaseConfInfo.ComWechatCorpID, "com_wechat_corp_id", "", "ComWechat corp id")
	flag.StringVar(&BaseConfInfo.ComWechatSecret, "com_wechat_secret", "", "ComWechat secret")
	flag.StringVar(&BaseConfInfo.ComWechatAgentID, "com_wechat_agent_id", "", "ComWechat agent id")
	flag.StringVar(&BaseConfInfo.WechatAppID, "wechat_app_id", "", "Wechat app id")
	flag.StringVar(&BaseConfInfo.WechatAppSecret, "wechat_app_secret", "", "Wechat app secret")
	flag.StringVar(&BaseConfInfo.WechatEncodingAESKey, "wechat_encoding_aes_key", "", "Wechat encoding aes key")
	flag.StringVar(&BaseConfInfo.WechatToken, "wechat_token", "", "Wechat token")
	flag.BoolVar(&BaseConfInfo.WechatActive, "wechat_active", false, "Wechat active")
	flag.StringVar(&BaseConfInfo.QQAppID, "qq_app_id", "", "QQ app id")
	flag.StringVar(&BaseConfInfo.QQAppSecret, "qq_app_secret", "", "QQ app secret")
	flag.StringVar(&BaseConfInfo.QQOneBotReceiveToken, "qq_one_bot_receive_token", "", "onebot receive token")
	flag.StringVar(&BaseConfInfo.QQOneBotSendToken, "qq_one_bot_send_token", "MuseBot", "onebot send token")
	flag.StringVar(&BaseConfInfo.QQOneBotHttpServer, "qq_one_bot_http_server", "http://127.0.0.1:3000", "onebot http server")
	flag.BoolVar(&BaseConfInfo.SmartMode, "smart_mode", true, "Smart mode")
	flag.IntVar(&BaseConfInfo.ContextExpireTime, "context_expire_time", 86400, "Context expire time")

	flag.BoolVar(&BaseConfInfo.EnableAutoCompress, "enable_auto_compress", true, "enable auto compress context history")
	flag.IntVar(&BaseConfInfo.CompressThreshold, "compress_threshold", 8000, "accumulated context token that triggers compression")
	flag.IntVar(&BaseConfInfo.CompressKeepPairs, "compress_keep_pairs", 3, "recent qa pairs kept uncompressed")
	flag.BoolVar(&BaseConfInfo.EnableMemory, "enable_memory", true, "enable long-term memory extraction and injection")
	flag.IntVar(&BaseConfInfo.MemoryMaxCount, "memory_max_count", 20, "max long-term memory items kept per user")
	flag.IntVar(&BaseConfInfo.MemoryInterval, "memory_interval", 3600, "min seconds between two memory extractions per user")
	flag.BoolVar(&BaseConfInfo.EnableTyping, "enable_typing", true, "send typing indicators while the LLM is generating (platforms that support it)")
	flag.BoolVar(&BaseConfInfo.EnableReaction, "enable_reaction", true, "react on the user's message while processing and on completion (platforms that support it)")
	flag.BoolVar(&BaseConfInfo.EnableFailover, "enable_failover", true, "after the primary provider fails, retry once on each other configured OpenAI-compatible provider")
	flag.StringVar(&BaseConfInfo.FailoverProviders, "failover_providers", "", "explicit failover chain, comma separated (default: all other configured providers, ollama excluded)")
	flag.StringVar(&BaseConfInfo.UtilityType, "utility_type", "", "cheap provider for internal calls (history compression, memory, smart mode)")
	flag.StringVar(&BaseConfInfo.UtilityModel, "utility_model", "", "model used for internal utility calls; empty disables utility routing")

	flag.StringVar(&BaseConfInfo.DeepseekToken, "deepseek_token", "", "deepseek auth token")
	flag.StringVar(&BaseConfInfo.OpenAIToken, "openai_token", "", "openai auth token")
	flag.StringVar(&BaseConfInfo.GeminiToken, "gemini_token", "", "gemini auth token")
	flag.StringVar(&BaseConfInfo.VolToken, "vol_token", "", "vol auth token")
	flag.StringVar(&BaseConfInfo.AliyunToken, "aliyun_token", "", "aliyun auth token")
	flag.StringVar(&BaseConfInfo.ErnieAK, "ernie_ak", "", "ernie ak")
	flag.StringVar(&BaseConfInfo.ErnieSK, "ernie_sk", "", "ernie sk")
	flag.StringVar(&BaseConfInfo.VolcAK, "volc_ak", "", "volc ak")
	flag.StringVar(&BaseConfInfo.VolcSK, "volc_sk", "", "volc sk")
	flag.StringVar(&BaseConfInfo.ChatAnyWhereToken, "chat_any_where_token", "", "chatAnyWhere Token")

	flag.StringVar(&BaseConfInfo.BotName, "bot_name", "MuseBot", "bot name")
	flag.StringVar(&BaseConfInfo.CustomUrl, "custom_url", "", "custom url")
	flag.StringVar(&BaseConfInfo.CustomPath, "custom_path", "", "custom path")
	flag.StringVar(&BaseConfInfo.OllamaUrl, "ollama_url", "", "ollama server url (default http://localhost:11434/)")
	flag.StringVar(&BaseConfInfo.Type, "type", "", "llm type: deepseek gemini openai vol chatanywhere aliyun ollama (all via OpenAI-compatible API format)")
	flag.StringVar(&BaseConfInfo.MediaType, "media_type", "", "media type: vol gemini openai aliyun (all via OpenAI-compatible API format)")
	flag.StringVar(&BaseConfInfo.DBType, "db_type", "sqlite3", "db type")
	flag.StringVar(&BaseConfInfo.DBConf, "db_conf", GetAbsPath("data/muse_bot.db"), "db conf")
	flag.StringVar(&BaseConfInfo.LLMProxy, "llm_proxy", "", "llm proxy: http://127.0.0.1:7890")
	flag.StringVar(&BaseConfInfo.RobotProxy, "robot_proxy", "", "robot proxy: http://127.0.0.1:7890")
	flag.StringVar(&BaseConfInfo.Lang, "lang", "en", "lang")
	flag.IntVar(&BaseConfInfo.TokenPerUser, "token_per_user", 10000, "token per user")
	flag.IntVar(&BaseConfInfo.MaxUserChat, "max_user_chat", 2, "max chat per user")
	flag.StringVar(&BaseConfInfo.HTTPHost, "http_host", ":36060", "http server port")
	flag.BoolVar(&BaseConfInfo.EnableWebhook, "enable_webhook", true, "enable the /webhook/{token} trigger endpoint")
	flag.IntVar(&BaseConfInfo.WebhookPayloadMB, "webhook_payload_mb", 1, "max webhook request body in megabytes")
	flag.BoolVar(&BaseConfInfo.UseTools, "use_tools", false, "use function tools")
	flag.IntVar(&BaseConfInfo.MaxQAPair, "max_qa_pair", 100, "max qa pair")
	flag.StringVar(&BaseConfInfo.Character, "character", "", "ai's character")
	flag.StringVar(&BaseConfInfo.Powered, "powered", "", "powered by")
	flag.StringVar(&BaseConfInfo.ImagePath, "image_path", "./conf/img/", "image path")
	flag.IntVar(&BaseConfInfo.MediaRetentionDays, "media_retention_days", 30, "media file retention days, 0 means never clean")

	flag.StringVar(&BaseConfInfo.CrtFile, "crt_file", "", "public key file")
	flag.StringVar(&BaseConfInfo.KeyFile, "key_file", "", "secret key file")
	flag.StringVar(&BaseConfInfo.CaFile, "ca_file", "", "ca file")
	flag.BoolVar(&BaseConfInfo.SendMcpRes, "send_mcp_res", false, "send mcp res")
	flag.BoolVar(&BaseConfInfo.SendMcpMediaToLLM, "send_mcp_media_to_llm", false, "send mcp media to llm")
	flag.StringVar(&BaseConfInfo.DefaultModel, "default_model", "", "default model")
	flag.IntVar(&BaseConfInfo.LLMRetryTimes, "llm_retry_times", 3, "llm retry times")
	flag.IntVar(&BaseConfInfo.LLMRetryInterval, "llm_retry_interval", 100, "llm retry interval")
	flag.BoolVar(&BaseConfInfo.LLMOptionParam, "llm_option_param", false, "llm option param")
	flag.BoolVar(&BaseConfInfo.IsStreaming, "is_streaming", false, "is streaming")
	flag.BoolVar(&BaseConfInfo.TaskAutoApprove, "task_auto_approve", false, "auto approve task tool operations without /y")
	flag.IntVar(&BaseConfInfo.TaskMaxExecLoops, "task_max_execution_loops", 3, "how many EXECUTE rounds a task may run before it is aborted")

	allowedUserIds := flag.String("allowed_user_ids", "", "allowed user ids")
	allowedGroupIds := flag.String("allowed_group_ids", "", "allowed group ids")
	adminUserIds := flag.String("admin_user_ids", "", "admin user ids")
	confPath := flag.String("conf", "", "json config file path; file values beat flags, env vars beat the file")

	BaseConfInfo.AllowedUserIds = make(map[string]bool)
	BaseConfInfo.AllowedGroupIds = make(map[string]bool)
	BaseConfInfo.AdminUserIds = make(map[string]bool)

	InitLLMConf()
	InitPhotoConf()
	InitVideoConf()
	InitAudioConf()
	InitToolsConf()
	InitRagConf()
	InitRegisterConf()

	flag.CommandLine.Init(os.Args[0], flag.ContinueOnError)
	flag.Parse()
	applyParsedToolsFlags(flag.CommandLine)

	loadConf()
	loadCustomConf(*confPath)

	applyEnvConf(allowedUserIds, allowedGroupIds, adminUserIds)

	EnvAudioConf()
	EnvRagConf()
	EnvLLMConf()
	EnvPhotoConf()
	EnvToolsConf()
	EnvVideoConf()
	EnvRegisterConf()

	logConf(*allowedUserIds, *allowedGroupIds, *adminUserIds)
	SaveConf()

}

func logConf(allowedUserIds, allowedGroupIds, adminUserIds string) {
	if BaseConfInfo.AllowedUserIds == nil {
		BaseConfInfo.AllowedUserIds = make(map[string]bool)
	}
	if BaseConfInfo.AllowedGroupIds == nil {
		BaseConfInfo.AllowedGroupIds = make(map[string]bool)
	}
	if BaseConfInfo.AdminUserIds == nil {
		BaseConfInfo.AdminUserIds = make(map[string]bool)
	}

	for _, userIdStr := range strings.Split(allowedUserIds, ",") {
		if userIdStr == "" {
			continue
		}
		BaseConfInfo.AllowedUserIds[userIdStr] = true
	}

	for _, groupIdStr := range strings.Split(allowedGroupIds, ",") {
		if groupIdStr == "" {
			continue
		}
		BaseConfInfo.AllowedGroupIds[groupIdStr] = true
	}

	for _, adminIdStr := range strings.Split(adminUserIds, ",") {
		if adminIdStr == "" {
			continue
		}
		BaseConfInfo.AdminUserIds[adminIdStr] = true
	}

	logger.Info("CONF", "TelegramBotToken", BaseConfInfo.TelegramBotToken)
	logger.Info("CONF", "DiscordBotToken", BaseConfInfo.DiscordBotToken)
	logger.Info("CONF", "SlackBotToken", BaseConfInfo.SlackBotToken)
	logger.Info("CONF", "SlackAppToken", BaseConfInfo.SlackAppToken)
	logger.Info("CONF", "LarkAPPID", BaseConfInfo.LarkAPPID)
	logger.Info("CONF", "LarkAppSecret", BaseConfInfo.LarkAppSecret)
	logger.Info("CONF", "DingClientId", BaseConfInfo.DingClientId)
	logger.Info("CONF", "DingClientSecret", BaseConfInfo.DingClientSecret)
	logger.Info("CONF", "ComWechatToken", BaseConfInfo.ComWechatToken)
	logger.Info("CONF", "ComWechatEncodingAESKey", BaseConfInfo.ComWechatEncodingAESKey)
	logger.Info("CONF", "ComWechatCorpID", BaseConfInfo.ComWechatCorpID)
	logger.Info("CONF", "ComWechatSecret", BaseConfInfo.ComWechatSecret)
	logger.Info("CONF", "ComWechatAgentID", BaseConfInfo.ComWechatAgentID)
	logger.Info("CONF", "WechatToken", BaseConfInfo.WechatToken)
	logger.Info("CONF", "WechatAppSecret", BaseConfInfo.WechatAppSecret)
	logger.Info("CONF", "WechatAppID", BaseConfInfo.WechatAppID)
	logger.Info("CONF", "WechatActive", BaseConfInfo.WechatActive)
	logger.Info("CONF", "WechatEncodingAESKey", BaseConfInfo.WechatEncodingAESKey)
	logger.Info("CONF", "QQAppID", BaseConfInfo.QQAppID)
	logger.Info("CONF", "QQAppSecret", BaseConfInfo.QQAppSecret)
	logger.Info("CONF", "QQOneBotHttpServer", BaseConfInfo.QQOneBotHttpServer)
	logger.Info("CONF", "QQOneBotSendToken", BaseConfInfo.QQOneBotSendToken)
	logger.Info("CONF", "DeepseekToken", BaseConfInfo.DeepseekToken)
	logger.Info("CONF", "CustomUrl", BaseConfInfo.CustomUrl)
	logger.Info("CONF", "OllamaUrl", BaseConfInfo.OllamaUrl)
	logger.Info("CONF", "Type", BaseConfInfo.Type)
	logger.Info("CONF", "VolcAK", BaseConfInfo.VolcAK)
	logger.Info("CONF", "VolcSK", BaseConfInfo.VolcSK)
	logger.Info("CONF", "AliyunToken", BaseConfInfo.AliyunToken)
	logger.Info("CONF", "DBType", BaseConfInfo.DBType)
	logger.Info("CONF", "DBConf", BaseConfInfo.DBConf)
	logger.Info("CONF", "AllowedUserIds", BaseConfInfo.AllowedUserIds)
	logger.Info("CONF", "AllowedGroupIds", BaseConfInfo.AllowedGroupIds)
	logger.Info("CONF", "LLMProxy", BaseConfInfo.LLMProxy)
	logger.Info("CONF", "RobotProxy", BaseConfInfo.RobotProxy)
	logger.Info("CONF", "Lang", BaseConfInfo.Lang)
	logger.Info("CONF", "TokenPerUser", BaseConfInfo.TokenPerUser)
	logger.Info("CONF", "MaxUserChat", BaseConfInfo.MaxUserChat)
	logger.Info("CONF", "HTTPHost", BaseConfInfo.HTTPHost)
	logger.Info("CONF", "EnableWebhook", BaseConfInfo.EnableWebhook)
	logger.Info("CONF", "WebhookPayloadMB", BaseConfInfo.WebhookPayloadMB)
	logger.Info("CONF", "UseTools", BaseConfInfo.UseTools)
	logger.Info("CONF", "OpenAIToken", BaseConfInfo.OpenAIToken)
	logger.Info("CONF", "GeminiToken", BaseConfInfo.GeminiToken)
	logger.Info("CONF", "ErnieAK", BaseConfInfo.ErnieAK)
	logger.Info("CONF", "ErnieSK", BaseConfInfo.ErnieSK)
	logger.Info("CONF", "VolToken", BaseConfInfo.VolToken)
	logger.Info("CONF", "CrtFile", BaseConfInfo.CrtFile)
	logger.Info("CONF", "KeyFile", BaseConfInfo.KeyFile)
	logger.Info("CONF", "CaFile", BaseConfInfo.CaFile)
	logger.Info("CONF", "MediaType", BaseConfInfo.MediaType)
	logger.Info("CONF", "BotName", BaseConfInfo.BotName)
	logger.Info("CONF", "MaxQAPair", BaseConfInfo.MaxQAPair)
	logger.Info("CONF", "SmartMode", BaseConfInfo.SmartMode)
	logger.Info("CONF", "Powered", BaseConfInfo.Powered)
	logger.Info("CONF", "Character", BaseConfInfo.Character)
	logger.Info("CONF", "ContextExpireTime", BaseConfInfo.ContextExpireTime)
	logger.Info("CONF", "EnableAutoCompress", BaseConfInfo.EnableAutoCompress)
	logger.Info("CONF", "CompressThreshold", BaseConfInfo.CompressThreshold)
	logger.Info("CONF", "CompressKeepPairs", BaseConfInfo.CompressKeepPairs)
	logger.Info("CONF", "EnableMemory", BaseConfInfo.EnableMemory)
	logger.Info("CONF", "MemoryMaxCount", BaseConfInfo.MemoryMaxCount)
	logger.Info("CONF", "MemoryInterval", BaseConfInfo.MemoryInterval)
	logger.Info("CONF", "EnableTyping", BaseConfInfo.EnableTyping)
	logger.Info("CONF", "EnableReaction", BaseConfInfo.EnableReaction)
	logger.Info("CONF", "EnableFailover", BaseConfInfo.EnableFailover)
	logger.Info("CONF", "FailoverProviders", BaseConfInfo.FailoverProviders)
	logger.Info("CONF", "UtilityType", BaseConfInfo.UtilityType)
	logger.Info("CONF", "UtilityModel", BaseConfInfo.UtilityModel)
	logger.Info("CONF", "SendMcpRes", BaseConfInfo.SendMcpRes)
	logger.Info("CONF", "DefaultModel", BaseConfInfo.DefaultModel)
	logger.Info("CONF", "LLMRetryTimes", BaseConfInfo.LLMRetryTimes)
	logger.Info("CONF", "LLMRetryInterval", BaseConfInfo.LLMRetryInterval)
	logger.Info("CONF", "LLMOptionParam", BaseConfInfo.LLMOptionParam)
	logger.Info("CONF", "ImagePath", BaseConfInfo.ImagePath)
	logger.Info("CONF", "IsStreaming", BaseConfInfo.IsStreaming)
	logger.Info("CONF", "TaskAutoApprove", BaseConfInfo.TaskAutoApprove)
	logger.Info("CONF", "TaskMaxExecLoops", BaseConfInfo.TaskMaxExecLoops)
	logger.Info("CONF", "SendMcpMediaToLLM", BaseConfInfo.SendMcpMediaToLLM)

	logger.Info("AUDIO_CONF", "AudioAppID", AudioConfInfo.VolAudioAppID)
	logger.Info("AUDIO_CONF", "AudioToken", AudioConfInfo.VolAudioToken)
	logger.Info("AUDIO_CONF", "AudioCluster", AudioConfInfo.VolAudioRecCluster)
	logger.Info("AUDIO_CONF", "AudioVoiceType", AudioConfInfo.VolAudioVoiceType)
	logger.Info("AUDIO_CONF", "AudioTTSCluster", AudioConfInfo.VolAudioTTSCluster)
	logger.Info("AUDIO_CONF", "GeminiAudioModel", AudioConfInfo.GeminiAudioModel)
	logger.Info("AUDIO_CONF", "GeminiVoiceName", AudioConfInfo.GeminiVoiceName)
	logger.Info("AUDIO_CONF", "OpenAIAudioModel", AudioConfInfo.OpenAIAudioModel)
	logger.Info("AUDIO_CONF", "OpenAIVoiceName", AudioConfInfo.OpenAIVoiceName)
	logger.Info("AUDIO_CONF", "TTSType", AudioConfInfo.TTSType)
	logger.Info("AUDIO_CONF", "VolEndSmoothWindow", AudioConfInfo.VolEndSmoothWindow)
	logger.Info("AUDIO_CONF", "VolTTSSpeaker", AudioConfInfo.VolTTSSpeaker)
	logger.Info("AUDIO_CONF", "VolBotName", AudioConfInfo.VolBotName)
	logger.Info("AUDIO_CONF", "VolSystemRole", AudioConfInfo.VolSystemRole)
	logger.Info("AUDIO_CONF", "VolSpeakingStyle", AudioConfInfo.VolSpeakingStyle)
	logger.Info("AUDIO_CONF", "AliyunAudioModel", AudioConfInfo.AliyunAudioModel)
	logger.Info("AUDIO_CONF", "AliyunAudioVoice", AudioConfInfo.AliyunAudioVoice)
	logger.Info("AUDIO_CONF", "AliyunAudioRecModel", AudioConfInfo.AliyunAudioRecModel)

	logger.Info("RAG_CONF", "EmbeddingType", RagConfInfo.EmbeddingType)
	logger.Info("RAG_CONF", "KnowledgePath", RagConfInfo.KnowledgePath)
	logger.Info("RAG_CONF", "VectorDBType", RagConfInfo.VectorDBType)
	logger.Info("RAG_CONF", "ChromaURL", RagConfInfo.ChromaURL)
	logger.Info("RAG_CONF", "ChromaSpace", RagConfInfo.Space)
	logger.Info("RAG_CONF", "MilvusURL", RagConfInfo.MilvusURL)
	logger.Info("RAG_CONF", "WeaviateURL", RagConfInfo.WeaviateURL)
	logger.Info("RAG_CONF", "WeaviateScheme", RagConfInfo.WeaviateScheme)
	logger.Info("RAG_CONF", "QdrantHost", RagConfInfo.QdrantHost)
	logger.Info("RAG_CONF", "QdrantPort", RagConfInfo.QdrantPort)
	logger.Info("RAG_CONF", "QdrantUseTLS", RagConfInfo.QdrantUseTLS)

	logger.Info("PHOTO_CONF", "ReqKey", PhotoConfInfo.ReqKey)
	logger.Info("PHOTO_CONF", "ModelVersion", PhotoConfInfo.ModelVersion)
	logger.Info("PHOTO_CONF", "ReqScheduleConf", PhotoConfInfo.ReqScheduleConf)
	logger.Info("PHOTO_CONF", "Seed", PhotoConfInfo.Seed)
	logger.Info("PHOTO_CONF", "Width", PhotoConfInfo.Width)
	logger.Info("PHOTO_CONF", "Height", PhotoConfInfo.Height)
	logger.Info("PHOTO_CONF", "Scale", PhotoConfInfo.Scale)
	logger.Info("PHOTO_CONF", "DDIMSteps", PhotoConfInfo.DDIMSteps)
	logger.Info("PHOTO_CONF", "UsePreLLM", PhotoConfInfo.UsePreLLM)
	logger.Info("PHOTO_CONF", "UseSr", PhotoConfInfo.UseSr)
	logger.Info("PHOTO_CONF", "ReturnUrl", PhotoConfInfo.ReturnUrl)
	logger.Info("PHOTO_CONF", "AddLogo", PhotoConfInfo.AddLogo)
	logger.Info("PHOTO_CONF", "Position", PhotoConfInfo.Position)
	logger.Info("PHOTO_CONF", "Language", PhotoConfInfo.Language)
	logger.Info("PHOTO_CONF", "Opacity", PhotoConfInfo.Opacity)
	logger.Info("PHOTO_CONF", "LogoTextContent", PhotoConfInfo.LogoTextContent)
	logger.Info("PHOTO_CONF", "GeminiImageModel", PhotoConfInfo.GeminiImageModel)
	logger.Info("PHOTO_CONF", "GeminiRecModel", PhotoConfInfo.GeminiRecModel)
	logger.Info("PHOTO_CONF", "OpenAIImageStyle", PhotoConfInfo.OpenAIImageStyle)
	logger.Info("PHOTO_CONF", "OpenAIImageModel", PhotoConfInfo.OpenAIImageModel)
	logger.Info("PHOTO_CONF", "OpenAIImageSize", PhotoConfInfo.OpenAIImageSize)
	logger.Info("PHOTO_CONF", "OpenAIRecModel", PhotoConfInfo.OpenAIRecModel)
	logger.Info("PHOTO_CONF", "VolImageModel", PhotoConfInfo.VolImageModel)
	logger.Info("PHOTO_CONF", "VolRecModel", PhotoConfInfo.VolRecModel)
	logger.Info("PHOTO_CONF", "AliyunImageModel", PhotoConfInfo.AliyunImageModel)
	logger.Info("PHOTO_CONF", "AliyunRecModel", PhotoConfInfo.AliyunRecModel)

	logger.Info("VIDEO_CONF", "VOL_VIDEO_MODEL", VideoConfInfo.VolVideoModel)
	logger.Info("VIDEO_CONF", "RADIO", VideoConfInfo.Radio)
	logger.Info("VIDEO_CONF", "DURATION", VideoConfInfo.Duration)
	logger.Info("VIDEO_CONF", "FPS", VideoConfInfo.FPS)
	logger.Info("VIDEO_CONF", "RESOLUTION", VideoConfInfo.Resolution)
	logger.Info("VIDEO_CONF", "WATERMARK", VideoConfInfo.Watermark)
	logger.Info("AUDIO_CONF", "GeminiVideoModel", VideoConfInfo.GeminiVideoModel)
	logger.Info("AUDIO_CONF", "AliyunVideoModel", VideoConfInfo.AliyunVideoModel)

	logger.Info("REGISTER_CONF", "Type", RegisterConfInfo.Type)
	logger.Info("REGISTER_CONF", "EtcdURLs", RegisterConfInfo.EtcdURLs)
	logger.Info("REGISTER_CONF", "EtcdUsername", RegisterConfInfo.EtcdUsername)
	logger.Info("REGISTER_CONF", "EtcdPassword", RegisterConfInfo.EtcdPassword)

	logger.Info("LLM_CONF", "FrequencyPenalty", LLMConfInfo.FrequencyPenalty)
	logger.Info("LLM_CONF", "MaxTokens", LLMConfInfo.MaxTokens)
	logger.Info("LLM_CONF", "PresencePenalty", LLMConfInfo.PresencePenalty)
	logger.Info("LLM_CONF", "Temperature", LLMConfInfo.Temperature)
	logger.Info("LLM_CONF", "TopP", LLMConfInfo.TopP)
	logger.Info("LLM_CONF", "Stop", LLMConfInfo.Stop)
	logger.Info("LLM_CONF", "LogProbs", LLMConfInfo.LogProbs)
	logger.Info("LLM_CONF", "TopLogProbs", LLMConfInfo.TopLogProbs)

	logger.Info("TOOLS_CONF", "McpConfPath", *ToolsConfInfo.McpConfPath)
}

// loadCustomConf applies the json config file given via the -conf flag or the
// CONFIG env var (the flag wins when both are set). A flat file (top-level
// base keys only) or the same sectioned layout as the admin-persisted config
// (base/audio/llm/photo/rag/video/register/tools) both work. File values
// override flag defaults; environment variables applied afterwards still take
// precedence.
func loadCustomConf(flagValue string) {
	path := strings.TrimSpace(flagValue)
	if path == "" {
		path = strings.TrimSpace(os.Getenv("CONFIG"))
	}
	if path == "" {
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		logger.Fatal("read config file fail", "path", path, "err", err)
		return
	}

	m := make(map[string]interface{})
	if err := json.Unmarshal(data, &m); err != nil {
		logger.Fatal("parse config file fail", "path", path, "err", err)
		return
	}

	section, nested := m["base"]
	if !nested {
		// flat file: every top-level key is a base config key
		section = m
	}
	sectionMap, ok := section.(map[string]interface{})
	if !ok {
		logger.Fatal("invalid config file format", "path", path)
		return
	}

	applyLegacyConfKeys(sectionMap)
	if _, err := TransferMapToConf(sectionMap, BaseConfInfo); err != nil {
		logger.Fatal("transfer config file to base conf fail", "path", path, "err", err)
		return
	}

	if nested {
		for name, target := range map[string]interface{}{
			"audio":    AudioConfInfo,
			"llm":      LLMConfInfo,
			"photo":    PhotoConfInfo,
			"rag":      RagConfInfo,
			"video":    VideoConfInfo,
			"register": RegisterConfInfo,
			"tools":    ToolsConfInfo,
		} {
			v, ok := m[name].(map[string]interface{})
			if !ok {
				continue
			}
			if _, err := TransferMapToConf(v, target); err != nil {
				logger.Fatal("transfer config file to conf fail", "path", path, "section", name, "err", err)
				return
			}
		}
	}

	logger.Info("CONF", "ConfFile", path)
}

// applyEnvConf applies environment variable overrides on top of flag
// defaults and any loaded config file. Extracted from InitConf so tests
// can exercise single variables in isolation.
func applyEnvConf(allowedUserIds, allowedGroupIds, adminUserIds *string) {
	if os.Getenv("TELEGRAM_BOT_TOKEN") != "" {
		BaseConfInfo.TelegramBotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	}

	if os.Getenv("CHAT_ANY_WHERE_TOKEN") != "" {
		BaseConfInfo.ChatAnyWhereToken = os.Getenv("CHAT_ANY_WHERE_TOKEN")
	}

	if os.Getenv("DISCORD_BOT_TOKEN") != "" {
		BaseConfInfo.DiscordBotToken = os.Getenv("DISCORD_BOT_TOKEN")
	}

	if os.Getenv("SLACK_BOT_TOKEN") != "" {
		BaseConfInfo.SlackBotToken = os.Getenv("SLACK_BOT_TOKEN")
	}

	if os.Getenv("SLACK_APP_TOKEN") != "" {
		BaseConfInfo.SlackAppToken = os.Getenv("SLACK_APP_TOKEN")
	}

	if os.Getenv("LARK_APP_ID") != "" {
		BaseConfInfo.LarkAPPID = os.Getenv("LARK_APP_ID")
	}

	if os.Getenv("LARK_APP_SECRET") != "" {
		BaseConfInfo.LarkAppSecret = os.Getenv("LARK_APP_SECRET")
	}

	if os.Getenv("DING_CLIENT_ID") != "" {
		BaseConfInfo.DingClientId = os.Getenv("DING_CLIENT_ID")
	}

	if os.Getenv("DING_CLIENT_SECRET") != "" {
		BaseConfInfo.DingClientSecret = os.Getenv("DING_CLIENT_SECRET")
	}

	if os.Getenv("COM_WECHAT_TOKEN") != "" {
		BaseConfInfo.ComWechatToken = os.Getenv("COM_WECHAT_TOKEN")
	}

	if os.Getenv("WECHAT_TOKEN") != "" {
		BaseConfInfo.WechatToken = os.Getenv("WECHAT_TOKEN")
	}

	if os.Getenv("WECHAT_APP_ID") != "" {
		BaseConfInfo.WechatAppID = os.Getenv("WECHAT_APP_ID")
	}

	if os.Getenv("WECHAT_APP_SECRET") != "" {
		BaseConfInfo.WechatAppSecret = os.Getenv("WECHAT_APP_SECRET")
	}

	if os.Getenv("WECHAT_ENCODING_AES_KEY") != "" {
		BaseConfInfo.WechatEncodingAESKey = os.Getenv("WECHAT_ENCODING_AES_KEY")
	}

	if os.Getenv("WECHAT_ACTIVE") != "" {
		BaseConfInfo.WechatActive = os.Getenv("WECHAT_ACTIVE") == "true"
	}

	if os.Getenv("COM_WECHAT_ENCODING_AES_KEY") != "" {
		BaseConfInfo.ComWechatEncodingAESKey = os.Getenv("COM_WECHAT_ENCODING_AES_KEY")
	}

	if os.Getenv("COM_WECHAT_CORP_ID") != "" {
		BaseConfInfo.ComWechatCorpID = os.Getenv("COM_WECHAT_CORP_ID")
	}

	if os.Getenv("COM_WECHAT_SECRET") != "" {
		BaseConfInfo.ComWechatSecret = os.Getenv("COM_WECHAT_SECRET")
	}

	if os.Getenv("COM_WECHAT_AGENT_ID") != "" {
		BaseConfInfo.ComWechatAgentID = os.Getenv("COM_WECHAT_AGENT_ID")
	}

	if os.Getenv("QQ_APP_ID") != "" {
		BaseConfInfo.QQAppID = os.Getenv("QQ_APP_ID")
	}

	if os.Getenv("QQ_APP_SECRET") != "" {
		BaseConfInfo.QQAppSecret = os.Getenv("QQ_APP_SECRET")
	}

	if os.Getenv("QQ_ONEBOT_SEND_TOKEN") != "" {
		BaseConfInfo.QQOneBotSendToken = os.Getenv("QQ_ONEBOT_SEND_TOKEN")
	} else if os.Getenv("QQ_ONE_BOT_SEND_TOKEN") != "" {
		// alias matching the flag/json spelling qq_one_bot_send_token
		BaseConfInfo.QQOneBotSendToken = os.Getenv("QQ_ONE_BOT_SEND_TOKEN")
	}

	if os.Getenv("QQ_ONEBOT_RECEIVE_TOKEN") != "" {
		BaseConfInfo.QQOneBotReceiveToken = os.Getenv("QQ_ONEBOT_RECEIVE_TOKEN")
	} else if os.Getenv("QQ_ONE_BOT_RECEIVE_TOKEN") != "" {
		BaseConfInfo.QQOneBotReceiveToken = os.Getenv("QQ_ONE_BOT_RECEIVE_TOKEN")
	}

	if os.Getenv("QQ_ONEBOT_HTTP_SERVER") != "" {
		BaseConfInfo.QQOneBotHttpServer = os.Getenv("QQ_ONEBOT_HTTP_SERVER")
	} else if os.Getenv("QQ_ONE_BOT_HTTP_SERVER") != "" {
		BaseConfInfo.QQOneBotHttpServer = os.Getenv("QQ_ONE_BOT_HTTP_SERVER")
	}

	if os.Getenv("DEEPSEEK_TOKEN") != "" {
		BaseConfInfo.DeepseekToken = os.Getenv("DEEPSEEK_TOKEN")
	}

	if os.Getenv("CUSTOM_URL") != "" {
		BaseConfInfo.CustomUrl = os.Getenv("CUSTOM_URL")
	}

	if os.Getenv("OLLAMA_URL") != "" {
		BaseConfInfo.OllamaUrl = os.Getenv("OLLAMA_URL")
	}

	if os.Getenv("CUSTOM_PATH") != "" {
		BaseConfInfo.CustomPath = os.Getenv("CUSTOM_PATH")
	}

	if os.Getenv("BOT_NAME") != "" {
		BaseConfInfo.BotName = os.Getenv("BOT_NAME")
	}

	if os.Getenv("TYPE") != "" {
		BaseConfInfo.Type = os.Getenv("TYPE")
	}

	if os.Getenv("VOLC_AK") != "" {
		BaseConfInfo.VolcAK = os.Getenv("VOLC_AK")
	}

	if os.Getenv("VOLC_SK") != "" {
		BaseConfInfo.VolcSK = os.Getenv("VOLC_SK")
	}

	if os.Getenv("DB_TYPE") != "" {
		BaseConfInfo.DBType = os.Getenv("DB_TYPE")
	}

	if os.Getenv("DB_CONF") != "" {
		BaseConfInfo.DBConf = os.Getenv("DB_CONF")
	}

	if os.Getenv("ALLOWED_USER_IDS") != "" {
		BaseConfInfo.AllowedUserIds = make(map[string]bool)
		*allowedUserIds = os.Getenv("ALLOWED_USER_IDS")
	}

	if os.Getenv("ALLOWED_GROUP_IDS") != "" {
		BaseConfInfo.AllowedGroupIds = make(map[string]bool)
		*allowedGroupIds = os.Getenv("ALLOWED_GROUP_IDS")
	}
	if os.Getenv("ADMIN_USER_IDS") != "" {
		BaseConfInfo.AdminUserIds = make(map[string]bool)
		*adminUserIds = os.Getenv("ADMIN_USER_IDS")
	}

	if os.Getenv("LLM_PROXY") != "" {
		BaseConfInfo.LLMProxy = os.Getenv("LLM_PROXY")
	}

	if os.Getenv("ROBOT_PROXY") != "" {
		BaseConfInfo.RobotProxy = os.Getenv("ROBOT_PROXY")
	}

	if os.Getenv("LANG") != "" {
		BaseConfInfo.Lang = os.Getenv("LANG")
	}

	if os.Getenv("TOKEN_PER_USER") != "" {
		BaseConfInfo.TokenPerUser, _ = strconv.Atoi(os.Getenv("TOKEN_PER_USER"))
	}

	if os.Getenv("MAX_USER_CHAT") != "" {
		BaseConfInfo.MaxUserChat, _ = strconv.Atoi(os.Getenv("MAX_USER_CHAT"))
	}

	if os.Getenv("HTTP_HOST") != "" {
		BaseConfInfo.HTTPHost = os.Getenv("HTTP_HOST")
	}

	if os.Getenv("ENABLE_WEBHOOK") != "" {
		BaseConfInfo.EnableWebhook = os.Getenv("ENABLE_WEBHOOK") == "true"
	}

	if os.Getenv("WEBHOOK_PAYLOAD_MB") != "" {
		BaseConfInfo.WebhookPayloadMB, _ = strconv.Atoi(os.Getenv("WEBHOOK_PAYLOAD_MB"))
	}

	if os.Getenv("USE_TOOLS") != "" {
		BaseConfInfo.UseTools = os.Getenv("USE_TOOLS") == "true"
	}

	if os.Getenv("OPENAI_TOKEN") != "" {
		BaseConfInfo.OpenAIToken = os.Getenv("OPENAI_TOKEN")
	}

	if os.Getenv("GEMINI_TOKEN") != "" {
		BaseConfInfo.GeminiToken = os.Getenv("GEMINI_TOKEN")
	}

	if os.Getenv("VOL_TOKEN") != "" {
		BaseConfInfo.VolToken = os.Getenv("VOL_TOKEN")
	}

	if os.Getenv("ALIYUN_TOKEN") != "" {
		BaseConfInfo.AliyunToken = os.Getenv("ALIYUN_TOKEN")
	}

	if os.Getenv("ERNIE_AK") != "" {
		BaseConfInfo.ErnieAK = os.Getenv("ERNIE_AK")
	}

	if os.Getenv("ERNIE_SK") != "" {
		BaseConfInfo.ErnieSK = os.Getenv("ERNIE_SK")
	}

	if os.Getenv("MAX_QA_PAIR") != "" {
		BaseConfInfo.MaxQAPair, _ = strconv.Atoi(os.Getenv("MAX_QA_PAIR"))
	}

	if os.Getenv("CHARACTER") != "" {
		BaseConfInfo.Character = os.Getenv("CHARACTER")
	}

	if os.Getenv("CRT_FILE") != "" {
		BaseConfInfo.CrtFile = os.Getenv("CRT_FILE")
	}

	if os.Getenv("KEY_FILE") != "" {
		BaseConfInfo.KeyFile = os.Getenv("KEY_FILE")
	}

	if os.Getenv("CA_FILE") != "" {
		BaseConfInfo.CaFile = os.Getenv("CA_FILE")
	}

	if os.Getenv("MEDIA_TYPE") != "" {
		BaseConfInfo.MediaType = os.Getenv("MEDIA_TYPE")
	}

	if os.Getenv("SMART_MODE") != "" {
		BaseConfInfo.SmartMode = os.Getenv("SMART_MODE") == "true"
	}

	if os.Getenv("CONTEXT_EXPIRE_TIME") != "" {
		BaseConfInfo.ContextExpireTime, _ = strconv.Atoi(os.Getenv("CONTEXT_EXPIRE_TIME"))
	}

	if os.Getenv("ENABLE_AUTO_COMPRESS") != "" {
		BaseConfInfo.EnableAutoCompress = os.Getenv("ENABLE_AUTO_COMPRESS") == "true"
	}

	if os.Getenv("COMPRESS_THRESHOLD") != "" {
		BaseConfInfo.CompressThreshold, _ = strconv.Atoi(os.Getenv("COMPRESS_THRESHOLD"))
	}

	if os.Getenv("COMPRESS_KEEP_PAIRS") != "" {
		BaseConfInfo.CompressKeepPairs, _ = strconv.Atoi(os.Getenv("COMPRESS_KEEP_PAIRS"))
	}

	if v := os.Getenv("ENABLE_MEMORY"); v != "" {
		BaseConfInfo.EnableMemory = v != "false"
	}
	if os.Getenv("MEMORY_MAX_COUNT") != "" {
		BaseConfInfo.MemoryMaxCount, _ = strconv.Atoi(os.Getenv("MEMORY_MAX_COUNT"))
	}
	if os.Getenv("MEMORY_INTERVAL") != "" {
		BaseConfInfo.MemoryInterval, _ = strconv.Atoi(os.Getenv("MEMORY_INTERVAL"))
	}
	if v := os.Getenv("ENABLE_TYPING"); v != "" {
		BaseConfInfo.EnableTyping = v != "false"
	}
	if v := os.Getenv("ENABLE_REACTION"); v != "" {
		BaseConfInfo.EnableReaction = v != "false"
	}
	if v := os.Getenv("ENABLE_FAILOVER"); v != "" {
		BaseConfInfo.EnableFailover = v != "false"
	}
	if os.Getenv("FAILOVER_PROVIDERS") != "" {
		BaseConfInfo.FailoverProviders = os.Getenv("FAILOVER_PROVIDERS")
	}
	if os.Getenv("UTILITY_TYPE") != "" {
		BaseConfInfo.UtilityType = os.Getenv("UTILITY_TYPE")
	}
	if os.Getenv("UTILITY_MODEL") != "" {
		BaseConfInfo.UtilityModel = os.Getenv("UTILITY_MODEL")
	}

	if os.Getenv("POWERED") != "" {
		BaseConfInfo.Powered = os.Getenv("POWERED")
	}

	if os.Getenv("SEND_MCP_RES") != "" {
		BaseConfInfo.SendMcpRes = os.Getenv("SEND_MCP_RES") == "true"
	}

	if os.Getenv("DEFAULT_MODEL") != "" {
		BaseConfInfo.DefaultModel = os.Getenv("DEFAULT_MODEL")
	}

	if os.Getenv("LLM_RETRY_TIMES") != "" {
		BaseConfInfo.LLMRetryTimes, _ = strconv.Atoi(os.Getenv("LLM_RETRY_TIMES"))
	}

	if os.Getenv("LLM_RETRY_INTERVAL") != "" {
		BaseConfInfo.LLMRetryInterval, _ = strconv.Atoi(os.Getenv("LLM_RETRY_INTERVAL"))
	}

	if os.Getenv("LLM_OPTION_PARAM") != "" {
		BaseConfInfo.LLMOptionParam = os.Getenv("LLM_OPTION_PARAM") == "true"
	}

	if os.Getenv("IMAGE_PATH") != "" {
		BaseConfInfo.ImagePath = os.Getenv("IMAGE_PATH")
	}

	if os.Getenv("MEDIA_RETENTION_DAYS") != "" {
		BaseConfInfo.MediaRetentionDays, _ = strconv.Atoi(os.Getenv("MEDIA_RETENTION_DAYS"))
	}

	if os.Getenv("IS_STREAMING") != "" {
		BaseConfInfo.IsStreaming = os.Getenv("IS_STREAMING") == "true"
	}

	if os.Getenv("TASK_AUTO_APPROVE") != "" {
		BaseConfInfo.TaskAutoApprove = os.Getenv("TASK_AUTO_APPROVE") == "true"
	}

	if os.Getenv("TASK_MAX_EXECUTION_LOOPS") != "" {
		if loops, err := strconv.Atoi(os.Getenv("TASK_MAX_EXECUTION_LOOPS")); err == nil {
			BaseConfInfo.TaskMaxExecLoops = loops
		}
	}

	if os.Getenv("SEND_MCP_MEDIA_TO_LLM") != "" {
		BaseConfInfo.SendMcpMediaToLLM = os.Getenv("SEND_MCP_MEDIA_TO_LLM") == "true"
	}
}

func GetAbsPath(relPath string) string {
	exe, err := os.Executable()
	if err != nil {
		logger.Error("Failed to get executable path", "err", err)
		return ""
	}
	dir := filepath.Dir(exe)
	return filepath.Join(dir, relPath)
}

func loadConf() bool {
	// An explicit environment file has the same precedence as -conf.
	if strings.TrimSpace(os.Getenv("CONFIG")) != "" {
		return false
	}
	m := make(map[string]string)
	for _, part := range os.Args {
		if strings.HasPrefix(part, "-") {
			kv := strings.SplitN(part[1:], "=", 2)
			if len(kv) == 2 {
				m[kv[0]] = kv[1]
			}
		}
	}

	if !(len(m) == 0 || (len(m) == 1 && (m["bot_name"] != "" || m["http_host"] != "")) ||
		(len(m) == 2 && m["bot_name"] != "" && m["http_host"] != "")) {
		return false
	}

	// an explicit -conf file replaces the implicit persisted config entirely
	if _, ok := m["conf"]; ok {
		return false
	}

	data, err := os.ReadFile(getSaveConf(m))
	if err != nil {
		return false
	}

	err = json.Unmarshal(data, &AllConf)
	if err != nil {
		logger.Error("Failed to parse config file", "err", err)
		return false
	}

	hasNewField := false

	applyLegacyConfKeys(AllConf["base"].(map[string]interface{}))
	newField, err := TransferMapToConf(AllConf["base"].(map[string]interface{}), BaseConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to base conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["audio"].(map[string]interface{}), AudioConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to audio conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["llm"].(map[string]interface{}), LLMConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to llm conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["photo"].(map[string]interface{}), PhotoConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to photo conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["rag"].(map[string]interface{}), RagConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to rag conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["video"].(map[string]interface{}), VideoConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to video conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["register"].(map[string]interface{}), RegisterConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to register conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	newField, err = TransferMapToConf(AllConf["tools"].(map[string]interface{}), ToolsConfInfo)
	if err != nil {
		logger.Error("Failed to transfer map to tools conf", "err", err)
		return false
	}
	hasNewField = hasNewField || newField

	// New fields were added to the config structs but are missing from the
	// persisted file. Re-write the file so the new fields are stored with their
	// default values, without altering any existing (old) values.
	if hasNewField {
		SaveConf()
	}

	return true
}

// saveConfMutex serializes config file writes: concurrent callers must not
// interleave partial JSON into the persisted file.
var saveConfMutex sync.Mutex

func SaveConf() {
	saveConfMutex.Lock()
	defer saveConfMutex.Unlock()

	AllConf["base"] = BaseConfInfo
	AllConf["audio"] = AudioConfInfo
	AllConf["llm"] = LLMConfInfo
	AllConf["photo"] = PhotoConfInfo
	AllConf["rag"] = RagConfInfo
	AllConf["video"] = VideoConfInfo
	AllConf["register"] = RegisterConfInfo
	AllConf["tools"] = ToolsConfInfo

	fileName := getSaveConf(map[string]string{
		"bot_name":  BaseConfInfo.BotName,
		"http_host": BaseConfInfo.HTTPHost,
	})

	confData, err := json.Marshal(AllConf)
	if err != nil {
		logger.Error("Failed to marshal config data", "err", err)
		return
	}

	err = os.WriteFile(fileName, confData, 0644)
	if err != nil {
		logger.Error("Failed to write config file", "err", err)
		return
	}

}

func getSaveConf(m map[string]string) string {
	botName := m["bot_name"]
	if botName == "" {
		botName = "MuseBot"
	}

	httpHost := m["http_host"]
	if httpHost == "" {
		httpHost = ":36060"
	}
	httpHost = NormalizeHTTP(httpHost)

	hash := md5.Sum([]byte(httpHost))
	md5Str := hex.EncodeToString(hash[:])
	return GetAbsPath(botName + md5Str + ".json")
}

func NormalizeHTTP(addr string) string {
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	if !strings.HasPrefix(addr, "http://") {
		addr = "http://" + addr
	}
	return addr
}

// applyLegacyConfKeys renames config keys that were misspelled in older
// versions to their current names, so config files written before the fix
// keep working. Only applied when the current name is absent.
func applyLegacyConfKeys(m map[string]interface{}) {
	if _, ok := m["max_qa_pair"]; !ok {
		if v, ok := m["max_qa_pari"]; ok {
			m["max_qa_pair"] = v
			delete(m, "max_qa_pari")
		}
	}
}

// TransferMapToConf unmarshals the persisted config map m into conf. Values
// present in m always win, so existing (old) config is never changed. It also
// reports whether conf contains fields that are absent from m — i.e. fields
// newly added to the struct since the config file was last written — so the
// caller can re-persist the config file to include them.
func TransferMapToConf(m map[string]interface{}, conf interface{}) (bool, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return false, err
	}

	if err = json.Unmarshal(data, conf); err != nil {
		return false, err
	}

	// Marshal conf back to a map to obtain the full set of current fields, then
	// detect any that the persisted map is missing.
	confData, err := json.Marshal(conf)
	if err != nil {
		return false, err
	}

	confMap := make(map[string]interface{})
	if err = json.Unmarshal(confData, &confMap); err != nil {
		return false, err
	}

	hasNewField := false
	for key := range confMap {
		if _, ok := m[key]; !ok {
			hasNewField = true
			break
		}
	}

	return hasNewField, nil
}
