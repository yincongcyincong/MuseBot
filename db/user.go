package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/param"
	botUtils "github.com/yincongcyincong/MuseBot/utils"
)

type User struct {
	ID              int64            `json:"id"`
	UserId          string           `json:"user_id"`
	Token           int              `json:"token"`
	PromptToken     int              `json:"prompt_token"`
	CompletionToken int              `json:"completion_token"`
	UpdateTime      int64            `json:"update_time"`
	CreateTime      int64            `json:"create_time"`
	AvailToken      int              `json:"avail_token"`
	LLMConfig       string           `json:"llm_config"`
	LLMConfigRaw    *param.LLMConfig `json:"llm_config_raw"`
}

func InsertUser(userId string, llmConfig string) (int64, error) {
	userInfo, err := GetUserByID(userId)
	if err != nil {
		return 0, err
	}
	if userInfo != nil && userInfo.ID != 0 {
		return userInfo.ID, nil
	}

	insertSQL := `INSERT INTO users (user_id, llm_config, update_time, create_time, avail_token, from_bot) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := DB.Exec(insertSQL, userId, llmConfig, time.Now().Unix(), time.Now().Unix(), conf.BaseConfInfo.TokenPerUser, conf.BaseConfInfo.BotName)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func GetUserByID(userId string) (*User, error) {
	querySQL := `SELECT id, user_id, llm_config, token, prompt_token, completion_token, avail_token, update_time, create_time FROM users WHERE user_id = ?`
	row := DB.QueryRow(querySQL, userId)

	var user User
	err := row.Scan(&user.ID, &user.UserId, &user.LLMConfig, &user.Token, &user.PromptToken, &user.CompletionToken, &user.AvailToken, &user.UpdateTime, &user.CreateTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if user.LLMConfig != "" {
		err := json.Unmarshal([]byte(user.LLMConfig), &user.LLMConfigRaw)
		if err != nil {
			return nil, fmt.Errorf("UnmarshalJSON failed: %v", err)
		}
	}

	return &user, nil
}

func GetUsers() ([]User, error) {
	rows, err := DB.Query("SELECT id, user_id, llm_config, update_time FROM users order by update_time limit 10000")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.UserId, &user.LLMConfig, &user.UpdateTime); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func UpdateUserLLMConfig(userId string, llmConfig string) error {
	updateSQL := `UPDATE users SET llm_config = ?, update_time = ? WHERE user_id = ?`
	_, err := DB.Exec(updateSQL, llmConfig, time.Now().Unix(), userId)
	return err
}

func AddAvailToken(userId string, token int) error {
	updateSQL := `UPDATE users SET avail_token = avail_token + ?, update_time = ? WHERE user_id = ?`
	_, err := DB.Exec(updateSQL, token, time.Now().Unix(), userId)
	return err
}

type TokenUsage struct {
	Total      int
	Prompt     int
	Completion int
}

func AddToken(userId string, token int) error {
	return AddTokenUsage(userId, TokenUsage{Total: token})
}

func AddTokenUsage(userId string, usage TokenUsage) error {
	updateSQL := `UPDATE users SET token = token + ?, prompt_token = prompt_token + ?, completion_token = completion_token + ?, update_time = ? WHERE user_id = ?`
	_, err := DB.Exec(updateSQL, usage.Total, usage.Prompt, usage.Completion, time.Now().Unix(), userId)
	return err
}

func userFilter(userID string) (string, []any) {
	if userID == "" {
		return "", nil
	}
	return " WHERE user_id = ?", []any{userID}
}

func GetUserByPage(page, pageSize int, userId string) ([]User, error) {
	where, args := userFilter(userId)
	listSQL := `
		SELECT id, user_id, llm_config, token, prompt_token, completion_token, update_time, avail_token, create_time
		FROM users` + where + " ORDER BY id DESC LIMIT ? OFFSET ?"
	pageSize, offset := pageBounds(page, pageSize)
	args = append(args, pageSize, offset)

	rows, err := DB.Query(listSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.UserId, &u.LLMConfig, &u.Token, &u.PromptToken, &u.CompletionToken, &u.UpdateTime, &u.AvailToken, &u.CreateTime); err != nil {
			return nil, err
		}
		if u.LLMConfig != "" {
			err := json.Unmarshal([]byte(u.LLMConfig), &u.LLMConfigRaw)
			if err != nil {
				return nil, fmt.Errorf("UnmarshalJSON failed: %v", err)
			}
		}
		users = append(users, u)
	}

	return users, nil
}

func GetUserCount(userId string) (int, error) {
	where, args := userFilter(userId)
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM users"+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func GetCtxUserInfo(ctx context.Context) *User {
	userInfo, ok := ctx.Value("user_info").(*User)
	if ok {
		return userInfo
	}

	return nil
}

func SyncUserTxtConfig() {
	users, err := GetUsers()
	if err != nil {
		logger.Error("SyncUserTxtConfig GetUsers err", "err", err)
		return
	}

	for _, user := range users {
		if user.LLMConfig == "" {
			continue
		}

		var llmConf param.LLMConfig
		if err := json.Unmarshal([]byte(user.LLMConfig), &llmConf); err != nil {
			continue
		}

		syncUserTxtConfig(user.UserId, &llmConf)
	}
}

func syncUserTxtConfig(userId string, llmConf *param.LLMConfig) {
	if slices.Contains(botUtils.GetAvailTxtType(), llmConf.TxtType) {
		return
	}

	txtType := botUtils.GetDefaultTxtType()
	llmConf.TxtType = txtType
	llmConf.TxtModel = botUtils.GetTxtModel(txtType)

	b, err := json.Marshal(llmConf)
	if err != nil {
		logger.Error("SyncUserTxtConfig Marshal err", "userId", userId, "err", err)
		return
	}

	if err = UpdateUserLLMConfig(userId, string(b)); err != nil {
		logger.Error("SyncUserTxtConfig update user err", "userId", userId, "err", err)
		return
	}

	logger.Info("SyncUserTxtConfig updated user", "userId", userId, "txtType", txtType, "txtModel", llmConf.TxtModel)
}
