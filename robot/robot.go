package robot

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	cron "github.com/robfig/cron/v3"
	"github.com/sashabaranov/go-openai"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/llm"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/rag"
	"github.com/yincongcyincong/MuseBot/taskflow"
	"github.com/yincongcyincong/MuseBot/utils"
)

const (
	AudioMsgLen = 600
)

var (
	smartModeReg = regexp.MustCompile(`\{\s*(?:"cron"\s*:\s*".*?"\s*,\s*"prompt"\s*:\s*".*?"\s*,\s*)?"command"\s*:\s*".*?"\s*\}`)
	Cron         *cron.Cron
)

type MsgChan struct {
	NormalMessageChan chan *param.MsgInfo
	StrMessageChan    chan string
}

type RobotController struct {
	Cancel context.CancelFunc
}

type RobotInfo struct {
	Ctx    context.Context
	Cancel context.CancelFunc
	Robot  Robot

	// turnFailed marks the current LLM turn as failed so the runLLM wrapper
	// reports the error reaction; written only by ExecLLM's goroutine.
	turnFailed bool

	// concurrent-chat slot accounting: TalkingPreCheck acquires one slot per
	// turn; async flows (runLLM, sendMultiAgent) defer the release until the
	// turn actually completes instead of when the callback returns
	chatSlotAcquired bool
	chatSlotReleased bool
	chatSlotDeferred bool

	cs *param.ContextState
}

var (
	RobotControl  = new(RobotController)
	TencentMsgMap sync.Map
)

type TencentWechatMessage struct {
	Msg       string
	Status    int
	StartTime time.Time
}

type outgoingMessage struct {
	chatID   string
	text     string
	replyTo  string
	mode     string
	keyboard *tgbotapi.InlineKeyboardMarkup
}

type Robot interface {
	platform() string
	messageIDs() (chatID, msgID, userID string)
	sendReply(context.Context, outgoingMessage) string

	checkValid() bool
	getMsgContent() string
	getUserName() string
	getPerMsgLen() int
	getCommand() string
	setCommand(command string)
	getPrompt() string
	setPrompt(prompt string)
	getImage() []byte
	setImage(image []byte)
	getDoc() *param.DocInfo
	setDoc(doc *param.DocInfo)

	requestLLM(content string)
	executeLLM()
	sendChatMessage()
	sendImg()
	sendVideo()
	sendVoiceContent(voiceContent []byte, duration int) error
	sendMedia(media []byte, contentType, sType string) error
}

// baseRobot carries the per-message state shared by every platform robot.
// Platforms embed it and keep only the accessors whose source field differs
// (e.g. getPerMsgLen, or getUserName on Web).
type baseRobot struct {
	Command      string
	Prompt       string
	UserName     string
	ImageContent []byte
	DocContent   *param.DocInfo
	AudioContent []byte
}

func (b *baseRobot) setCommand(command string) { b.Command = command }
func (b *baseRobot) getCommand() string        { return b.Command }
func (b *baseRobot) setPrompt(prompt string)   { b.Prompt = prompt }
func (b *baseRobot) getPrompt() string         { return b.Prompt }
func (b *baseRobot) getUserName() string       { return b.UserName }
func (b *baseRobot) getImage() []byte          { return b.ImageContent }
func (b *baseRobot) setImage(image []byte)     { b.ImageContent = image }
func (b *baseRobot) getDoc() *param.DocInfo    { return b.DocContent }
func (b *baseRobot) setDoc(doc *param.DocInfo) { b.DocContent = doc }

// mediaKind selects which generation flow generateMedia runs.
type mediaKind int

const (
	mediaImage mediaKind = iota
	mediaVideo
)

// generateMedia is the shared /photo and /video flow: validate the prompt, fall
// back to the latest chat image for edit_photo, create the media, send it via
// robot.sendMedia and save the record. Platform wrappers keep their own
// pre-checks (feature gates, thinking message, prompt rewrite) around this.
func (r *RobotInfo) generateMedia(robot Robot, m mediaKind) {
	chatId, msgId, _ := r.GetChatIdAndMsgIdAndUserID()

	emptyKey := "photo_empty_content"
	if m == mediaVideo {
		emptyKey = "video_empty_content"
	}
	prompt := strings.TrimSpace(robot.getPrompt())
	if prompt == "" {
		logger.WarnCtx(r.Ctx, "prompt is empty")
		r.SendMsg(chatId, i18n.GetMessage(emptyKey, nil), msgId, tgbotapi.ModeMarkdown, nil)
		return
	}

	lastImageContent := robot.getImage()
	var err error
	if m == mediaImage && len(lastImageContent) == 0 && strings.Contains(robot.getCommand(), "edit_photo") {
		lastImageContent, err = r.GetLastImageContent()
		if err != nil {
			logger.WarnCtx(r.Ctx, "get last image record fail", "err", err)
		}
	}

	var content []byte
	var totalToken int
	if m == mediaImage {
		content, totalToken, err = r.CreatePhoto(prompt, lastImageContent)
	} else {
		content, totalToken, err = r.CreateVideo(prompt, lastImageContent)
	}
	if err != nil {
		logger.WarnCtx(r.Ctx, "generate media fail", "err", err)
		r.SendMsg(chatId, err.Error(), msgId, tgbotapi.ModeMarkdown, nil)
		return
	}

	contentType, sType, recordType := utils.DetectImageFormat(content), "image", param.ImageRecordType
	if m == mediaVideo {
		contentType, sType, recordType = utils.DetectVideoMimeType(content), "video", param.VideoRecordType
	}
	if err = robot.sendMedia(content, contentType, sType); err != nil {
		logger.WarnCtx(r.Ctx, "send media fail", "err", err)
		r.SendMsg(chatId, err.Error(), msgId, tgbotapi.ModeMarkdown, nil)
		return
	}

	r.saveRecord(content, lastImageContent, recordType, totalToken)
}

// runLLM builds the response channel, then runs the LLM request and the reply
// pump in the background. streaming opts into the streaming channel when
// IsStreaming is enabled; audioFormat is the voice format HandleUpdate renders.
func (r *RobotInfo) runLLM(robot Robot, audioFormat string, streaming bool) {
	var msgChan *MsgChan
	if streaming && conf.BaseConfInfo.IsStreaming {
		msgChan = &MsgChan{
			StrMessageChan: make(chan string),
		}
	} else {
		msgChan = &MsgChan{
			NormalMessageChan: make(chan *param.MsgInfo),
		}
	}

	stop := r.startTurnSignals()
	// the turn outlives the TalkingPreCheck callback; release the chat slot
	// when the LLM exchange finishes
	r.deferChatSlotRelease()

	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		r.HandleUpdate(msgChan, audioFormat)
	}()
	go func() {
		defer r.releaseChatSlot()
		r.ExecLLM(robot.getPrompt(), msgChan)
		r.finishTurnSignals(stop, r.turnFailed)
	}()
	// every message owns a 30-minute ctx (NewRobot); release it once the reply
	// pump has drained the channels — nothing ever called Cancel before, so
	// every message leaked its ctx and timer until the timeout fired
	go func() {
		<-consumerDone
		r.releaseChatSlot()
		r.Cancel()
	}()
}

type StreamRobot interface {
	sendTextStream(messageChan *MsgChan)
}

type botOption func(r *RobotInfo)

func NewRobot(options ...botOption) *RobotInfo {
	r := new(RobotInfo)
	r.cs = new(param.ContextState)
	r.cs.UseRecord = true
	for _, o := range options {
		o(r)
	}

	if r.Ctx == nil {
		r.Ctx = context.Background()
	}

	ctx, cancel := context.WithTimeout(r.Ctx, 30*time.Minute)

	if ctx.Value("bot_name") == nil {
		ctx = context.WithValue(ctx, "bot_name", conf.BaseConfInfo.BotName)
	}
	if ctx.Value("log_id") == nil {
		ctx = context.WithValue(ctx, "log_id", uuid.New().String())
	}

	r.Ctx = ctx
	r.Cancel = cancel
	return r
}

func (r *RobotInfo) Exec() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()

	if !r.cs.SkipCheck && !r.checkUserAllow(userId) && !r.checkGroupAllow(chatId) {
		logger.WarnCtx(r.Ctx, "user/group not allow to use this bot", "userID", userId, "chat", chatId)
		r.SendMsg(chatId, i18n.GetMessage("valid_user_group", nil),
			msgId, tgbotapi.ModeMarkdown, nil)
		return
	}

	if r.AddUserInfo() && r.Robot.checkValid() {
		r.ackDocument()
		if r.smartMode() {
			r.Robot.requestLLM(r.Robot.getMsgContent())
		}
	}
}

// ackDocument logs every received document and replies immediately so the
// user feels the document arrived; the LLM handles it automatically right
// after (a lone document is analyzed, a document with text answers it).
func (r *RobotInfo) ackDocument() {
	doc := r.Robot.getDoc()
	if doc == nil {
		return
	}

	chatId, msgId, _ := r.GetChatIdAndMsgIdAndUserID()
	logger.InfoCtx(r.Ctx, "receive document",
		"platform", r.GetPlatform(), "chatId", chatId,
		"fileName", doc.FileName, "size", len(doc.Content))

	r.SendMsg(chatId, i18n.GetMessage("doc_received_hint",
		map[string]interface{}{"file_name": doc.FileName}), msgId, "", nil)
}

func (r *RobotInfo) AddUserInfo() bool {
	_, _, userId := r.GetChatIdAndMsgIdAndUserID()
	userInfo, err := db.GetUserByID(userId)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "addUserInfo GetUserByID err", "err", err)
		return false
	}

	if userInfo == nil || userInfo.ID == 0 {
		lastType, lastModel := db.GetLastSuccessLLMConf()
		_, err = db.InsertUser(userId, utils.GetDefaultLLMConfig(lastType, lastModel))
		if err != nil {
			logger.ErrorCtx(r.Ctx, "insert user fail", "userID", userId, "err", err)
			return false
		}

		userInfo, err = db.GetUserByID(userId)
		if err != nil || userInfo == nil {
			logger.ErrorCtx(r.Ctx, "addUserInfo GetUserByID err", "err", err)
			return false
		}
	}

	if userInfo.LLMConfigRaw == nil {
		userInfo.LLMConfigRaw = new(param.LLMConfig)
	}

	r.Ctx = context.WithValue(r.Ctx, "user_info", userInfo)
	return true

}

func (r *RobotInfo) GetChatIdAndMsgIdAndUserID() (string, string, string) {
	if r.Robot == nil {
		return "", "", ""
	}
	return r.Robot.messageIDs()
}

// GetPlatform scopes chat IDs to their platform when storing media.
func (r *RobotInfo) GetPlatform() string {
	if r.Robot == nil {
		return "unknown"
	}
	return r.Robot.platform()
}

// mediaFolder is the per-conversation folder under data/media/ holding the
// images and documents exchanged in this chat.
func (r *RobotInfo) mediaFolder() string {
	chatId, _, _ := r.GetChatIdAndMsgIdAndUserID()
	return r.GetPlatform() + "_" + utils.SanitizeChatId(chatId)
}

func (r *RobotInfo) SendMsg(chatId string, msgContent string, replyToMessageID string,
	mode string, inlineKeyboard *tgbotapi.InlineKeyboardMarkup) string {
	if r.Robot == nil {
		return ""
	}
	return r.Robot.sendReply(r.Ctx, outgoingMessage{
		chatID:   chatId,
		text:     msgContent,
		replyTo:  replyToMessageID,
		mode:     mode,
		keyboard: inlineKeyboard,
	})
}

func WithCtx(ctx context.Context) func(*RobotInfo) {
	return func(r *RobotInfo) {
		if ctx != nil {
			r.Ctx = ctx
		}
	}
}

func WithRobot(robot Robot) func(*RobotInfo) {
	return func(r *RobotInfo) {
		r.Robot = robot
	}
}

func WithContext(ctx context.Context) func(*RobotInfo) {
	return func(r *RobotInfo) {
		r.Ctx = ctx
	}
}

func WithSkipCheck(skipCheck bool) func(*RobotInfo) {
	return func(r *RobotInfo) {
		r.cs.SkipCheck = skipCheck
	}
}

func WithUseRecord(userRecord bool) func(*RobotInfo) {
	return func(r *RobotInfo) {
		r.cs.UseRecord = userRecord
	}
}

func StartRobot() {
	ctx, cancel := context.WithCancel(context.Background())
	RobotControl.Cancel = cancel
	ctx = context.WithValue(ctx, "bot_name", conf.BaseConfInfo.BotName)

	startChannels(ctx)
}

// checkUserAllow check use can use telegram bot or not
func (r *RobotInfo) checkUserAllow(userId string) bool {
	if len(conf.BaseConfInfo.AllowedUserIds) == 0 {
		return true
	}
	if conf.BaseConfInfo.AllowedUserIds["0"] {
		return false
	}

	_, ok := conf.BaseConfInfo.AllowedUserIds[userId]
	return ok
}

func (r *RobotInfo) checkGroupAllow(chatId string) bool {

	if len(conf.BaseConfInfo.AllowedGroupIds) == 0 {
		return true
	}
	if conf.BaseConfInfo.AllowedGroupIds["0"] {
		return false
	}
	if _, ok := conf.BaseConfInfo.AllowedGroupIds[chatId]; ok {
		return true
	}

	return false
}

// checkUserTokenExceed check use token exceeded
func (r *RobotInfo) checkUserTokenExceed(chatId string, msgId string, userId string) bool {
	if conf.BaseConfInfo.TokenPerUser <= 0 {
		return false
	}

	userInfo, err := db.GetUserByID(userId)
	if err != nil {
		logger.WarnCtx(r.Ctx, "get user info fail", "err", err)
		return false
	}

	if userInfo.Token >= userInfo.AvailToken {
		tpl := i18n.GetMessage("token_exceed", nil)
		content := fmt.Sprintf(tpl, userInfo.Token, userInfo.AvailToken-userInfo.Token, userInfo.AvailToken)
		r.SendMsg(chatId, content, msgId, tgbotapi.ModeMarkdown, nil)
		return true
	}

	return false
}

func (r *RobotInfo) GetAudioContent(audioContent []byte) (string, error) {
	llmConf := db.GetCtxUserInfo(r.Ctx).LLMConfigRaw
	t := utils.GetRecType(llmConf)
	logger.InfoCtx(r.Ctx, "recognize audio", "type", t, "model", utils.GetUsingRecModel(t, llmConf.RecModel))
	answer, token, err := llm.RecognizeAudio(r.Ctx, audioContent)
	if err != nil {
		return "", err
	}

	_, _, userId := r.GetChatIdAndMsgIdAndUserID()
	err = db.AddRecordToken(r.Ctx, r.cs.RecordID, userId, token)
	if err != nil {
		logger.WarnCtx(r.Ctx, "addRecordToken err", "err", err)
	}
	err = db.AddRecordContent(r.cs.RecordID, fmt.Sprintf("data:audio/%s;base64,%s", utils.DetectAudioFormat(audioContent), base64.StdEncoding.EncodeToString(audioContent)))
	if err != nil {
		logger.WarnCtx(r.Ctx, "AddRecordContent err", "err", err)
	}

	// the transcript is valid; persisting it is best-effort and its failures
	// are logged above — returning them here made callers drop the transcript
	// and echo a raw DB error at the user
	return answer, nil
}

func (r *RobotInfo) GetLastImageContent() ([]byte, error) {
	_, _, userID := r.GetChatIdAndMsgIdAndUserID()
	imageInfo, err := db.GetLastImageRecord(userID)
	if err != nil {
		logger.WarnCtx(r.Ctx, "get last image content fail", "err", err)
		return nil, err
	}
	if imageInfo == nil {
		return nil, nil
	}

	return utils.DecodeStoredImage(imageInfo.Answer)
}

func (r *RobotInfo) TalkingPreCheck(f func()) {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()

	if r.checkUserTokenExceed(chatId, msgId, userId) {
		logger.WarnCtx(r.Ctx, "user token exceed", "userID", userId)
		return
	}

	// check user chat exceed max count; a rejected check does not increment
	// the counter, so it must not decrement it either
	if utils.CheckUserChatExceed(userId) {
		r.SendMsg(chatId, i18n.GetMessage("chat_exceed", nil),
			msgId, tgbotapi.ModeMarkdown, nil)
		return
	}

	r.chatSlotAcquired = true
	f()

	// synchronous f() bodies are done here; async paths (runLLM,
	// sendMultiAgent) marked the slot deferred and release it when the
	// turn completes
	if !r.chatSlotDeferred {
		r.releaseChatSlot()
		// the synchronous turn is fully done: release the message ctx now
		// instead of letting its 30-minute timer run out on its own
		r.Cancel()
	}
}

// deferChatSlotRelease hands the chat-slot release over to the turn's
// completion goroutine, for flows that outlive the TalkingPreCheck callback
func (r *RobotInfo) deferChatSlotRelease() {
	if r.chatSlotAcquired && !r.chatSlotReleased {
		r.chatSlotDeferred = true
	}
}

// releaseChatSlot gives back one concurrent-chat slot; safe to call multiple
// times and from flows that never acquired a slot (cron replays)
func (r *RobotInfo) releaseChatSlot() {
	if !r.chatSlotAcquired || r.chatSlotReleased {
		return
	}
	r.chatSlotReleased = true
	_, _, userId := r.GetChatIdAndMsgIdAndUserID()
	utils.DecreaseUserChat(userId)
}

type RobotModel struct {
	TxtType    string
	ImgType    string
	VideoType  string
	TxtModel   string
	ImgModel   string
	VideoModel string
	RecType    string
	RecModel   string
	TTSType    string
	TTSModel   string
}

func (r *RobotInfo) handleModelUpdate(rm *RobotModel) {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()

	userInfo := db.GetCtxUserInfo(r.Ctx)
	if userInfo != nil && userInfo.ID != 0 {
		llmConf := userInfo.LLMConfigRaw
		if llmConf == nil {
			llmConf = &param.LLMConfig{}
		}
		if rm.TxtType != "" {
			if llmConf.TxtType != rm.TxtType {
				// keep txt_model matching the new type so the stored pair stays valid
				llmConf.TxtModel = utils.GetTxtModel(rm.TxtType)
			}
			llmConf.TxtType = rm.TxtType
		}
		if rm.ImgType != "" {
			llmConf.ImgType = rm.ImgType
		}
		if rm.VideoType != "" {
			llmConf.VideoType = rm.VideoType
		}
		if rm.TxtModel != "" {
			llmConf.TxtModel = rm.TxtModel
		}
		if rm.ImgModel != "" {
			llmConf.ImgModel = rm.ImgModel
		}
		if rm.VideoModel != "" {
			llmConf.VideoModel = rm.VideoModel
		}
		if rm.RecType != "" {
			llmConf.RecType = rm.RecType
		}
		if rm.RecModel != "" {
			llmConf.RecModel = rm.RecModel
		}
		if rm.TTSType != "" {
			llmConf.TTSType = rm.TTSType
		}
		if rm.TTSModel != "" {
			llmConf.TTSModel = rm.TTSModel
		}

		mode, _ := json.Marshal(llmConf)

		err := db.UpdateUserLLMConfig(userId, string(mode))
		if err != nil {
			logger.WarnCtx(r.Ctx, "update user fail", "userID", userId, "err", err)
			r.SendMsg(chatId, i18n.GetMessage("set_mode", nil),
				msgId, tgbotapi.ModeMarkdown, nil)
			return
		}
	}

	totalContent := i18n.GetMessage("mode_choose", nil) + r.Robot.getPrompt()
	r.SendMsg(chatId, totalContent, msgId, "", nil)
}

// ParseCommand extracts command and arguments like /photo xxx
func ParseCommand(prompt string) (command string, args string) {
	prompt = strings.TrimSpace(prompt)
	if len(prompt) == 0 || (prompt[0] != '/' && prompt[0] != '$') {
		return "", prompt
	}
	parts := strings.SplitN(prompt, " ", 2)
	command = parts[0]
	if len(parts) > 1 {
		args = parts[1]
	}
	return command, args
}

// Strip exactly one prefix for matching. Callbacks still receive the original command.
func commandName(cmd string) string {
	if len(cmd) > 0 && (cmd[0] == '/' || cmd[0] == '$') {
		return cmd[1:]
	}
	return cmd
}

func (r *RobotInfo) ExecCmd(cmd string, defaultFunc func(), modeFunc func(string), typesFunc func(string)) {
	_, _, userID := r.GetChatIdAndMsgIdAndUserID()
	logger.InfoCtx(r.Ctx, "command info", "userID", userID, "cmd", cmd)

	name := commandName(cmd)
	switch name {
	case param.State:
		r.showStateInfo()
	case param.Clear:
		r.clearAllRecord()
	case param.Retry:
		r.retryLastQuestion()
	case param.Chat:
		r.Robot.sendChatMessage()
	case param.TxtType, param.PhotoType, param.VideoType, param.RecType, param.TtsType:
		if typesFunc != nil {
			typesFunc(cmd)
		} else {
			r.changeType(cmd)
		}
	case param.TxtModel, param.PhotoModel, param.VideoModel, param.RecModel, param.TtsModel:
		if modeFunc != nil {
			modeFunc(cmd)
		} else {
			r.changeModel(cmd)
		}
	case param.Photo, param.EditPhoto:
		r.Robot.sendImg()
	case param.Video:
		r.Robot.sendVideo()
	case param.Help:
		r.sendHelpInfo()
	case param.Task, param.Mcp:
		var emptyPromptFunc func()
		if t, ok := r.Robot.(*TelegramRobot); ok {
			emptyPromptFunc = t.sendForceReply(name + "_empty_content")
		}
		r.sendMultiAgent(emptyPromptFunc)
	case param.Approve, "approve":
		r.resolveTaskToolApproval(true)
	case param.Deny, "deny":
		r.resolveTaskToolApproval(false)
	case param.Mode:
		r.showMode()
	case param.CronList:
		r.cronList()
	case param.CronDel:
		r.cronDel()
	case param.CronClear:
		r.cronClear()
	default:
		// some callers (e.g. slack button handlers) have no sensible default;
		// calling a nil func here would panic the caller's goroutine
		if defaultFunc != nil {
			defaultFunc()
		}
	}
}

func (r *RobotInfo) resolveTaskToolApproval(approved bool) {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	fields := strings.Fields(r.Robot.getPrompt())
	token := ""
	if len(fields) > 0 {
		token = fields[0]
	}
	if !llm.ResolveTaskToolApproval(userId, chatId, token, approved) {
		r.SendMsg(chatId, i18n.GetMessage("task_tool_approval_missing", nil), msgId, "", nil)
		return
	}

	key := "task_tool_denied"
	if approved {
		key = "task_tool_approval_received"
	}
	r.SendMsg(chatId, i18n.GetMessage(key, nil), msgId, "", nil)
}

func (r *RobotInfo) cronList() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	crons, err := db.GetCronsByPage(1, 10, "", userId)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "get crons failed", "err", err)
		r.SendMsg(chatId, err.Error(), msgId, "", nil)
		return
	}

	txt := i18n.GetMessage("cron_list_header", nil)
	for _, c := range crons {
		txt += i18n.GetMessage("cron_list_item", map[string]interface{}{
			"id":        c.ID,
			"cron_spec": c.CronSpec,
			"prompt":    c.Prompt,
			"target":    c.TargetID,
			"group_id":  c.GroupID,
		})
	}
	r.SendMsg(chatId, txt, msgId, "", nil)

}

func (r *RobotInfo) cronDel() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	err := db.DeleteCronByCreateBy(userId, r.Robot.getPrompt())
	if err != nil {
		logger.ErrorCtx(r.Ctx, "delete cron failed", "err", err)
		r.SendMsg(chatId, err.Error(), msgId, "", nil)
		return
	}
	r.SendMsg(chatId, i18n.GetMessage("del_cron_success", nil), msgId, "", nil)
}

func (r *RobotInfo) cronClear() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	err := db.DeleteCronByCreateBy(userId, "")
	if err != nil {
		logger.ErrorCtx(r.Ctx, "clear cron failed", "err", err)
		r.SendMsg(chatId, err.Error(), msgId, "", nil)
		return
	}
	r.SendMsg(chatId, i18n.GetMessage("clear_cron_success", nil), msgId, "", nil)
}

func (r *RobotInfo) showMode() {
	chatId, msgId, _ := r.GetChatIdAndMsgIdAndUserID()
	llmConf := db.GetCtxUserInfo(r.Ctx).LLMConfigRaw
	if llmConf == nil {
		llmConf = new(param.LLMConfig)
	}
	txtType := utils.GetTxtType(llmConf)
	photoType := utils.GetImgType(llmConf)
	videoType := utils.GetVideoType(llmConf)
	recType := utils.GetRecType(llmConf)
	ttsType := utils.GetTTSType(llmConf)
	r.SendMsg(chatId, i18n.GetMessage("mode_info", map[string]interface{}{
		"txt_type":    txtType,
		"photo_type":  photoType,
		"video_type":  videoType,
		"rec_type":    recType,
		"tts_type":    ttsType,
		"txt_model":   utils.GetUsingTxtModel(txtType, llmConf.TxtModel),
		"photo_model": utils.GetUsingImgModel(photoType, llmConf.ImgModel),
		"video_model": utils.GetUsingVideoModel(videoType, llmConf.VideoModel),
		"rec_model":   utils.GetUsingRecModel(recType, llmConf.RecModel),
		"tts_model":   utils.GetUsingTTSModel(ttsType, llmConf.TTSModel),
	}), msgId, "", nil)
}

func (r *RobotInfo) ExecLLM(msgContent string, msgChan *MsgChan) {
	defer func() {
		if err := recover(); err != nil {
			logger.ErrorCtx(r.Ctx, "GetContent panic err", "err", err, "stack", string(debug.Stack()))
		}
		if msgChan.NormalMessageChan != nil {
			close(msgChan.NormalMessageChan)
		}

		if msgChan.StrMessageChan != nil {
			close(msgChan.StrMessageChan)
		}
	}()

	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	content := r.Robot.getPrompt()
	r.turnFailed = false

	// a received document joins the conversation context: with a prompt the
	// LLM answers it directly, a lone document gets analyzed automatically.
	// The wrapped prompt is written back so the record and the replayed
	// history both carry the document.
	if doc := r.Robot.getDoc(); doc != nil {
		r.saveDocRecord(doc, 0)
		docText, err := rag.ParseDocument(doc.FileName, bytes.NewReader(doc.Content))
		if err != nil {
			logger.ErrorCtx(r.Ctx, "parse document fail", "err", err)
			r.turnFailed = true
			r.SendMsg(chatId, i18n.GetMessage("doc_parse_fail",
				map[string]interface{}{"err": err.Error()}), msgId, "", nil)
			return
		}

		question := content
		if strings.TrimSpace(question) == "" {
			question = i18n.GetMessage("doc_analyze_prompt", nil)
		}
		content = i18n.GetMessage("doc_prompt", map[string]interface{}{
			"file_name": doc.FileName,
			"document":  docText,
			"question":  question,
		})
		r.Robot.setPrompt(content)
	}

	if len(content) == 0 {
		if len(r.Robot.getImage()) > 0 {
			r.saveRecord(r.Robot.getImage(), r.Robot.getImage(), param.ImageRecordType, 0)
		}
		logger.InfoCtx(r.Ctx, "content is empty")
		return
	}

	r.InsertRecord()
	perMsgLen := r.Robot.getPerMsgLen()
	if conf.AudioConfInfo.TTSType != "" {
		perMsgLen = AudioMsgLen
	}

	images := make([][]byte, 0)
	if len(r.Robot.getImage()) > 0 {
		images = append(images, r.Robot.getImage())
	}

	ragContext := ""
	if conf.RagConfInfo.Store != nil {
		ctx, cancel := context.WithTimeout(r.Ctx, 30*time.Second)
		ragContext = rag.BuildContext(ctx, content)
		cancel()
	}

	llmClient := llm.NewLLM(
		llm.WithChatId(chatId),
		llm.WithUserId(userId),
		llm.WithMsgId(msgId),
		llm.WithMessageChan(msgChan.NormalMessageChan),
		llm.WithHTTPMsgChan(msgChan.StrMessageChan),
		llm.WithContent(content),
		llm.WithRagContext(ragContext),
		llm.WithPerMsgLen(perMsgLen),
		llm.WithCS(r.cs),
		llm.WithContext(r.Ctx),
		llm.WithContentParameter(map[string]string{
			"username":  r.Robot.getUserName(),
			"image_day": strconv.Itoa(conf.BaseConfInfo.ImageDay),
		}),
		llm.WithTools(conf.ChatTools()),
		llm.WithImages(images),
	)

	err := llmClient.CallLLM()
	if err != nil {
		logger.ErrorCtx(r.Ctx, "get content fail", "err", err)
		r.turnFailed = true
		r.SendMsg(chatId, i18n.GetMessage("llm_request_fail", map[string]interface{}{
			"retry": conf.BaseConfInfo.LLMRetryTimes,
			"err":   err.Error(),
		}), msgId, "", nil)
		return
	}

	// consolidate long-term memories in the background once the turn is
	// recorded; WithoutCancel keeps log_id/user_info values but survives the
	// turn's ctx teardown.
	go llm.MaybeConsolidateMemories(context.WithoutCancel(r.Ctx), userId)

}

func (r *RobotInfo) showStateInfo() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	userInfo, err := db.GetUserByID(userId)
	if err != nil {
		logger.WarnCtx(r.Ctx, "get user info fail", "err", err)
		r.SendMsg(chatId, err.Error(), msgId, tgbotapi.ModeMarkdown, nil)
		return
	}

	// get today token
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())
	todayTokey, err := db.GetTokenByUserIdAndTime(userId, startOfDay.Unix(), endOfDay.Unix())
	if err != nil {
		logger.WarnCtx(r.Ctx, "get today token fail", "err", err)
	}

	// get this week token
	startOf7DaysAgo := now.AddDate(0, 0, -7).Truncate(24 * time.Hour)
	weekToken, err := db.GetTokenByUserIdAndTime(userId, startOf7DaysAgo.Unix(), endOfDay.Unix())
	if err != nil {
		logger.WarnCtx(r.Ctx, "get week token fail", "err", err)
	}

	startOf30DaysAgo := now.AddDate(0, 0, -30).Truncate(24 * time.Hour)
	monthToken, err := db.GetTokenByUserIdAndTime(userId, startOf30DaysAgo.Unix(), endOfDay.Unix())
	if err != nil {
		logger.WarnCtx(r.Ctx, "get week token fail", "err", err)
	}

	template := i18n.GetMessage("state_content", nil)
	msgContent := fmt.Sprintf(template, userInfo.Token, todayTokey, weekToken, monthToken)
	r.SendMsg(chatId, msgContent, msgId, tgbotapi.ModeMarkdown, nil)

}

func (r *RobotInfo) clearAllRecord() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()
	db.DeleteMsgRecord(r.Ctx, userId)
	deleteSuccMsg := i18n.GetMessage("delete_succ", nil)
	r.SendMsg(chatId, deleteSuccMsg,
		msgId, tgbotapi.ModeMarkdown, nil)
	return

}

func (r *RobotInfo) retryLastQuestion() {
	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()

	records := db.GetMsgRecord(userId)
	if records != nil && len(records.AQs) > 0 {
		r.Robot.requestLLM(records.AQs[len(records.AQs)-1].Question)
	} else {
		r.SendMsg(chatId, i18n.GetMessage("last_question_fail", nil),
			msgId, tgbotapi.ModeMarkdown, nil)
	}

	return

}

func (r *RobotInfo) sendMultiAgent(emptyPromptFunc func()) {
	r.TalkingPreCheck(func() {
		chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()

		prompt := r.Robot.getPrompt()
		prompt = strings.TrimSpace(prompt)
		if len(prompt) == 0 {
			if emptyPromptFunc != nil {
				emptyPromptFunc()
			} else {
				logger.WarnCtx(r.Ctx, "prompt is empty")
				r.SendMsg(chatId, i18n.GetMessage("photo_empty_content", nil), msgId, tgbotapi.ModeMarkdown, nil)
			}
			return
		}

		// the image under discussion: the one attached to the task message,
		// else the latest image in the user's chat context
		images := make([][]byte, 0)
		if len(r.Robot.getImage()) > 0 {
			images = append(images, r.Robot.getImage())
		} else if lastImage, err := r.GetLastImageContent(); err != nil {
			logger.WarnCtx(r.Ctx, "get last image record fail", "err", err)
		} else if len(lastImage) > 0 {
			images = append(images, lastImage)
		}

		dpReq := &llm.LLMTaskReq{
			Content:   prompt,
			UserId:    userId,
			ChatId:    chatId,
			MsgId:     msgId,
			PerMsgLen: r.Robot.getPerMsgLen(),
			Cs:        r.cs,
			Ctx:       r.Ctx,
			Images:    images,
			// register the run so the admin flow view can follow it live
			Tracker: taskflow.StartRun(prompt, userId, chatId),
			ConfigExecutor: func(action *param.ConversationConfigAction, approve llm.TaskApprovalFunc) (string, error) {
				return r.executeConversationConfigAction(action, userId, approve)
			},
		}

		// QQ and the web consumer stream through the string channel; every
		// other platform consumes NormalMessageChan. In non-streaming mode the
		// string channel has no consumer at all, so it must not be used —
		// otherwise the task blocks forever on its first progress message
		_, isQQRobot := r.Robot.(*QQRobot)
		_, isWebRobot := r.Robot.(*Web)
		if (isQQRobot || isWebRobot) && conf.BaseConfInfo.IsStreaming {
			dpReq.HTTPMsgChan = make(chan string)
		} else {
			dpReq.MessageChan = make(chan *param.MsgInfo)
		}

		// the task outlives the TalkingPreCheck callback; the goroutine below
		// releases the chat slot when ExecuteTask finishes
		r.deferChatSlotRelease()

		consumerDone := make(chan struct{})
		go func() {
			defer close(consumerDone)
			r.HandleUpdate(&MsgChan{
				NormalMessageChan: dpReq.MessageChan,
				StrMessageChan:    dpReq.HTTPMsgChan,
			}, "")
		}()

		go func() {
			defer func() {
				if err := recover(); err != nil {
					logger.ErrorCtx(r.Ctx, "multi agent panic", "err", err, "stack", string(debug.Stack()))
				}
				if dpReq.HTTPMsgChan != nil {
					close(dpReq.HTTPMsgChan)
				}
				if dpReq.MessageChan != nil {
					close(dpReq.MessageChan)
				}
				r.releaseChatSlot()
			}()

			err := dpReq.ExecuteTask()
			if err != nil {
				logger.WarnCtx(r.Ctx, "execute task fail", "err", err)
				r.SendMsg(chatId, i18n.GetMessage("llm_request_fail", map[string]interface{}{
					"retry": conf.BaseConfInfo.LLMRetryTimes,
					"err":   err.Error(),
				}), msgId, "", nil)
				return
			}
		}()

		// same as runLLM: release the message ctx once the reply pump drained
		go func() {
			<-consumerDone
			r.releaseChatSlot()
			r.Cancel()
		}()
	})
}

func (r *RobotInfo) CreatePhoto(prompt string, lastImageContent []byte) ([]byte, int, error) {

	var imageUrl string
	var imageContent []byte
	var totalToken int
	var err error
	llmConf := db.GetCtxUserInfo(r.Ctx).LLMConfigRaw
	mediaType := utils.GetImgType(llmConf)
	logger.InfoCtx(r.Ctx, "create image", "mediaType", mediaType, "mediaModel",
		utils.GetUsingImgModel(mediaType, llmConf.ImgModel), "lastImageContent", len(lastImageContent), "prompt", prompt)
	switch mediaType {
	case param.Vol:
		imageUrl, totalToken, err = llm.GenerateVolImg(r.Ctx, prompt, lastImageContent)
	case param.OpenAi, param.ChatAnyWhere:
		imageContent, totalToken, err = llm.GenerateOpenAIImg(r.Ctx, prompt, lastImageContent)
	case param.Gemini:
		imageContent, totalToken, err = llm.GenerateGeminiImg(r.Ctx, prompt, lastImageContent)
	case param.Aliyun:
		imageUrl, totalToken, err = llm.GenerateAliyunImg(r.Ctx, prompt, lastImageContent)
	default:
		err = fmt.Errorf("unsupported media type: %s", mediaType)
	}

	if err != nil {
		logger.ErrorCtx(r.Ctx, "generate image fail", "err", err)
		return nil, 0, err
	}

	if len(imageContent) == 0 {
		imageContent, err = utils.DownloadFile(imageUrl)
		if err != nil {
			logger.WarnCtx(r.Ctx, "download image fail", "err", err)
			return nil, 0, err
		}
	}

	return imageContent, totalToken, nil
}

func (r *RobotInfo) CreateVideo(prompt string, lastImageContent []byte) ([]byte, int, error) {
	var videoUrl string
	var videoContent []byte
	var err error
	var totalToken int
	llmConf := db.GetCtxUserInfo(r.Ctx).LLMConfigRaw
	mediaType := utils.GetVideoType(llmConf)
	logger.InfoCtx(r.Ctx, "create video", "mediaType", mediaType, "mediaModel",
		utils.GetUsingVideoModel(mediaType, llmConf.VideoModel), "lastImageContent", len(lastImageContent), "prompt", prompt)
	switch mediaType {
	case param.Vol:
		videoUrl, totalToken, err = llm.GenerateVolVideo(r.Ctx, prompt, lastImageContent)
	case param.Gemini:
		videoContent, totalToken, err = llm.GenerateGeminiVideo(r.Ctx, prompt, lastImageContent)
	case param.Aliyun:
		videoUrl, totalToken, err = llm.GenerateAliyunVideo(r.Ctx, prompt, lastImageContent)
	default:
		err = fmt.Errorf("unsupported type: %s", mediaType)
	}
	if err != nil {
		logger.WarnCtx(r.Ctx, "generate video fail", "err", err)
		return nil, 0, err
	}

	if len(videoContent) == 0 {
		videoContent, err = utils.DownloadFile(videoUrl)
		if err != nil {
			logger.WarnCtx(r.Ctx, "download video fail", "err", err)
			return nil, 0, err
		}
	}

	return videoContent, totalToken, nil
}

func (r *RobotInfo) GetVoiceBaseTTS(content, encoding string) ([]byte, int, error) {
	_, _, userId := r.GetChatIdAndMsgIdAndUserID()
	var ttsContent []byte
	var err error
	var duration int
	var token int
	switch conf.AudioConfInfo.TTSType {
	case param.Vol:
		ttsContent, token, duration, err = llm.VolTTS(r.Ctx, content, userId, encoding)
	case param.Gemini:
		ttsContent, token, duration, err = llm.GeminiTTS(r.Ctx, content, encoding)
	case param.OpenAi:
		ttsContent, token, duration, err = llm.OpenAITTS(r.Ctx, content, encoding)
	case param.Aliyun:
		ttsContent, token, duration, err = llm.AliyunTTS(r.Ctx, content, encoding)
	}

	err = db.AddRecordToken(r.Ctx, r.cs.RecordID, userId, token)
	if err != nil {
		logger.WarnCtx(r.Ctx, "addRecordToken err", "err", err)
	}

	return ttsContent, duration, err
}

func (r *RobotInfo) sendVoice(messageChan *MsgChan, encoding string) {
	chatId, messageId, _ := r.GetChatIdAndMsgIdAndUserID()
	if messageChan.NormalMessageChan == nil {
		// streaming producers such as QQ only attach a string channel; consume
		// it instead of blocking forever on a nil channel, and speak the whole
		// answer once at the end
		r.sendVoiceByString(messageChan, encoding)
		return
	}

	var msg *param.MsgInfo
	for msg = range messageChan.NormalMessageChan {
		if msg.Finished {
			voiceContent, duration, err := r.GetVoiceBaseTTS(msg.Content, encoding)
			if err != nil {
				logger.ErrorCtx(r.Ctx, "tts fail", "err", err)
				r.SendMsg(chatId, msg.Content, messageId, "", nil)
				continue
			}
			err = r.Robot.sendVoiceContent(voiceContent, duration)
			if err != nil {
				logger.ErrorCtx(r.Ctx, "sendVoice fail", "err", err)
				r.SendMsg(chatId, msg.Content, messageId, "", nil)
				continue
			}
		}
	}

	// flush the trailing partial message; skip it if the last message was
	// already Finished and spoken inside the loop
	if msg == nil || len(msg.Content) == 0 || msg.Finished {
		return
	}

	voiceContent, duration, err := r.GetVoiceBaseTTS(msg.Content, encoding)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "tts fail", "err", err)
		r.SendMsg(chatId, err.Error(), messageId, "", nil)
		return
	}
	err = r.Robot.sendVoiceContent(voiceContent, duration)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "sendVoice fail", "err", err)
		r.SendMsg(chatId, err.Error(), messageId, "", nil)
		return
	}
}

// sendVoiceByString consumes a string message channel and speaks its full
// content in one voice message.
func (r *RobotInfo) sendVoiceByString(messageChan *MsgChan, encoding string) {
	chatId, messageId, _ := r.GetChatIdAndMsgIdAndUserID()
	if messageChan.StrMessageChan == nil {
		return
	}

	var content strings.Builder
	for msg := range messageChan.StrMessageChan {
		content.WriteString(msg)
	}
	if content.Len() == 0 {
		return
	}

	voiceContent, duration, err := r.GetVoiceBaseTTS(content.String(), encoding)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "tts fail", "err", err)
		r.SendMsg(chatId, content.String(), messageId, "", nil)
		return
	}
	err = r.Robot.sendVoiceContent(voiceContent, duration)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "sendVoice fail", "err", err)
		r.SendMsg(chatId, content.String(), messageId, "", nil)
		return
	}
}

func (r *RobotInfo) HandleUpdate(messageChan *MsgChan, encoding string) {
	defer func() {
		if err := recover(); err != nil {
			logger.ErrorCtx(r.Ctx, "handleUpdate panic err", "err", err, "stack", string(debug.Stack()))
		}
	}()

	if conf.AudioConfInfo.TTSType != "" && encoding != "" {
		r.sendVoice(messageChan, encoding)
	} else {
		if conf.BaseConfInfo.IsStreaming {
			if sr, ok := r.Robot.(StreamRobot); ok {
				sr.sendTextStream(messageChan)
			} else {
				r.sendText(messageChan)
			}
		} else {
			r.sendText(messageChan)
		}

	}

}

func (r *RobotInfo) InsertRecord() {
	_, _, userId := r.GetChatIdAndMsgIdAndUserID()

	content := ""
	if len(r.Robot.getImage()) > 0 {
		content = r.saveMediaContent(r.Robot.getImage(), param.ImageRecordType)
	}

	id, err := db.InsertRecordInfo(r.Ctx, &db.Record{
		UserId:     userId,
		Question:   r.Robot.getCommand() + " " + r.Robot.getPrompt(),
		RecordType: param.TextRecordType,
		Token:      r.cs.Token,
		Content:    content,
	})
	if err != nil {
		logger.ErrorCtx(r.Ctx, "insert record fail", "err", err)
		return
	}

	r.cs.RecordID = id
}

func (r *RobotInfo) sendHelpInfo() {
	chatId, msgId, _ := r.GetChatIdAndMsgIdAndUserID()
	helpTxt := i18n.GetMessage("help_text", nil)
	if _, ok := r.Robot.(*TelegramRobot); !ok {
		helpTxt = strings.ReplaceAll(helpTxt, "\\_", "_")
	}
	r.SendMsg(chatId, helpTxt,
		msgId, tgbotapi.ModeMarkdown, nil)
}

type SmartModeResult struct {
	Command string `json:"command"`
	Prompt  string `json:"prompt"`
	Cron    string `json:"cron"`
}

func (r *RobotInfo) smartMode() bool {
	if r.Robot.getCommand() != "" || r.Robot.getPrompt() == "" || !conf.BaseConfInfo.SmartMode {
		return true
	}

	chatId, msgId, userId := r.GetChatIdAndMsgIdAndUserID()

	// the classifier round-trip can take a while; tell the user why the next
	// reply is delayed
	r.SendMsg(chatId, i18n.GetMessage("smart_mode_analyzing", nil), msgId, "", nil)

	smartModeParams := map[string]interface{}{
		"prompt": r.Robot.getPrompt(),
	}
	smartModePrompt := i18n.GetMessage("smart_mode_prompt", smartModeParams) +
		"\n\n" + i18n.GetMessage("smart_mode_task_prompt", smartModeParams)

	smartOptions := []llm.Option{
		llm.WithChatId(chatId),
		llm.WithUserId(userId),
		llm.WithMsgId(msgId),
		llm.WithContent(smartModePrompt),
		llm.WithContext(r.Ctx),
		llm.WithUtilityModel(),
	}
	// only attach an image when there is one: a nil entry would produce a
	// broken "data:image/unknown;base64," part
	if img := r.Robot.getImage(); len(img) > 0 {
		smartOptions = append(smartOptions, llm.WithImages([][]byte{img}))
	}
	llmClient := llm.NewLLM(smartOptions...)
	llmClient.LLMClient.GetModel(llmClient)
	llmClient.LLMClient.GetMessage(openai.ChatMessageRoleUser, llmClient.Content)
	content, err := llmClient.LLMClient.SyncSend(r.Ctx, llmClient)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "get content fail", "err", err)
		return true
	}

	matches := smartModeReg.FindAllString(content, -1)
	smartResult := new(SmartModeResult)
	for _, match := range matches {
		err := json.Unmarshal([]byte(match), smartResult)
		if err != nil {
			logger.ErrorCtx(r.Ctx, "json umarshal fail", "err", err)
		}
	}

	logger.InfoCtx(r.Ctx, "smart mode result", "result", smartResult)

	switch smartResult.Command {
	case param.Task, "/" + param.Task, "$" + param.Task:
		r.Robot.setCommand("/" + param.Task)
	case "/cron":
		r.cs.Token = llmClient.Cs.Token
		_, err = r.InsertCron(smartResult.Cron, smartResult.Prompt)
		if err != nil {
			r.SendMsg(chatId, err.Error(), msgId, "", nil)
		} else {
			r.SendMsg(chatId, i18n.GetMessage("set_cron_success", nil), msgId, "", nil)
		}
		return false
	default:
		if smartResult.Command != "" {
			r.Robot.setCommand(smartResult.Command)
		}
	}

	r.cs.Token = llmClient.Cs.Token
	return true
}

func (r *RobotInfo) saveRecord(content, imageContent []byte, recordType, totalToken int) {
	_, _, userId := r.GetChatIdAndMsgIdAndUserID()

	answerPath := r.saveMediaContent(content, recordType)
	contentPath := ""
	if len(imageContent) > 0 {
		contentPath = r.saveMediaContent(imageContent, recordType)
	}

	mode := ""
	if recordType == param.ImageRecordType {
		mode = utils.GetImgType(db.GetCtxUserInfo(r.Ctx).LLMConfigRaw)
	} else {
		mode = utils.GetVideoType(db.GetCtxUserInfo(r.Ctx).LLMConfigRaw)
	}

	// save data record
	_, err := db.InsertRecordInfo(r.Ctx, &db.Record{
		UserId:     userId,
		Question:   r.Robot.getCommand() + " " + r.Robot.getPrompt(),
		Answer:     answerPath,
		Content:    contentPath,
		Token:      totalToken + r.cs.Token,
		IsDeleted:  0,
		RecordType: recordType,
		Mode:       mode,
	})
	if err != nil {
		logger.ErrorCtx(r.Ctx, "insert record fail", "err", err)
	}
}

// saveMediaContent persists media bytes into the conversation folder under
// data/media/ and returns the stored relative path; on failure it falls back
// to the legacy base64 data URI so the record is never lost.
func (r *RobotInfo) saveMediaContent(content []byte, recordType int) string {
	if len(content) == 0 {
		return ""
	}

	// sniff the bytes themselves: a video record may still carry a source
	// image in its content column (image-to-video), and vice versa
	kind, ext := "image", utils.DetectImageFormat(content)
	if ext == "" || ext == "unknown" {
		kind, ext = "video", utils.DetectVideoMimeType(content)
	}
	if ext == "" || ext == "unknown" {
		if recordType == param.ImageRecordType {
			kind, ext = "image", "png"
		} else {
			kind, ext = "video", "mp4"
		}
	}

	path, err := utils.SaveMediaFile(r.mediaFolder(), "", content, ext)
	if err != nil {
		logger.WarnCtx(r.Ctx, "save media file fail", "err", err)
		return fmt.Sprintf("data:%s/%s;base64,%s", kind, ext, base64.StdEncoding.EncodeToString(content))
	}

	return path
}

// saveDocRecord stores a received document into the conversation folder and
// records its path, so a later /doc can pick it up again.
func (r *RobotInfo) saveDocRecord(doc *param.DocInfo, totalToken int) {
	_, _, userId := r.GetChatIdAndMsgIdAndUserID()

	ext := strings.ToLower(filepath.Ext(doc.FileName))
	if ext == "" {
		ext = utils.DetectDocumentType(doc.FileName, doc.Content)
	}
	path, err := utils.SaveMediaFile(r.mediaFolder(), doc.FileName, doc.Content, ext)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "save document file fail", "err", err)
		return
	}

	_, err = db.InsertRecordInfo(r.Ctx, &db.Record{
		UserId:     userId,
		Question:   r.Robot.getCommand() + " " + r.Robot.getPrompt(),
		Content:    path,
		Token:      totalToken + r.cs.Token,
		IsDeleted:  0,
		RecordType: param.DocumentRecordType,
		Mode:       utils.GetTxtType(db.GetCtxUserInfo(r.Ctx).LLMConfigRaw),
	})
	if err != nil {
		logger.ErrorCtx(r.Ctx, "insert document record fail", "err", err)
	}
}

func (r *RobotInfo) InsertCron(cron, prompt string) (int64, error) {
	var err error
	var id int64
	chatId, _, userId := r.GetChatIdAndMsgIdAndUserID()
	targetId, groupId, t := "", "", ""
	switch r.Robot.(type) {
	case *PersonalQQRobot:
		q := r.Robot.(*PersonalQQRobot)
		q.Robot.GetChatIdAndMsgIdAndUserID()
		if q.Msg.MessageType != "group" {
			targetId = userId
		} else {
			groupId = q.Msg.GroupId
		}
		t = param.PersonalQQ
	case *TelegramRobot:
		te := r.Robot.(*TelegramRobot)
		if te.Update.Message.Chat.Type == "private" {
			targetId = userId
		} else {
			groupId = strconv.Itoa(int(te.Update.Message.Chat.ID))
		}
		t = param.Telegram
	case *LarkRobot:
		targetId = chatId
		t = param.Lark
	case *SlackRobot:
		targetId = chatId
		t = param.Slack
	case *WechatRobot:
		targetId = chatId
		t = param.Wechat
	case *ComWechatRobot:
		targetId = chatId
		t = param.ComWechat
	}

	if t == "" {
		return 0, errors.New("unsupported robot type")
	}

	id, err = db.InsertCron(fmt.Sprintf("%s cron task", r.Robot.getUserName()), cron, targetId,
		groupId, "", prompt, t, userId)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "insert cron fail", "err", err)
		return 0, err
	}

	cronInfo, err := db.GetCronByID(id)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "get cron by id fail", "err", err)
		return 0, err
	}

	return id, AddCron(cronInfo)
}

func (r *RobotInfo) splitText(text string) []string {
	pLen := r.Robot.getPerMsgLen()
	if pLen <= 0 {
		return []string{text}
	}

	runes := []rune(text)
	length := len(runes)

	var result []string

	for i := 0; i < length; i += pLen {
		end := i + pLen
		if end > length {
			end = length
		}
		result = append(result, string(runes[i:end]))
	}

	return result
}

func (r *RobotInfo) SendMarkdownMsg(msg *param.MsgInfo) {
	chatId, _, _ := r.GetChatIdAndMsgIdAndUserID()
	blocks := utils.ExtractContentBlocks(r.Ctx, msg.Content, r.splitText)
	for _, b := range blocks {
		switch b.Type {
		case "text":
			r.SendMsg(chatId, strings.TrimSpace(b.Content), "", "", nil)
		case "video", "image":
			contentType := ""
			if b.Type == "video" {
				contentType = utils.DetectVideoMimeType(b.Media.Content)
			} else {
				contentType = utils.DetectImageFormat(b.Media.Content)
			}

			err := r.Robot.sendMedia(b.Media.Content, contentType, b.Type)
			if err != nil {
				logger.ErrorCtx(r.Ctx, "send media fail", "err", err)
			}
		}
	}
}

func (r *RobotInfo) sendText(messageChan *MsgChan) {
	if messageChan.NormalMessageChan != nil {
		var msg *param.MsgInfo
		for msg = range messageChan.NormalMessageChan {
			if msg.Finished {
				r.SendMarkdownMsg(msg)
			}
		}

		// flush the trailing partial message; skip it if the last message was
		// already Finished and sent inside the loop
		if msg != nil && !msg.Finished {
			r.SendMarkdownMsg(msg)
		}
	}
}
