package conf

import (
	"flag"
	"strings"
)

type LLMConf struct {
	FrequencyPenalty float64  `json:"frequency_penalty"`
	MaxTokens        int      `json:"max_tokens"`
	PresencePenalty  float64  `json:"presence_penalty"`
	Temperature      float64  `json:"temperature"`
	TopP             float64  `json:"top_p"`
	Stop             []string `json:"stop"`
	LogProbs         bool     `json:"log_probs"`
	TopLogProbs      int      `json:"top_log_probs"`

	stop string
}

var (
	LLMConfInfo = new(LLMConf)
)

func InitLLMConf() {
	flag.Float64Var(&LLMConfInfo.FrequencyPenalty, "frequency_penalty", 0.0, "frequency penalty")
	flag.IntVar(&LLMConfInfo.MaxTokens, "max_tokens", 2048, "maximum number of tokens")
	flag.Float64Var(&LLMConfInfo.PresencePenalty, "presence_penalty", 0.0, "presence penalty")
	flag.Float64Var(&LLMConfInfo.Temperature, "temperature", 0.7, "temperature")
	flag.Float64Var(&LLMConfInfo.TopP, "top_p", 0.9, "top p")
	flag.BoolVar(&LLMConfInfo.LogProbs, "log_probs", false, "log probs")
	flag.IntVar(&LLMConfInfo.TopLogProbs, "top_log_probs", 0, "number of top log probs to return")

	flag.StringVar(&LLMConfInfo.stop, "stop", "", "stop sequence")
}

func EnvLLMConf() {
	envFloat(&LLMConfInfo.FrequencyPenalty, "FREQUENCY_PENALTY")
	envInt(&LLMConfInfo.MaxTokens, "MAX_TOKENS")
	envFloat(&LLMConfInfo.PresencePenalty, "PRESENCE_PENALTY")
	envFloat(&LLMConfInfo.Temperature, "TEMPERATURE")
	envFloat(&LLMConfInfo.TopP, "TOP_P")
	envString(&LLMConfInfo.stop, "STOP")
	envBool(&LLMConfInfo.LogProbs, "LOG_PROBS")
	envInt(&LLMConfInfo.TopLogProbs, "TOP_LOG_PROBS")

	if LLMConfInfo.stop != "" {
		LLMConfInfo.Stop = nil
		for _, s := range strings.Split(LLMConfInfo.stop, ",") {
			if s != "" {
				LLMConfInfo.Stop = append(LLMConfInfo.Stop, s)
			}
		}
	}
}
