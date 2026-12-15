package http

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	clients "github.com/yincongcyincong/MuseBot/mcpclient"
	mcpParam "github.com/yincongcyincong/MuseBot/mcpclient/param"
	"github.com/yincongcyincong/MuseBot/param"
	"github.com/yincongcyincong/MuseBot/utils"
)

type UpdateConfParam struct {
	Type  string      `json:"type"`
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

func GetCommand(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	res := CompareFlagsWithStructTags(conf.BaseConfInfo)
	res += CompareFlagsWithStructTags(conf.AudioConfInfo)
	res += CompareFlagsWithStructTags(conf.LLMConfInfo)
	res += CompareFlagsWithStructTags(conf.PhotoConfInfo)
	res += CompareFlagsWithStructTags(conf.RagConfInfo)
	res += CompareFlagsWithStructTags(conf.VideoConfInfo)
	res += CompareFlagsWithStructTags(conf.ToolsConfInfo)

	utils.Success(ctx, w, r, res)
}

func UpdateConf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var updateConfParam UpdateConfParam
	if err := utils.HandleJsonBody(r, &updateConfParam); err != nil {
		logger.ErrorCtx(ctx, "parse json body error", "err", err)
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, err)
		return
	}

	if err := handleSpecialData(&updateConfParam); err != nil {
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, err)
		return
	}

	var err error
	switch updateConfParam.Type {
	case "base":
		err = utils.SetStructFieldByJSONTag(conf.BaseConfInfo, updateConfParam.Key, updateConfParam.Value)
	case "audio":
		err = utils.SetStructFieldByJSONTag(conf.AudioConfInfo, updateConfParam.Key, updateConfParam.Value)
	case "llm":
		err = utils.SetStructFieldByJSONTag(conf.LLMConfInfo, updateConfParam.Key, updateConfParam.Value)
	case "photo":
		err = utils.SetStructFieldByJSONTag(conf.PhotoConfInfo, updateConfParam.Key, updateConfParam.Value)
	case "rag":
		err = utils.SetStructFieldByJSONTag(conf.RagConfInfo, updateConfParam.Key, updateConfParam.Value)
	case "video":
		err = utils.SetStructFieldByJSONTag(conf.VideoConfInfo, updateConfParam.Key, updateConfParam.Value)
	default:
		logger.ErrorCtx(ctx, "update conf error", "type", updateConfParam.Type)
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, err)
		return
	}

	if err != nil {
		logger.ErrorCtx(ctx, "update conf error", "err", err)
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, err)
		return
	}

	utils.Success(ctx, w, r, "")
}

func GetConf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	res := map[string]interface{}{}
	res["base"] = conf.BaseConfInfo
	res["audio"] = conf.AudioConfInfo
	res["llm"] = conf.LLMConfInfo
	res["photo"] = conf.PhotoConfInfo
	res["rag"] = conf.RagConfInfo
	res["video"] = conf.VideoConfInfo

	utils.Success(ctx, w, r, res)
}

func GetMCPConf(w http.ResponseWriter, r *http.Request) {
	if config := loadMCPConfig(w, r); config != nil {
		utils.Success(r.Context(), w, r, config)
	}
}

func UpdateMCPConf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	name := r.URL.Query().Get("name")
	config := new(mcpParam.MCPConfig)
	err := utils.HandleJsonBody(r, config)
	if err != nil {
		logger.ErrorCtx(ctx, "parse json body error", "err", err)
		utils.Failure(ctx, w, r, param.CodeParamError, param.MsgParamError, err)
		return
	}

	mcpConfigs := loadMCPConfig(w, r)
	if mcpConfigs == nil {
		return
	}

	if mcpConfigs.McpServers == nil {
		mcpConfigs.McpServers = make(map[string]*mcpParam.MCPConfig)
	}
	mcpConfigs.McpServers[name] = config
	config.Description = ""

	mcpClientConf := clients.GetOneMCPClient(name, config)
	if mcpClientConf == nil {
		logger.ErrorCtx(ctx, "get mcp client error")
		utils.Failure(ctx, w, r, param.CodeConfigError, param.MsgConfigError, nil)
		return
	}

	if !saveMCPConfig(w, r, mcpConfigs) {
		return
	}

	go updateMCPConf(ctx, name, mcpClientConf)
	utils.Success(ctx, w, r, "")
}

func DeleteMCPConf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	name := r.URL.Query().Get("name")

	mcpConfigs := loadMCPConfig(w, r)
	if mcpConfigs == nil {
		return
	}

	if mcpConfigs.McpServers[name] != nil {
		if err := clients.RemoveMCPClient(name); err != nil {
			logger.ErrorCtx(ctx, "remove mcp client error", "err", err)
		}
	}

	delete(mcpConfigs.McpServers, name)
	conf.TaskTools.Delete(name)
	conf.RebuildChatToolSets()

	if !saveMCPConfig(w, r, mcpConfigs) {
		return
	}
	utils.Success(ctx, w, r, "")
}

func DisableMCPConf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	name := r.URL.Query().Get("name")
	disable := r.URL.Query().Get("disable")

	config := loadMCPConfig(w, r)
	if config == nil {
		return
	}

	if server, ok := config.McpServers[name]; ok {
		server.Disabled = disable == "1"
		if server.Disabled {
			conf.TaskTools.Delete(name)
			conf.RebuildChatToolSets()
			if err := clients.RemoveMCPClient(name); err != nil {
				logger.ErrorCtx(ctx, "remove mcp client error", "err", err)
			}
		} else {
			client := clients.GetOneMCPClient(name, server)
			if client == nil {
				logger.ErrorCtx(ctx, "get mcp client error")
				utils.Failure(ctx, w, r, param.CodeConfigError, param.MsgConfigError, nil)
				return
			}
			go updateMCPConf(ctx, name, client)
		}
	}
	if !saveMCPConfig(w, r, config) {
		return
	}

	utils.Success(ctx, w, r, "")
}

func SyncMCPConf(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	conf.ReloadTools()
	utils.Success(ctx, w, r, "")
}

// loadMCPConfig returns nil after reporting an error to the caller.
func loadMCPConfig(w http.ResponseWriter, r *http.Request) *mcpParam.McpClientGoConfig {
	config, err := clients.ReadConfigFile(*conf.ToolsConfInfo.McpConfPath)
	if err != nil {
		logger.ErrorCtx(r.Context(), "get mcp conf error", "err", err)
		utils.Failure(r.Context(), w, r, param.CodeConfigError, param.MsgConfigError, err)
		return nil
	}
	return config
}

func saveMCPConfig(w http.ResponseWriter, r *http.Request, config *mcpParam.McpClientGoConfig) bool {
	config.ClearDescriptions()
	// HTTP edits require an existing file and preserve the encoder's final newline.
	file, err := os.OpenFile(*conf.ToolsConfInfo.McpConfPath, os.O_RDWR|os.O_TRUNC, 0644)
	if err == nil {
		defer file.Close()
		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		err = encoder.Encode(config)
	}
	if err != nil {
		logger.ErrorCtx(r.Context(), "update mcp conf error", "err", err)
		utils.Failure(r.Context(), w, r, param.CodeConfigError, param.MsgConfigError, err)
		return false
	}
	return true
}

func updateMCPConf(ctx context.Context, name string, mcpClientConf *mcpParam.MCPClientConf) {
	defer func() {
		if err := recover(); err != nil {
			logger.ErrorCtx(ctx, "update mcp conf error", "err", err, "stack", string(debug.Stack()))
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()
	errs := clients.RegisterMCPClient(ctx, []*mcpParam.MCPClientConf{mcpClientConf})
	if len(errs) > 0 {
		for mcpServer, err := range errs {
			logger.ErrorCtx(ctx, "register mcp client error", "server", mcpServer, "error", err)
		}
	}
	conf.InsertTools(name)
	return
}

func handleSpecialData(updateConfParam *UpdateConfParam) error {
	switch updateConfParam.Key {
	case "allowed_user_ids", "allowed_group_ids", "admin_user_ids":
		text, ok := updateConfParam.Value.(string)
		if !ok {
			return fmt.Errorf("%s must be a comma-separated string", updateConfParam.Key)
		}
		ids := strings.Split(text, ",")
		// the whitelist fields are map[string]bool, so the value must match that
		// type or SetStructFieldByJSONTag rejects the update
		idMap := make(map[string]bool)
		for _, idStr := range ids {
			idStr = strings.TrimSpace(idStr)
			if idStr == "" {
				continue
			}
			if _, err := strconv.Atoi(idStr); err != nil {
				continue
			}
			idMap[idStr] = true
		}
		updateConfParam.Value = idMap
	case "stop":
		text, ok := updateConfParam.Value.(string)
		if !ok {
			return fmt.Errorf("stop must be a comma-separated string")
		}
		updateConfParam.Value = strings.Split(text, ",")
	}
	return nil
}

func CompareFlagsWithStructTags(cfg interface{}) string {
	var res strings.Builder
	err := utils.VisitConfigFields(cfg, nil, func(key, value string) {
		def := flag.Lookup(key)
		if def == nil || value != def.DefValue || key == "bot_name" || key == "http_host" {
			fmt.Fprintf(&res, "-%s=%s\n", key, value)
		}
	})
	if err != nil {
		fmt.Println(err)
	}
	return res.String()
}
