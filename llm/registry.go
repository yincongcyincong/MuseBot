package llm

import (
	"context"
	"fmt"

	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type Recognizer func(ctx context.Context, audioContent []byte) (string, int, error)

var recognizers = map[string]Recognizer{}

func RegisterRecognizer(name string, r Recognizer) {
	if name == "" {
		panic("llm: RegisterRecognizer called with empty name")
	}
	if r == nil {
		panic("llm: RegisterRecognizer called with nil recognizer: " + name)
	}
	recognizers[name] = r
}

func RecognizeAudio(ctx context.Context, audioContent []byte) (string, int, error) {
	t := utils.GetRecType(db.GetCtxUserInfo(ctx).LLMConfigRaw)
	r, ok := recognizers[t]
	if !ok {
		logger.WarnCtx(ctx, "no recognizer registered for type", "type", t)
		return "", param.AudioTokenUsage, fmt.Errorf("no recognizer registered for type %q", t)
	}
	return r(ctx, audioContent)
}

var chatClients = map[string]func() LLMClient{}

func RegisterChatClient(name string, newClient func() LLMClient) {
	if name == "" {
		panic("llm: RegisterChatClient called with empty name")
	}
	if newClient == nil {
		panic("llm: RegisterChatClient called with nil constructor: " + name)
	}
	chatClients[name] = newClient
}

func NewChatClient(ctx context.Context) LLMClient {
	if newClient, ok := chatClients[utils.GetTxtType(db.GetCtxUserInfo(ctx).LLMConfigRaw)]; ok {
		return newClient()
	}
	return &OpenAIReq{}
}
