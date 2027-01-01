# MuseBot

MuseBot 是用 Go 编写的聊天机器人，支持将 Telegram、Discord、Slack、飞书、钉钉、企业微信、QQ 和微信接入 OpenAI、DeepSeek、Gemini、豆包、通义千问等模型。

[English](README.md) · [Русский](README_RU.md) · [文档目录](static/doc/README.md) · [安全部署](#安全部署) · [任务联网搜索](#任务联网搜索) · [架构与重构记录](ARCHITECTURE.md)

---

## 🌞 视频

最简单教程：https://www.bilibili.com/video/BV1f9nCzoERb/      
deepseek： https://www.bilibili.com/video/BV1CB8kzHEJi/    
gemini： https://www.bilibili.com/video/BV1D4htz4Ekv/    
chatgpt: https://www.bilibili.com/video/BV1RutxzJEGY/    
豆包：https://www.bilibili.com/video/BV1QDbEzwE43/    
怎么使用mcp: https://www.bilibili.com/video/BV1JbtJzVEJd/
怎么使用agent：https://www.bilibili.com/video/BV18XvczbEf8/

## 🚀 功能特性

- 🤖 **AI 回复**：使用 大模型 API 提供聊天机器人回复。
- ⏳ **流式输出**：实时发送回复，提升用户体验。
- 🧠 **长期记忆**：跨会话记住用户事实并注入上下文；历史过长时自动压缩，详见[高级配置](static/doc/advanced_ZH.md)。
- 💬 **聊天体验**：LLM 生成期间显示"正在输入"，完成后对消息加 reaction（支持的平台）。
- 🏗 **轻松部署**：可本地运行或部署到云服务器。
- 👀 **图像识别**：使用图片与大模型进行交流，详见[文档](static/doc/imageconf_ZH.md)。
- 📄 **文档识别**：发送 txt/pdf/docx/xlsx/csv/html/md 文档提问，媒体按会话存本地，详见[文档](static/doc/document_ZH.md)。
- 🎺 **支持语音**：使用语音与大模型进行交流，详见[文档](static/doc/audioconf_ZH.md)。
- 🐂 **函数调用**：将MCP协议转换为函数调用，详见[文档](static/doc/functioncall_ZH.md)。
- 🧩 **Skill**：加载本地 `SKILL.md` 指令并接入统一的 `/task` 工作流，详见[文档](static/doc/skills_ZH.md)。
- 🛠️ **对话式系统操作**：在 `/task` 工作流内用自然语言管理运行参数、MCP、Skill、定时任务，并使用安全边界执行命令和文件操作，详见[文档](static/doc/conversation_config_ZH.md)。
- 🌊 **RAG（检索增强生成）**：支持RAG以填充上下文，详见[文档](static/doc/rag_ZH.md)。
- 🌞 **管理平台（AdminPlatform）**：使用管理平台来管理MuseBot，详见[文档](static/doc/admin_ZH.md)。
- 🌛 **注册中心**：支持服务注册，机器人实例可自动注册，详见 [文档](static/doc/register_ZH.md)
- 🧩 **插件化扩展**：通过 Provider / Channel 注册表接入新模型与新聊天渠道，新增一个文件即可，详见 [文档](static/doc/plugin_ZH.md)
- 🛟 **模型层韧性**：主模型故障自动降级到其它已配置厂商，内部调用可走便宜的辅助模型，详见 [文档](static/doc/failover_ZH.md)
- 🌈 **监控数据**：支持监控数据，详见[文档](static/doc/metrics_ZH.md)。
- 🐶 **Cron**: 定时触发模型，详见[文档](static/doc/cron_ZH.md).

---

## 支持平台

| 平台                 | 支持情况 | 简要说明                                                            | 文档 / 链接                                                                                |
|--------------------|:----:|-----------------------------------------------------------------|----------------------------------------------------------------------------------------|
| 🟦 **Telegram**    |  ✅   | 支持 Telegram 机器人（基于 go-telegram-bot-api，可处理命令、内联按钮、ForceReply 等） | [文档](https://github.com/yincongcyincong/MuseBot/blob/main/README_ZH.md)                |
| 🌈 **Discord**     |  ✅   | 支持 Discord 机器人                                                  | [文档](static/doc/discord_ZH.md)    |
| 🌛 **Web API**     |  ✅   | 提供 HTTP/Web API 与 LLM 交互（适合构建自己的前端或后端集成）                        | [文档](static/doc/web_api_ZH.md)    |
| 🔷 **Slack**       |  ✅   | 支持 Slack（Socket Mode / Events API / Block Kit 交互）               | [文档](static/doc/slack_ZH.md)      |
| 🟣 **Lark（飞书）**    |  ✅   | 支持 Lark 长连接与消息处理（基于 larksuite SDK，支持图片/音频下载与消息更新）               | [文档](static/doc/lark_ZH.md)       |
| 🆙 **钉钉**          |  ✅   | 支持钉钉长链接服务                                                       | [文档](static/doc/dingding_ZH.md)   |
| ⚡️ **Work WeChat** |  ✅   | 支持企业微信触发大模型                                                     | [文档](static/doc/com_wechat_ZH.md) |
| ⚡️ **QQ**          |  ✅   | 支持QQ机器人触发大模型                                                    | [文档](static/doc/qq_ZH.md)         |
| ⚡️ **WeChat**      |  ✅   | 支持微信触发大模型                                                       | [文档](static/doc/wechat_ZH.md)     |

## 支持的大型语言模型

> **说明**：所有模型统一走 **OpenAI 兼容接口格式**（OpenAI-compatible API）。
> **阿里云（通义千问）** 和 **火山引擎（豆包/vol）** 为保留并完整支持的模型源；第三方中转站
> （OpenRouter / OrcaRouter / 302.AI）已移除。

| 模型                  | 提供方          | 文本生成 | 图片生成 | 视频生成 | 识别照片 | 返回语音 | 链接                                                                                                           |
|---------------------|--------------|------|:----:|:----:|:----:|-----:|--------------------------------------------------------------------------------------------------------------|
| 🐦 **Doubao**       | 字节跳动 (vol)   | ✅    |  ✅   |  ✅   |  ✅   |    ✅ | [文档](https://www.volcengine.com/)                                                                            |
| 🐦 **Qwen**         | 阿里云          | ✅    |  ✅   |  ✅   |  ✅   |    ✅ | [文档](https://bailian.console.aliyun.com/?spm=5176.12818093_47.overview_recent.1.663b2cc9wXXcVC&tab=api#/api) |
| 🌟 **Gemini**       | 谷歌           | ✅    |  ✅   |  ✅   |  ✅   |    ✅ | [文档](https://gemini.google.com/app)                                                                          |
| 💬 **ChatGPT**      | OpenAI       | ✅    |  ✅   |  ❌   |  ✅   |    ✅ | [文档](https://chat.openai.com)                                                                                |
| 🧠 **DeepSeek**     | DeepSeek     | ✅    |  ❌   |  ❌   |  ❌   |    ❌ | [文档](https://www.deepseek.com/)                                                                              |
| 🌐 **ChatAnywhere** | ChatAnywhere | ✅    |  ✅   |  ❌   |  ✅   |    ❌ | [文档](https://api.chatanywhere.tech/#/)                                                                       |

## 🤖 文本示例

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/f6b5cdc7-836f-410f-a784-f7074a672c0e" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/621861a4-88d1-4796-bf35-e64698ab1b7b" />

## 🎺 多模态示例

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b4057dce-9ea9-4fcc-b7fa-bcc297482542" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/67ec67e0-37a4-4998-bee0-b50463b87125" />

---

## 📥 安装

1. **克隆仓库**
   ```sh
   git clone https://github.com/yincongcyincong/MuseBot.git
   cd MuseBot
   ```

2. **安装依赖**
   ```sh
   go mod download
   ```

3. **设置环境变量**
   ```sh
   export TELEGRAM_BOT_TOKEN="你的Telegram Bot Token"
   export DEEPSEEK_TOKEN="你的DeepSeek API密钥"
   ```

---

## 🚀 使用方法

在本地运行：

```sh
go run main.go -telegram_bot_token=telegram-bot-token -deepseek_token=deepseek-auth-token
```

使用 Docker Hub 镜像运行：

> **安全提示**：请勿将管理平台直接暴露到公网。首次登录后立即修改默认密码。已有部署请保留原来的数据挂载，详见[安全部署](#安全部署)。

```sh
docker pull jackyin0822/musebot:latest
docker run -d -v musebot-data:/app/data \
  -e TELEGRAM_BOT_TOKEN="你的Telegram Bot Token" \
  -e DEEPSEEK_TOKEN="你的DeepSeek API密钥" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
  --name my-bot jackyin0822/musebot:latest
```

阿里云镜像

```sh
docker pull crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot:latest
docker run -d -v musebot-data:/app/data \
  -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
  -e DEEPSEEK_TOKEN="deepseek-auth-token" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
  --name my-bot crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot:latest
```

[命令行参数说明](static/doc/param_conf_ZH.md)

---

## ⚙️ 配置项

如果用参数形式，使用小写加下划线形式，比如./MuseBot -telegram_bot_token=xxx

| 环境变量名字                          | 描述                                                                                  | 默认值                   |
|---------------------------------|-------------------------------------------------------------------------------------|-----------------------|
| **TELEGRAM_BOT_TOKEN**          | Telegram 机器人 Token                                                                  | -                     |
| **DISCORD_BOT_TOKEN**           | Discord 机器人 Token                                                                   | -                     |
| **SLACK_BOT_TOKEN**             | Slack 机器人 Bot Token                                                                 | -                     |
| **SLACK_APP_TOKEN**             | Slack App-level Token                                                               | -                     |
| **LARK_APP_ID**                 | 飞书 App ID                                                                           | -                     |
| **LARK_APP_SECRET**             | 飞书 App Secret                                                                       | -                     |
| **DING_CLIENT_ID**              | 钉钉 App Key / Client ID                                                              | -                     |
| **DING_CLIENT_SECRET**          | 钉钉 App Secret                                                                       | -                     |
| **COM_WECHAT_TOKEN**            | 企业微信 Token                                                                          | -                     |
| **COM_WECHAT_ENCODING_AES_KEY** | 企业微信 EncodingAESKey                                                                 | -                     |
| **COM_WECHAT_CORP_ID**          | 企业微信 CorpID                                                                         | -                     |
| **COM_WECHAT_SECRET**           | 企业微信 Secret                                                                         | -                     |
| **COM_WECHAT_AGENT_ID**         | 企业微信 AgentID                                                                        | -                     |
| **WECHAT_APP_ID**               | 微信公众号 AppID                                                                         | -                     |
| **WECHAT_APP_SECRET**           | 微信公众号 AppSecret                                                                     | -                     |
| **WECHAT_ENCODING_AES_KEY**     | 微信公众号 EncodingAESKey                                                                | -                     |
| **WECHAT_TOKEN**                | 微信公众号 Token                                                                         | -                     |
| **WECHAT_ACTIVE**               | 是否启用公众号消息监听（true/false）                                                             | false                 |
| **QQ_APP_ID**                   | QQ 开放平台 AppID                                                                       | -                     |
| **QQ_APP_SECRET**               | QQ 开放平台 AppSecret                                                                   | -                     |
| **QQ_ONEBOT_RECEIVE_TOKEN**     | ONEBOT → MuseBot 事件推送 token                                                         | MuseBot               |
| **QQ_ONEBOT_SEND_TOKEN**        | MuseBot → ONEBOT 消息发送 token                                                         | MuseBot               |
| **QQ_ONEBOT_HTTP_SERVER**       | ONEBOT HTTP 服务地址                                                                    | http://127.0.0.1:3000 |
| **DEEPSEEK_TOKEN**              | DeepSeek API Key                                                                    | -                     |
| **OPENAI_TOKEN**                | OpenAI API Key                                                                      | -                     |
| **GEMINI_TOKEN**                | Google Gemini Token                                                                 | -                     |
| **ALIYUN_TOKEN**                | 阿里云百炼 Token [doc](https://bailian.console.aliyun.com/#/doc/?type=model&url=2840915) | -                     |
| **VOL_TOKEN**                   | 火山引擎通用 Token [doc](https://www.volcengine.com/docs/82379/1399008#b00dee71)          | -                     |
| **VOLC_AK**                     | 火山引擎多媒体 AK [doc](https://www.volcengine.com/docs/6444/1340578)                      | -                     |
| **VOLC_SK**                     | 火山引擎多媒体 SK [doc](https://www.volcengine.com/docs/6444/1340578)                      | -                     |
| **ERNIE_AK**                    | 百度文心大模型 AK [doc](https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Sly8bm96d)            | -                     |
| **ERNIE_SK**                    | 百度文心大模型 SK [doc](https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Sly8bm96d)            | -                     |
| **CUSTOM_URL**                  | 自定义 LLM API 地址                                                                      |                       |
| **OLLAMA_URL**                  | Ollama 服务地址（ollama 类型时优先于 CUSTOM_URL）                                            | http://localhost:11434/                                |
| **TYPE**                        | LLM 类型（deepseek/openai/gemini/vol/chatanywhere/aliyun/ollama），均走 OpenAI 兼容格式         | deepseek              |
| **MEDIA_TYPE**                  | 图片/视频生成模型来源（openai/gemini/vol/aliyun），均走 OpenAI 兼容格式                                | vol                   |
| **DB_TYPE**                     | 数据库类型（sqlite3/mysql）                                                                | sqlite3               |
| **DB_CONF**                     | 数据库配置路径或连接字符串。启动时会自动把旧版本的表升级到当前结构，修改已有 SQLite 库前会在旁边写一份 `.bak-时间` 备份；MySQL 请在升级前自行备份 | ./data/muse_bot.db    |
| **LLM_PROXY**                   | LLM 网络代理（如 http://127.0.0.1:7890）                                                   | -                     |
| **ROBOT_PROXY**                 | 机器人访问代理（如 http://127.0.0.1:7890）                                                    | -                     |
| **LANG**                        | 语言（en/zh）                                                                           | en                    |
| **TOKEN_PER_USER**              | 每个用户可用的最大 token 数，0为不限制token                                                        | 10000                 |
| **MAX_USER_CHAT**               | 每个用户可同时存在的最大对话数                                                                     | 2                     |
| **OPENAI_API_KEYS**             | OpenAI 兼容接口的调用密钥，格式 `名称:密钥`，逗号分隔。为空时关闭 `/v1/chat/completions`，详见[文档](static/doc/openai_api_ZH.md) | -                     |
| **HTTP_HOST**                   | MuseBot HTTP 服务监听端口                                                                 | :36060                |
| **USE_TOOLS**                   | 是否启用 Function Call 工具（true/false）                                                   | false                 |
| **MAX_QA_PAIR**                 | 上下文保留问答对数量                                                                          | 100                   |
| **CHARACTER**                   | AI 的人格设定描述                                                                          | -                     |
| **CRT_FILE**                    | HTTPS 公钥文件路径                                                                        | -                     |
| **KEY_FILE**                    | HTTPS 私钥文件路径                                                                        | -                     |
| **CA_FILE**                     | HTTPS CA 证书路径                                                                       | -                     |
| **ADMIN_USER_IDS**              | 管理员用户 ID，逗号分隔；只有管理员能使用 shell 工具                                            | -                     |
| **ALLOWED_USER_IDS**            | 允许使用的用户 ID，逗号分隔；空=全部可用；0=全部禁用                                                       | -                     |
| **ALLOWED_GROUP_IDS**           | 允许使用的群组 ID，逗号分隔；空=全部可用；0=全部禁用                                                       | -                     |
| **BOT_NAME**                    | Bot 名称                                                                              | MuseBot               |
| **CHAT_ANY_WHERE_TOKEN**        | ChatAnyWhere 平台 Token                                                               | -                     |
| **SMART_MODE**                  | 自动检测你想生成什么样的内容，并将多步骤任务自动路由到 `/task`                                                | true                  |
| **WEB_SEARCH_PROVIDER** | [任务联网搜索](#任务联网搜索)服务，用逗号分隔多个时按顺序回退 | `default` |
| **SEND_MCP_RES**                | 是否发送mcp的请求结果                                                                        | false                 |
| **TASK_AUTO_APPROVE**           | 任务工具操作（命令执行、配置修改）自动同意，无需输入 /y 确认                                | false                 |
| **DEFAULT_MODEL**               | 用户默认使用的文本模型                                                                         | -                     |
| **CONFIG**                      | 指定 json 配置文件路径，文件中的配置优先于命令行参数，环境变量优先于配置文件                    | -                     |

### 配置文件启动

不想传一长串参数/环境变量时，可以写一个 json 配置文件，用 `-conf` 参数或 `CONFIG` 环境变量指定：

```sh
go run main.go -conf=conf/examples/telegram_deepseek.json

docker run -d -v musebot-data:/app/data \
  -v /home/user/mybot.json:/app/mybot.json \
  -e CONFIG="/app/mybot.json" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 --name my-bot jackyin0822/musebot:latest
```

配置文件支持两种格式：

**扁平格式**（推荐，顶层直接写基础配置项，key 同环境变量的小写下划线形式）：

```json
{
  "telegram_bot_token": "your-telegram-bot-token",
  "type": "deepseek",
  "deepseek_token": "your-deepseek-api-key",
  "smart_mode": true,
  "admin_user_ids": {"123456789": true}
}
```

**分区格式**（与 [管理后台](static/doc/admin_ZH.md) 持久化的配置文件相同，`base`/`llm`/`audio`/`photo`/`video`/`rag`/`tools`/`register` 分区，可精细控制每个分区参数）：

```json
{
  "base": {
    "telegram_bot_token": "your-telegram-bot-token",
    "type": "deepseek",
    "deepseek_token": "your-deepseek-api-key"
  },
  "llm": {
    "temperature": 0.7
  }
}
```

优先级：**环境变量 > 配置文件 > 命令行参数 > 默认值**。配置文件里没写的项沿用默认值，修改配置文件后重启生效。

[conf/examples/](conf/examples/) 里有几个经典配置可以直接复制修改：

| 文件                            | 场景                                                |
|---------------------------------|-----------------------------------------------------|
| `telegram_deepseek.json`        | Telegram + DeepSeek，最简入门                        |
| `telegram_glm_thirdparty.json`  | Telegram + 智谱 GLM（第三方 OpenAI 兼容），开启 smart_mode + 任务自动同意 |
| `discord_openai.json`           | Discord + OpenAI，开启 Function Call 和流式输出      |
| `lark_aliyun.json`              | 飞书 + 阿里云百炼                                    |
| `dingtalk_deepseek.json`        | 钉钉 + DeepSeek，开启 smart_mode                     |
| `full_nested.json`              | 分区格式完整示例（base + llm + tools）               |

### 其他配置

[模型采样](static/doc/deepseekconf_ZH.md) · [图片](static/doc/photoconf_ZH.md) · [视频](static/doc/videoconf_ZH.md) · [语音](static/doc/audioconf_ZH.md) · [进阶配置](static/doc/advanced_ZH.md)

---

## 💬 命令

### `/clear`

清除与 DeepSeek 的历史对话记录，用于上下文清理。

### `/retry`

重试上一次问题。

### `/stop`

停止正在生成的回复或 `/task` 任务。只影响同一会话里你自己发起的请求。

### `/txt_type /photo_type /video_type /rec_type`

选择你想用的 文字/图片/视频的 模型类型.      
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b001e178-4c2a-4e4f-a679-b60be51a776b" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/ad7c3b84-b471-418b-8fe7-05af53893842" />

### `/txt_model /img_model /video_model /rec_model`

选择具体的模型名称.      
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/882f7766-c237-45e7-b0d1-9035fc65ff73" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/276af04a-d602-470e-b2c1-ba22e16225b0" />

### `/mode`

展示正在使用的模型信息
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/47fb4043-7385-4f81-b8f9-83f8352b81f9" />

### `/state`

统计用户的 Token 使用量，总量、今天、近 7 天和近 30 天分别显示输入和输出 Token。额度按总量扣减。

<img width="400" src="https://github.com/user-attachments/assets/0814b3ac-dcf6-4ec7-ae6b-3b8d190a0132"  alt=""/>

### `/photo` `/edit_photo`

<img width="400" src="https://github.com/user-attachments/assets/c8072d7d-74e6-4270-8496-1b4e7532134b"  alt=""/>        

/edit_photo 支持编辑图片。     
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b26c123a-8a61-4329-ba31-9b371bd9251c" />

### `/video`

<img width="400" src="https://github.com/user-attachments/assets/884eeb48-76c4-4329-9446-5cd3822a5d16"  alt=""/>

### `/chat`

在群组中使用 `/chat` 命令与机器人对话，无需将机器人设置为管理员。

<img width="400" src="https://github.com/user-attachments/assets/00a0faf3-6037-4d84-9a33-9aa6c320e44d"  alt=""/>

### `/help`

显示帮助信息。

<img width="400" src="https://github.com/user-attachments/assets/869e0207-388b-49ca-b26a-378f71d58818"  alt=""/>


---

## 🚀 Docker 部署

镜像内由 supervisord 同时运行**两个进程**：MuseBot 主服务和 MuseBotAdmin 管理平台，任一进程崩溃都会自动重启。

1. **构建 Docker 镜像**
   ```sh
   docker build -t musebot .
   ```

2. **运行容器**
   ```sh
   docker run -d -v musebot-data:/app/data \
     -e TELEGRAM_BOT_TOKEN="你的Telegram Bot Token" \
     -e DEEPSEEK_TOKEN="你的DeepSeek API密钥" \
     -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
     --name my-bot musebot
   ```

3. **端口与数据卷**
   - Skill 默认从 `/app/data/skills` 加载。已有目录可用 `SKILL_PATH` 指定。镜像内的 MCP 配置默认为空。使用自定义配置时，将包含 `mcp.json` 的目录挂载到 `/app/conf/mcp`，确保 `appuser` 有读取权限。
   - 需要构建代理时，在终端设置 `https_proxy` 并传入 `--build-arg https_proxy`。构建期间保持 TLS 证书校验。
   - `/app/data`：务必挂载持久化——sqlite 数据库、管理端数据库（`muse_bot_admin.db`）、媒体文件、自动生成的管理端会话密钥都在这里。
   - `36060`：主服务 HTTP（webhook 回调、配置接口、SSE 对话）。
   - `18080`：管理平台 Web 界面。
   - 镜像已预装 `ffmpeg`/`ffprobe`、`nodejs`/`npm` 和 `libopus`，语音、视频、Skill 功能开箱即用。

### 安全部署

示例将两个端口都[映射到宿主机的回环地址](https://docs.docker.com/engine/network/port-publishing/)。管理平台可以修改机器人配置和管理 MCP 服务，请勿直接向公网开放 `18080`。

- **首次登录**：在宿主机打开 [管理平台](http://127.0.0.1:18080)，使用初始用户名 `admin` 和密码 `admin` 登录。立即换成独立的强密码，请勿跳过改密提示。同一 IP 连续失败 5 次，或同一用户名失败 20 次，会锁定 15 分钟。
- **远程管理**：在自己的电脑上运行 `ssh -N -L 127.0.0.1:18080:127.0.0.1:18080 user@server`，将 `user@server` 替换为服务器的 SSH 用户和地址。保持连接，在本机浏览器打开上述地址。使用反向代理时，请启用 HTTPS 并配置额外的身份验证。
- **公网 Webhook**：如需接收外部回调，在宿主机上用 HTTPS 反向代理只转发所需的回调路径到 `127.0.0.1:36060`。不要公开整个主服务或配置接口。Webhook 触发的任务不算管理员，不能使用 `shell`、`bot_config` 和 Playwright 的 `browser_run_code`。
- **OpenAI 兼容接口**：配置 `openai_api_keys` 后，可用 OpenAI SDK 调用 `/v1/chat/completions`。对外开放时只转发 `/v1/` 路径，详见[文档](static/doc/openai_api_ZH.md)。
- **已有部署**：先限制外部访问，再按示例重建容器以更新端口映射。保留原有的 `/app/data` 挂载和环境变量，避免切换到空数据库。若仍在使用默认密码，请立即修改并检查有无陌生的 MCP 服务。

详见[管理平台文档](static/doc/admin_ZH.md)。

---

## 任务联网搜索

内置工具 `web_search` 默认可用，每次最多返回 8 条结果，包含标题、来源链接和可选摘要。

| `WEB_SEARCH_PROVIDER` | 搜索服务 | API 密钥 |
|---|---|---|
| `default` | 优先使用 DuckDuckGo，没有可用结果时尝试 Bing | 无需 |
| `parallel` | [Parallel Search MCP](https://docs.parallel.ai/integrations/mcp/search-mcp)，仅搜索，使用 Fast 模式 | 无需 |
| `keenable` | [Keenable](https://docs.keenable.ai/api-reference/search) | 可选 `KEENABLE_API_KEY` |
| `outcrawl` | [Outcrawl](https://outcrawl.ai) | 必填 `OUTCRAWL_API_KEY` |
| `specstream` | [SpecStream](https://specstream.ai/search-api) | 必填 `SPECSTREAM_API_KEY` |
| `sofya` | [Sofya](https://sofya.co/docs) | 必填 `SOFYA_API_KEY` |
| `searchapi` | [SearchApi](https://www.searchapi.io/docs/google)（Google 搜索结果） | 必填 `SEARCHAPI_API_KEY` |
| `serpapi` | [SerpApi](https://serpapi.com/google-light-api)（Google 搜索结果） | 必填 `SERPAPI_API_KEY` |
| `tinyfish` | [TinyFish Search](https://docs.tinyfish.ai/tinysearch/api/search) | 必填 `TINYFISH_API_KEY` |
| `contextdev` | [Context.dev](https://docs.context.dev/search/overview)（网页搜索） | 必填 `CONTEXT_DEV_API_KEY` |
| `olostep` | [Olostep Search](https://docs.olostep.com/features/search) | 必填 `OLOSTEP_API_KEY` |
| `webrouter` | [WebRouter CLI](https://docs.webrouter.net/cli)，支持搜索和网页读取 | 无需 |
| `disabled` | 关闭内置搜索，不影响自定义 MCP 服务 | — |

以 Outcrawl 为例，在启动 MuseBot 前设置以下环境变量。

```bash
export WEB_SEARCH_PROVIDER=outcrawl
export OUTCRAWL_API_KEY="your-api-key"
```

环境变量 `WEB_SEARCH_PROVIDER` 优先于已保存的 `tools.web_search_provider` 配置。首次安装时也可以传入启动参数 `-web_search_provider=outcrawl`。用逗号分隔多个服务即可按顺序回退，例如 `WEB_SEARCH_PROVIDER=tinyfish,olostep,default`：前一个缺少密钥、额度用完或请求失败时，自动尝试下一个，全部失败才向任务返回错误，错误里会列出每个服务的原因。只配置一个服务时，失败直接返回该服务的错误。列表中出现未知服务名时整项配置无效，不会发出任何请求。列表包含 `webrouter` 时启用 `web_read`。

- Parallel 在同一次 `/task` 或 `/mcp` 运行中为各个智能体和重试请求复用同一个匿名会话 ID，匿名调用受服务方限制。
- Keenable 未配置密钥时按 IP 限流，并[记录查询内容、IP 地址和 User-Agent](https://docs.keenable.ai/authentication#try-it-without-a-key)。
- SearchApi 原样返回 Google 搜索结果。部分结果链接是 Google 跳转链接（`https://www.google.com/goto?url=...`），在浏览器中打开后会跳转到来源网页；如果 SearchApi 提供了来源域名，标题末尾会注明。
- TinyFish 请求会带上 `X-TF-Client-Name: musebot`，便于 TinyFish 识别来自 MuseBot 的流量。
- 仅在选中并调用 Context.dev 时，才会向其发送查询。每次调用最多请求 8 条网页搜索结果，使用账户的[搜索额度](https://docs.context.dev/account/credits)；不会请求高亮片段、读取结果网页或退回到无密钥搜索。

### WebRouter

用 `pip install webrouter` 安装命令行工具，或在已安装 uvx 时设置 `WEBROUTER_COMMAND="uvx --from webrouter webrouter"`。设置 `WEB_SEARCH_PROVIDER=webrouter` 或传入 `-web_search_provider=webrouter` 启用。

默认 Docker 镜像不包含此工具。以下命令默认安装 WebRouter 0.19.0，可追加 `--build-arg WEBROUTER_VERSION=X.Y.Z` 指定其他版本。运行新镜像时给 `docker run` 加上 `-e WEB_SEARCH_PROVIDER=webrouter`。

```sh
docker build --build-arg WITH_WEBROUTER=true -t musebot:webrouter .
```

MuseBot 使用 `webrouter search --max-cost 0`，仅向子进程传递必要的环境变量，排除 MuseBot 的 API 密钥。只有此服务会为搜索智能体启用 `web_read`。它通过 `webrouter extract --format markdown` 读取一个公开的 HTTP 或 HTTPS 地址，最多返回 20,000 个字符。读取前会检查主机名和直接填写的 IP 地址，不解析 DNS。

WebRouter 会将查询或网址发送给所选后端。网页提取失败时可尝试其他免密钥后端。全部失败时，智能体收到错误并保留搜索摘要。

## 🤝 贡献

欢迎提交 Issue 和 Pull Request，一起优化和改进本项目！🚀

## 群聊

telegram群: https://t.me/+WtaMcDpaMOlhZTE1

QQ群：1031411708

---

## 感谢

感谢阮一峰老师的weekly，很荣幸能登榜：https://github.com/ruanyf/weekly
感谢linux.do 社区，佬友们很给力，给一个我的介绍贴链接：https://linux.do/t/topic/1128110
感谢reddit社区，虽然封了我几个subreddit：https://www.reddit.com/

## 📜 开源协议

MIT License © 2025 Jack Yin
