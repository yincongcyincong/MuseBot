package robot

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
)

func (r *RobotInfo) InsertCron(spec, prompt string) (int64, error) {
	chat, _, user := r.GetChatIdAndMsgIdAndUserID()
	var target, group string
	switch bot := r.Robot.(type) {
	case *PersonalQQRobot:
		target = user
		if bot.Msg.MessageType == "group" {
			target, group = "", bot.Msg.GroupId
		}
	case *TelegramRobot:
		target = user
		if bot.Update.Message.Chat.Type != "private" {
			target, group = "", strconv.FormatInt(bot.Update.Message.Chat.ID, 10)
		}
	case *LarkRobot, *SlackRobot, *WechatRobot, *ComWechatRobot:
		target = chat
	default:
		return 0, errors.New("unsupported robot type")
	}
	id, err := db.InsertCron(fmt.Sprintf("%s cron task", r.Robot.getUserName()), spec, target, group, "", prompt, r.GetPlatform(), user)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "insert cron fail", "err", err)
		return 0, err
	}
	saved, err := db.GetCronByID(id)
	if err != nil {
		logger.ErrorCtx(r.Ctx, "get cron by id fail", "err", err)
		return 0, err
	}
	return id, AddCron(saved)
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

func (r *RobotInfo) executeConversationCronAction(action *param.ConversationConfigAction, userId string) (string, error) {
	switch action.Operation {
	case "create":
		if action.Cron == "" || action.Prompt == "" {
			return "", fmt.Errorf("cron expression and prompt are required")
		}
		cronID, err := r.InsertCron(action.Cron, action.Prompt)
		if err != nil {
			return "", err
		}
		// the id is what later delete/update calls need, so the model must see it
		return fmt.Sprintf("created cron task %d (cron: %s, prompt: %s)", cronID, action.Cron, action.Prompt), nil
	case "list":
		crons, err := db.GetCronsByPage(1, 20, "", userId)
		if err != nil {
			return "", err
		}
		data, err := json.Marshal(crons)
		if err != nil {
			return "", err
		}
		return string(data), nil
	case "get":
		return r.getConversationCron(action.ID.Int64())
	case "update":
		return r.updateConversationCron(action)
	case "enable", "disable":
		return r.setConversationCronStatus(action.ID.Int64(), action.Operation == "enable")
	case "delete":
		cronID := action.ID.Int64()
		cronInfo, err := r.getConversationCronInfo(cronID)
		if err != nil {
			return "", err
		}
		if err := db.DeleteCronByID(cronID); err != nil {
			return "", err
		}
		RemoveCronSchedule(cronInfo)
		return fmt.Sprintf("deleted cron task %d", cronID), nil
	case "clear":
		crons, err := db.GetCronsByPage(1, 1000, "", userId)
		if err != nil {
			return "", err
		}
		if err := db.DeleteCronByCreateBy(userId, ""); err != nil {
			return "", err
		}
		for _, cronInfo := range crons {
			RemoveCronSchedule(&cronInfo)
		}
		return "cleared your cron tasks", nil
	default:
		return "", fmt.Errorf("unsupported cron operation %q", action.Operation)
	}
}

func (r *RobotInfo) getConversationCron(id int64) (string, error) {
	cronInfo, err := db.GetCronByID(id)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(cronInfo)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (r *RobotInfo) getConversationCronInfo(id int64) (*db.Cron, error) {
	if id == 0 {
		return nil, fmt.Errorf("cron id is required")
	}
	return db.GetCronByID(id)
}

func (r *RobotInfo) updateConversationCron(action *param.ConversationConfigAction) (string, error) {
	cronInfo, err := r.getConversationCronInfo(action.ID.Int64())
	if err != nil {
		return "", err
	}
	if action.Cron != "" {
		cronInfo.CronSpec = action.Cron
	}
	if action.Prompt != "" {
		cronInfo.Prompt = action.Prompt
	}
	if action.Name != "" {
		cronInfo.CronName = action.Name
	}
	if action.Command != "" {
		cronInfo.Command = action.Command
	}
	if err := db.UpdateCron(cronInfo.ID, cronInfo.CronName, cronInfo.CronSpec, cronInfo.TargetID,
		cronInfo.GroupID, cronInfo.Command, cronInfo.Prompt, cronInfo.Type); err != nil {
		return "", err
	}
	if err := refreshCron(cronInfo, cronInfo.Status == 1); err != nil {
		return "", err
	}
	return fmt.Sprintf("updated cron task %d", action.ID), nil
}

func (r *RobotInfo) setConversationCronStatus(id int64, enabled bool) (string, error) {
	cronInfo, err := r.getConversationCronInfo(id)
	if err != nil {
		return "", err
	}
	status := 0
	if enabled {
		status = 1
	}
	if cronInfo.Status == status {
		return fmt.Sprintf("cron task %d already has status %d", id, status), nil
	}
	if err := db.UpdateCronStatus(id, status); err != nil {
		return "", err
	}
	if err := refreshCron(cronInfo, enabled); err != nil {
		return "", err
	}
	return fmt.Sprintf("cron task %d status set to %d", id, status), nil
}

// Remove the old entry before reading back the persisted command.
func refreshCron(previous *db.Cron, enabled bool) error {
	RemoveCronSchedule(previous)
	if !enabled {
		return nil
	}
	updated, err := db.GetCronByID(previous.ID)
	if err != nil {
		return err
	}
	return AddCron(updated)
}
