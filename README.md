<div align="center" id="MuseBot">

<a href="https://github.com/yincongcyincong/MuseBot" title="MuseBot">
  <img src="/static/logo.png" alt="MuseBot Banner" width="50%">
</a>

🚀 Connect your communication app to AI in just one minute

[![GitHub Stars](https://img.shields.io/github/stars/yincongcyincong/MuseBot?style=flat-square&logo=github&color=yellow)](https://github.com/yincongcyincong/MuseBot/stargazers)
[![GitHub Forks](https://img.shields.io/github/forks/yincongcyincong/MuseBot?style=flat-square&logo=github&color=blue)](https://github.com/yincongcyincong/MuseBot/network/members)
[![License](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](https://github.com/yincongcyincong/MuseBot/blob/main/LICENSE)
[![Docker](https://img.shields.io/badge/Docker-deploy-2496ED?style=flat-square&logo=docker&logoColor=white)](https://hub.docker.com/search?q=musebot)
[![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-auto-2088FF?style=flat-square&logo=github-actions&logoColor=white)](https://github.com/yincongcyincong/MuseBot/actions)

</div>

# MuseBot

MuseBot connects chat platforms such as Telegram, Discord, Slack and WeChat to language models including OpenAI, DeepSeek and Gemini.

[中文](README_ZH.md) · [Русский](README_RU.md) · [All guides](static/doc/README.md) · [Secure deployment](#secure-deployment) · [Web search](#task-web-search) · [Architecture](ARCHITECTURE.md)

## 🚀 Features

- 🤖 **AI Responses**: Uses LLM API for chatbot replies.
- ⏳ **Streaming Output**: Sends responses in real-time to improve user experience.
- 🧠 **Long-term Memory**: remembers user facts across conversations and injects them into context; accumulated history
  auto-compresses when it grows too long, see [advanced config](static/doc/advanced.md).
- 💬 **Chat Experience**: typing indicator while the LLM generates and message reactions on completion (supported platforms).
- 🏗 **Easy Deployment**: Run locally or deploy to a cloud server.
- 👀 **Identify Image**: use image to communicate with LLM,
  see [doc](static/doc/imageconf.md).
- 📄 **Identify Document**: send txt/pdf/docx/xlsx/csv/html/md documents and ask questions; chat media is stored
  locally per conversation, see [doc](static/doc/document.md).
- 🎺 **Support Voice**: use voice to communicate with LLM,
  see [doc](static/doc/audioconf.md).
- 🐂 **Function Call**: transform mcp protocol to function call,
  see [doc](static/doc/functioncall.md).
- 🧩 **Skills**: load local `SKILL.md` instructions into the unified `/task` workflow,
  see [doc](static/doc/skills.md).
- 🛠️ **Conversational System Operations**: inside the `/task` workflow, manage runtime settings, MCP, skills, and cron jobs, and run commands and file operations inside safety boundaries,
  see [doc](static/doc/conversation_config.md).
- 🌊 **RAG**: Support Rag to fill context,
  see [doc](static/doc/rag.md).
- 🌞 **AdminPlatform**: Use platform to manage MuseBot,
  see [doc](static/doc/admin.md).
- 🌛 **Register**: With the service registration module, robot instances can be automatically registered to the
  registration center [doc](static/doc/register.md)
- 🧩 **Plugins**: Wire up new LLM providers and chat channels through the provider / channel registries — one file per
  extension, see [doc](static/doc/plugin.md)
- 🛟 **Model-layer resilience**: automatically fail over from the primary model to other configured providers, and route
  internal calls to a cheap utility model, see [doc](static/doc/failover.md)
- 🌈 **Metrics**: Support Metrics for monitoring,
  see [doc](static/doc/metrics.md).
- 🐶 **Cron**: Support Cron to trigger LLM,
  see [doc](static/doc/cron.md).

## Usage Video

easiest way to use: https://www.youtube.com/watch?v=4UHoKRMfNZg     
deepseek: https://www.youtube.com/watch?v=kPtNdLjKVn0   
gemini: https://www.youtube.com/watch?v=7mV9RYvdE6I    
chatgpt: https://www.youtube.com/watch?v=G_DZYMvd5Ug

## 📸 Support Platform

| Platform             | Supported | Description                                                                                                           | Docs / Links                                                                          |
|----------------------|:---------:|-----------------------------------------------------------------------------------------------------------------------|---------------------------------------------------------------------------------------|
| 🟦 **Telegram**      |     ✅     | Supports Telegram bot (go-telegram-bot-api based, handles commands, inline buttons, ForceReply, etc.)                 | [Docs](https://github.com/yincongcyincong/MuseBot)                                    |
| 🌈 **Discord**       |     ✅     | Supports Discord bot                                                                                                  | [Docs](static/doc/discord.md)    |
| 🌛 **Web API**       |     ✅     | Provides HTTP/Web API for interacting with LLM (great for custom frontends/backends)                                  | [Docs](static/doc/web_api.md)    |
| 🔷 **Slack**         |     ✅     | Supports Slack (Socket Mode / Events API / Block Kit interactions)                                                    | [Docs](static/doc/slack.md)      |
| 🟣 **Lark (Feishu)** |     ✅     | Supports Lark long connection & message handling (based on larksuite SDK, with image/audio download & message update) | [Docs](static/doc/lark.md)       |
| 🆙 **DingDing**      |     ✅     | Supports Dingding long connection                                                                                     | [Docs](static/doc/dingding.md)   |
| ⚡️ **Work WeChat**   |     ✅     | Support Work WeChat http callback to trigger LLM                                                                      | [Docs](static/doc/com_wechat.md) |
| 🌞 **QQ**            |     ✅     | Support QQ http callback to trigger LLM                                                                               | [Docs](static/doc/qq.md)         |
| 🚇 **Wechat**        |     ✅     | Support Wechat http callback to trigger LLM                                                                           | [Docs](static/doc/wechat.md)     |

## Supported Large Language Models

> **NOTE**: All providers are accessed through the **OpenAI-compatible API format** (chat completions, images, audio).
> **Aliyun (Qwen)** and **Vol (Doubao)** are the recommended/fully-supported providers. Third-party relay
> services (OpenRouter / OrcaRouter / 302.AI) have been removed.

| Model               | Provider     | Text Generation | Image Generation | Video Generation | Recognize Photo | TTS | Link                                                                                                          |
|---------------------|--------------|-----------------|:----------------:|:----------------:|----------------:|----:|---------------------------------------------------------------------------------------------------------------|
| 🐦 **Doubao**       | ByteDance (vol) | ✅            |        ✅         |        ✅         |               ✅ |   ✅ | [doc](https://www.volcengine.com/)                                                                            |
| 🐦 **Qwen**         | Aliyun       | ✅               |        ✅         |        ✅         |               ✅ |   ✅ | [doc](https://bailian.console.aliyun.com/?spm=5176.12818093_47.overview_recent.1.663b2cc9wXXcVC&tab=api#/api) |
| 🌟 **Gemini**       | Google       | ✅               |        ✅         |        ✅         |               ✅ |   ✅ | [doc](https://gemini.google.com/app)                                                                          |
| 💬 **ChatGPT**      | OpenAI       | ✅               |        ✅         |        ❌         |               ✅ |   ✅ | [doc](https://chat.openai.com)                                                                                |
| 🧠 **DeepSeek**     | DeepSeek     | ✅               |        ❌         |        ❌         |               ❌ |   ❌ | [doc](https://www.deepseek.com/)                                                                              |
| 🌐 **ChatAnywhere** | ChatAnywhere | ✅               |        ✅         |        ❌         |               ✅ |   ❌ | [doc](https://api.chatanywhere.tech/#/)                                                                       |

## 🤖 Text Example

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/f6b5cdc7-836f-410f-a784-f7074a672c0e" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/621861a4-88d1-4796-bf35-e64698ab1b7b" />

## 🎺 Multimodal Example

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b4057dce-9ea9-4fcc-b7fa-bcc297482542" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/67ec67e0-37a4-4998-bee0-b50463b87125" />

## 📥 Installation

1. **Clone the repository**
   ```sh
   git clone https://github.com/yincongcyincong/MuseBot.git
   cd MuseBot
    ```
2. **Install dependencies**
   ```sh
    go mod download
    ```

3. **Set up environment variables**
   ```sh
    export TELEGRAM_BOT_TOKEN="your_telegram_bot_token"
    export DEEPSEEK_TOKEN="your_deepseek_api_key"
    ```

## 🚀 Usage

Run the bot locally:

   ```sh
    go run main.go -telegram_bot_token=telegram-bot-token -deepseek_token=deepseek-auth-token
   ```

Use Docker

> **Security** — Keep the admin console off the public internet. Change the default password immediately after signing in. For existing installations, keep your original data mount. See [Secure deployment](#secure-deployment).

```sh
docker pull jackyin0822/musebot:latest
docker run -d -v musebot-data:/app/data \
  -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
  -e DEEPSEEK_TOKEN="deepseek-auth-token" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
  --name my-bot jackyin0822/musebot:latest
```

Aliyun mirror

```sh
docker pull crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot:latest
docker run -d -v musebot-data:/app/data \
  -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
  -e DEEPSEEK_TOKEN="deepseek-auth-token" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
  --name my-bot crpi-i1dsvpjijxpgjgbv.cn-hangzhou.personal.cr.aliyuncs.com/jackyin0822/musebot:latest
```

[Command-line parameters](static/doc/param_conf.md)

## ⚙️ Configuration

Use the environment variables below or pass lowercase flags with underscores, such as `./MuseBot -telegram_bot_token=xxx`.

| Variable Name                   | Description                                                                                  | Default Value                                          |
|---------------------------------|----------------------------------------------------------------------------------------------|--------------------------------------------------------|
| **TELEGRAM_BOT_TOKEN**          | Telegram bot token                                                                           | -                                                      |
| **DISCORD_BOT_TOKEN**           | Discord bot token                                                                            | -                                                      |
| **SLACK_BOT_TOKEN**             | Slack bot token                                                                              | -                                                      |
| **SLACK_APP_TOKEN**             | Slack app-level token                                                                        | -                                                      |
| **LARK_APP_ID**                 | Lark (Feishu) App ID                                                                         | -                                                      |
| **LARK_APP_SECRET**             | Lark (Feishu) App Secret                                                                     | -                                                      |
| **DING_CLIENT_ID**              | DingTalk App Key / Client ID                                                                 | -                                                      |
| **DING_CLIENT_SECRET**          | DingTalk App Secret                                                                          | -                                                      |
| **COM_WECHAT_TOKEN**            | WeCom (Enterprise WeChat) token                                                              | -                                                      |
| **COM_WECHAT_ENCODING_AES_KEY** | WeCom EncodingAESKey                                                                         | -                                                      |
| **COM_WECHAT_CORP_ID**          | WeCom CorpID                                                                                 | -                                                      |
| **COM_WECHAT_SECRET**           | WeCom App Secret                                                                             | -                                                      |
| **COM_WECHAT_AGENT_ID**         | WeCom Agent ID                                                                               | -                                                      |
| **WECHAT_APP_ID**               | WeChat Official Account AppID                                                                | -                                                      |
| **WECHAT_APP_SECRET**           | WeChat Official Account AppSecret                                                            | -                                                      |
| **WECHAT_ENCODING_AES_KEY**     | WeChat Official Account EncodingAESKey                                                       | -                                                      |
| **WECHAT_TOKEN**                | WeChat Official Account Token                                                                | -                                                      |
| **WECHAT_ACTIVE**               | Whether to enable WeChat message listening (true/false)                                      | false                                                  |
| **QQ_APP_ID**                   | QQ Open Platform AppID                                                                       | -                                                      |
| **QQ_APP_SECRET**               | QQ Open Platform AppSecret                                                                   | -                                                      |
| **QQ_ONEBOT_RECEIVE_TOKEN**     | Token for ONEBOT → MuseBot event messages                                                    | MuseBot                                                |
| **QQ_ONEBOT_SEND_TOKEN**        | Token for MuseBot → ONEBOT message sending                                                   | MuseBot                                                |
| **QQ_ONEBOT_HTTP_SERVER**       | ONEBOT HTTP server address                                                                   | [http://127.0.0.1:3000](http://127.0.0.1:3000)         |
| **DEEPSEEK_TOKEN**              | DeepSeek API key                                                                             | -                                                      |
| **OPENAI_TOKEN**                | OpenAI API key                                                                               | -                                                      |
| **GEMINI_TOKEN**                | Google Gemini API token                                                                      | -                                                      |
| **ALIYUN_TOKEN**                | Aliyun Bailian token [doc](https://bailian.console.aliyun.com/#/doc/?type=model&url=2840915) | -                                                      |
| **VOL_TOKEN**                   | Volcano Engine general token [doc](https://www.volcengine.com/docs/82379/1399008#b00dee71)   | -                                                      |
| **VOLC_AK**                     | Volcano Engine multimedia access key [doc](https://www.volcengine.com/docs/6444/1340578)     | -                                                      |
| **VOLC_SK**                     | Volcano Engine multimedia secret key [doc](https://www.volcengine.com/docs/6444/1340578)     | -                                                      |
| **ERNIE_AK**                    | Baidu ERNIE large model AK [doc](https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Sly8bm96d)     | -                                                      |
| **ERNIE_SK**                    | Baidu ERNIE large model SK [doc](https://cloud.baidu.com/doc/WENXINWORKSHOP/s/Sly8bm96d)     | -                                                      |
| **CUSTOM_URL**                  | Custom LLM API endpoint                                                                      | [https://api.deepseek.com/](https://api.deepseek.com/) |
| **OLLAMA_URL**                  | Ollama server url (wins over CUSTOM_URL for the ollama type)                                 | http://localhost:11434/                                |
| **TYPE**                        | LLM type (deepseek/openai/gemini/vol/chatanywhere/aliyun/ollama), all via OpenAI-compatible format | deepseek                                         |
| **MEDIA_TYPE**                  | Media generation source (openai/gemini/vol/aliyun), all via OpenAI-compatible format          | vol                                                    |
| **DB_TYPE**                     | Database type (sqlite3/mysql)                                                                | sqlite3                                                |
| **DB_CONF**                     | Database config path or connection string                                                    | ./data/muse_bot.db                                     |
| **LLM_PROXY**                   | LLM network proxy (e.g. [http://127.0.0.1:7890](http://127.0.0.1:7890))                      | -                                                      |
| **ROBOT_PROXY**                 | Bot network proxy (e.g. [http://127.0.0.1:7890](http://127.0.0.1:7890))                      | -                                                      |
| **LANG**                        | Language (en/zh)                                                                             | en                                                     |
| **TOKEN_PER_USER**              | Max tokens allowed per user, 0 means no limit                                                | 10000                                                  |
| **MAX_USER_CHAT**               | Maximum concurrent chats per user                                                            | 2                                                      |
| **OPENAI_API_KEYS**             | Comma-separated `name:key` pairs for the OpenAI-compatible API. Empty disables `/v1/chat/completions`, see the [guide](static/doc/openai_api.md) | -                                                      |
| **HTTP_HOST**                   | MuseBot HTTP server port                                                                     | :36060                                                 |
| **USE_TOOLS**                   | Enable function-calling tools (true/false)                                                   | false                                                  |
| **MAX_QA_PAIR**                 | Max number of question-answer pairs to keep as context                                       | 100                                                    |
| **CHARACTER**                   | AI personality description                                                                   | -                                                      |
| **CRT_FILE**                    | HTTPS certificate file path                                                                  | -                                                      |
| **KEY_FILE**                    | HTTPS private key file path                                                                  | -                                                      |
| **CA_FILE**                     | HTTPS CA certificate file path                                                               | -                                                      |
| **ADMIN_USER_IDS**              | Comma-separated admin user IDs; only admins can use the shell tool                           | -                                                      |
| **ALLOWED_USER_IDS**            | Comma-separated user IDs allowed to use the bot; empty = all allowed; 0 = all banned         | -                                                      |
| **ALLOWED_GROUP_IDS**           | Comma-separated group IDs allowed to use the bot; empty = all allowed; 0 = all banned        | -                                                      |
| **BOT_NAME**                    | Bot name                                                                                     | MuseBot                                                |
| **CHAT_ANY_WHERE_TOKEN**        | ChatAnyWhere platform token                                                                  | -                                                      |
| **SMART_MODE**                  | Automatically check what you want to generate (txt/photo/video) and route multi-step tasks to `/task` | true |
| **WEB_SEARCH_PROVIDER** | Provider for [task web search](#task-web-search). Comma-separated providers fall back in order | `default` |
| **SEND_MCP_RES**                | send mcp result to user                                                                      | false                                                  |
| **TASK_AUTO_APPROVE**           | auto approve task tool operations (commands/config changes) without /y confirmation          | false                                                  |
| **DEFAULT_MODEL**               | default txt model                                                                            | -                                                      |
| **CONFIG**                      | path to a json config file; file values beat command-line flags, env vars beat the file       | -                                                      |

### config file

Instead of long flag/env lists, put your configuration in a json file and point the bot at it with `-conf` or the `CONFIG` env var:

```sh
go run main.go -conf=conf/examples/telegram_deepseek.json

docker run -d -v musebot-data:/app/data \
  -v /home/user/mybot.json:/app/mybot.json \
  -e CONFIG="/app/mybot.json" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 --name my-bot jackyin0822/musebot:latest
```

Two formats are supported:

**Flat** (recommended — top-level keys use the lowercased-underscore form of the env names):

```json
{
  "telegram_bot_token": "your-telegram-bot-token",
  "type": "deepseek",
  "deepseek_token": "your-deepseek-api-key",
  "smart_mode": true,
  "admin_user_ids": {"123456789": true}
}
```

**Sectioned** (same layout as the config persisted by the [admin panel](static/doc/admin.md): `base`/`llm`/`audio`/`photo`/`video`/`rag`/`tools`/`register` sections for fine-grained control):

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

Precedence: **env vars > config file > command-line flags > defaults**. Keys missing from the file keep their defaults; restart to apply changes.

[conf/examples/](conf/examples/) ships a few classic configs ready to copy and edit:

| File                            | Scenario                                                        |
|---------------------------------|------------------------------------------------------------------|
| `telegram_deepseek.json`        | Telegram + DeepSeek, simplest setup                              |
| `telegram_glm_thirdparty.json`  | Telegram + Zhipu GLM (third-party OpenAI-compatible), smart_mode + task auto-approval on |
| `discord_openai.json`           | Discord + OpenAI, function call + streaming on                   |
| `lark_aliyun.json`              | Lark + Aliyun Bailian                                            |
| `dingtalk_deepseek.json`        | DingTalk + DeepSeek, smart_mode on                               |
| `full_nested.json`              | Full sectioned example (base + llm + tools)                      |

### CUSTOM_URL

If you are using a self-deployed llm, you can set CUSTOM_URL to route requests to your self-deployed llm.

### DB_TYPE

support sqlite3 or mysql

### DB_CONF

if DB_TYPE is sqlite3, give a file path, such as `./data/telegram_bot.db`
if DB_TYPE is mysql, give a mysql link, such as
`root:admin@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local`, database must be created.

On startup MuseBot upgrades tables from any earlier release. Before changing an existing SQLite database it writes a backup next to it named `<file>.bak-<time>`. Back up MySQL yourself before upgrading.

### LANG

choose a language for bot, English (`en`), Chinese (`zh`), Russian (`ru`).

### Other config

[Model options](static/doc/deepseekconf.md) · [Images](static/doc/photoconf.md) · [Video](static/doc/videoconf.md) · [Audio](static/doc/audioconf.md) · [Advanced settings](static/doc/advanced.md)

## Command

### /clear $clear

clear all of your communication record with deepseek. this record use for helping deepseek to understand the context.

### /retry $retry

retry last question.

### /stop $stop

Stop the reply or `/task` run that is being generated. It only affects your own requests in the same chat.

### /txt_type /photo_type /video_type /rec_type $txt_type $photo_type $video_type $rec_type

choose txt/photo/video/recognize model type.    
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b001e178-4c2a-4e4f-a679-b60be51a776b" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/ad7c3b84-b471-418b-8fe7-05af53893842" />

### /txt_model /img_model /video_model /rec_model $txt_model $img_model $video_model $rec_model

choose txt/photo/video/recognize model.    
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/882f7766-c237-45e7-b0d1-9035fc65ff73" />
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/276af04a-d602-470e-b2c1-ba22e16225b0" />

### /mode $mode

show current model type and model.    
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/47fb4043-7385-4f81-b8f9-83f8352b81f9" />

### /state $state

calculate one user token usage. Total, today, the last 7 days and the last 30 days each show input and output tokens. Quotas use the total.    
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/0814b3ac-dcf6-4ec7-ae6b-3b8d190a0132" />

### /photo /edit_photo $photo $edit_photo

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b05fcadc-800e-40fb-b9a1-8aea44851550" />

/edit_photo will update you photo base on your description.    
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/b26c123a-8a61-4329-ba31-9b371bd9251c" />

### /video $video

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/884eeb48-76c4-4329-9446-5cd3822a5d16" />

### /chat $chat

allows the bot to chat through /chat command in groups,
without the bot being set as admin of the group.        
<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/00a0faf3-6037-4d84-9a33-9aa6c320e44d" />

### /help $help

<img width="374" alt="aa92b3c9580da6926a48fc1fc5c37c03" src="https://github.com/user-attachments/assets/869e0207-388b-49ca-b26a-378f71d58818" />

### /task $task

multi agent communicate with each other!

## Deployment

### Deploy with Docker

The image runs **two processes** under supervisord: the main MuseBot service and
the MuseBotAdmin management platform. Both restart automatically if they crash.

1. **Build the Docker image**
   ```sh
    docker build -t musebot .
   ```

2. **Run the container**
   ```sh
     docker run -d -v musebot-data:/app/data \
       -e TELEGRAM_BOT_TOKEN="telegram-bot-token" \
       -e DEEPSEEK_TOKEN="deepseek-auth-token" \
       -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 \
       --name my-bot musebot
   ```

3. **Ports and volumes**
   - Skills load from `/app/data/skills` by default. Set `SKILL_PATH` to keep a custom directory. The image starts with an empty MCP configuration. Mount your own directory at `/app/conf/mcp` with a `mcp.json` file readable by `appuser`.
   - To use a build proxy, pass `--build-arg https_proxy` with the variable set in your shell. TLS certificate checks stay enabled.
   - `/app/data`: persist this volume — sqlite database, admin database
     (`muse_bot_admin.db`), media files and the auto-generated admin session key.
   - `36060`: main service HTTP (webhook callbacks, config API, SSE chat).
   - `18080`: admin web UI.
   - `ffmpeg`/`ffprobe`, `nodejs`/`npm` and `libopus` are pre-installed for
     voice, video and skill features.

### Secure deployment

The examples [publish both ports on the host’s loopback address](https://docs.docker.com/engine/network/port-publishing/). The admin console controls bot settings and MCP services. Keep port `18080` off the public internet.

- **First login** — Open the [admin console](http://127.0.0.1:18080) on the Docker host. Sign in with username `admin` and password `admin`. Set a strong, unique password immediately when prompted. After 5 failed sign-ins from one IP, or 20 for one username, that IP or username is locked for 15 minutes.
- **Remote access** — Run `ssh -N -L 127.0.0.1:18080:127.0.0.1:18080 user@server` on your computer, replacing `user@server` with your SSH username and server address. Keep the tunnel open and use the same link in your local browser. If you use a reverse proxy, require HTTPS and additional authentication.
- **Public webhooks** — Use an HTTPS reverse proxy on the host to forward only the required callback paths to `127.0.0.1:36060`. Keep the rest of the service, including the configuration API, private. Webhook runs never count as an admin, so they cannot use `shell`, `bot_config` or Playwright's `browser_run_code`.
- **OpenAI-compatible API** — With `openai_api_keys` set, OpenAI SDKs can call `/v1/chat/completions`. Forward only `/v1/` when exposing it. See the [guide](static/doc/openai_api.md).
- **Existing installations** — Restrict external access first, then recreate the container with the updated port mappings. Keep your existing `/app/data` mount and environment variables to avoid starting with an empty database. If you still use the default password, change it immediately and check for unfamiliar MCP services.

See the [admin guide](static/doc/admin.md).

## Task web search

The built-in `web_search` tool returns up to eight results with titles, source URLs and optional snippets. It works without configuration.

| `WEB_SEARCH_PROVIDER` | Service | API key |
|---|---|---|
| `default` | DuckDuckGo, then Bing if no usable results are available | None |
| `parallel` | [Parallel Search MCP](https://docs.parallel.ai/integrations/mcp/search-mcp) (Fast mode, search only) | None |
| `keenable` | [Keenable](https://docs.keenable.ai/api-reference/search) | Optional `KEENABLE_API_KEY` |
| `outcrawl` | [Outcrawl](https://outcrawl.ai) | Required `OUTCRAWL_API_KEY` |
| `specstream` | [SpecStream](https://specstream.ai/search-api) | Required `SPECSTREAM_API_KEY` |
| `sofya` | [Sofya](https://sofya.co/docs) | Required `SOFYA_API_KEY` |
| `searchapi` | [SearchApi](https://www.searchapi.io/docs/google) (Google results) | Required `SEARCHAPI_API_KEY` |
| `serpapi` | [SerpApi](https://serpapi.com/google-light-api) (Google results) | Required `SERPAPI_API_KEY` |
| `tinyfish` | [TinyFish Search](https://docs.tinyfish.ai/tinysearch/api/search) | Required `TINYFISH_API_KEY` |
| `contextdev` | [Context.dev](https://docs.context.dev/search/overview) (web search) | Required `CONTEXT_DEV_API_KEY` |
| `olostep` | [Olostep Search](https://docs.olostep.com/features/search) | Required `OLOSTEP_API_KEY` |
| `webrouter` | [WebRouter CLI](https://docs.webrouter.net/cli) with search and page reading | None |
| `disabled` | Disable built-in search without affecting custom MCP servers | — |

To use Outcrawl, set these variables before starting MuseBot.

```bash
export WEB_SEARCH_PROVIDER=outcrawl
export OUTCRAWL_API_KEY="your-api-key"
```

`WEB_SEARCH_PROVIDER` overrides the saved `tools.web_search_provider` setting. On a fresh installation you can also pass `-web_search_provider=outcrawl`. List several providers separated by commas to fall back in order, for example `WEB_SEARCH_PROVIDER=tinyfish,olostep,default`. When one has no key, runs out of credits or fails, the next one is tried. The task only gets an error when all of them fail, and that error lists each provider's reason. With a single provider, its own error is returned. An unknown name makes the whole list invalid and no request is sent. `web_read` is enabled when the list includes `webrouter`.

- Parallel uses `https://search.parallel.ai/mcp`. Agents and retries within one `/task` or `/mcp` run share an anonymous session ID. Anonymous usage is subject to service limits.
- Without a key, Keenable limits requests per IP and [logs the query, IP address and user agent](https://docs.keenable.ai/authentication#try-it-without-a-key).
- SearchApi returns Google results as they come. Some result URLs are Google redirect links (`https://www.google.com/goto?url=...`) that open the publisher's page in a browser; their titles end with the publisher's domain when SearchApi reports it.
- TinyFish requests send `X-TF-Client-Name: musebot` so TinyFish can see traffic from MuseBot.
- Context.dev receives the query when selected and called. Each call requests up to eight web results using your account's [search credits](https://docs.context.dev/account/credits). It does not request highlights, read result pages, or fall back to keyless search.

### WebRouter

Install the CLI with `pip install webrouter`, or set `WEBROUTER_COMMAND="uvx --from webrouter webrouter"` if you use uvx. Set `WEB_SEARCH_PROVIDER=webrouter` or pass `-web_search_provider=webrouter`.

The default Docker image omits the CLI. Build it in with the following command. The build installs WebRouter 0.19.0 by default. Use `--build-arg WEBROUTER_VERSION=X.Y.Z` to choose another version. Pass `-e WEB_SEARCH_PROVIDER=webrouter` to `docker run` with the resulting image.

```sh
docker build --build-arg WITH_WEBROUTER=true -t musebot:webrouter .
```

MuseBot runs `webrouter search` with `--max-cost 0` and a minimal environment that excludes MuseBot API keys. Only this provider enables `web_read` for the research agent. It runs `webrouter extract --format markdown` on one public HTTP or HTTPS URL and returns up to 20,000 characters. The reader checks hostnames and literal IP addresses without resolving DNS.

WebRouter sends the query or URL to its chosen backend. Extraction can retry other keyless backends. If all fail, the agent receives the error and retains the search snippets.

## Contributing

Feel free to submit issues and pull requests to improve this bot. 🚀

## group

telegram-group: https://t.me/+WtaMcDpaMOlhZTE1 

QQ群：1031411708

## Thanks

Thanks to [Ruanyifeng Weekly](https://github.com/ruanyf/weekly), [Linux.do](https://linux.do/t/topic/1128110) and [Reddit](https://www.reddit.com/) for sharing MuseBot and providing feedback.

## License

MIT License © 2025 jack yin
