# Advanced Configuration

This guide covers a few commonly used but easily missed settings: connecting a third-party OpenAI-compatible model, smart_mode intent routing, and task tool approvals with auto-approval.

---

## 1. Third-Party Models (CUSTOM_URL)

All text requests in MuseBot use the OpenAI-compatible format. `TYPE` selects the built-in API endpoint and token, while **`CUSTOM_URL`, once set, overrides every built-in endpoint** — so any OpenAI-compatible third-party service works out of the box.

### Configuration

| Environment Variable | Description                                                  |
|----------------------|--------------------------------------------------------------|
| `TYPE`               | Set to `openai` (uses `OPENAI_TOKEN`, no built-in endpoint)  |
| `OPENAI_TOKEN`       | API key of the third-party platform                          |
| `CUSTOM_URL`         | OpenAI-compatible base URL (usually ends with `/v1`)         |
| `OLLAMA_URL`         | Ollama server url; wins over `CUSTOM_URL` for the ollama type (default `http://localhost:11434/`) |
| `DEFAULT_MODEL`      | Default text model name (use the platform's model naming)    |

Run locally:

```sh
go run main.go -telegram_bot_token=your-telegram-token \
  -type=openai \
  -openai_token=sk-xxx \
  -custom_url=https://open.bigmodel.cn/api/paas/v4 \
  -default_model=glm-4.6
```

Run with Docker:

```sh
docker run -d -v musebot-data:/app/data \
  -e TELEGRAM_BOT_TOKEN="your-telegram-token" \
  -e TYPE="openai" \
  -e OPENAI_TOKEN="sk-xxx" \
  -e CUSTOM_URL="https://open.bigmodel.cn/api/paas/v4" \
  -e DEFAULT_MODEL="glm-4.6" \
  -p 127.0.0.1:36060:36060 -p 127.0.0.1:18080:18080 --name my-bot jackyin0822/musebot:latest
```

See [secure deployment](../../README.md#secure-deployment) for remote access and existing installations.

### Common Third-Party Services

| Service                    | CUSTOM_URL                                           |
|----------------------------|------------------------------------------------------|
| Zhipu GLM                  | `https://open.bigmodel.cn/api/paas/v4`               |
| Kimi (Moonshot)            | `https://api.moonshot.cn/v1`                         |
| Qwen (DashScope compatible mode) | `https://dashscope.aliyuncs.com/compatible-mode/v1` |
| DeepSeek                   | `https://api.deepseek.com/v1` (or simply `TYPE=deepseek`) |
| Local Ollama               | `http://127.0.0.1:11434/v1`                          |
| OneAPI / NewAPI gateway    | `http://your-host:3000/v1`                           |

### Notes

- **Image recognition needs a vision model**: `DEFAULT_MODEL` must accept image input (e.g. `glm-4.6`, `qwen-vl-*`, `gpt-4o`); the default `gpt-3.5-turbo` does not.
- Use the `/txt_type` and `/txt_model` commands to switch model type and name at runtime.
- Image/video **generation** is configured separately (`MEDIA_TYPE`: openai/gemini/vol/aliyun) and is unrelated to `CUSTOM_URL`. See [image config](./imageconf.md) and [video config](./videoconf.md).

---

## 2. smart_mode

With `SMART_MODE` (default `true`) enabled, ordinary chat messages first go through intent classification and are routed automatically:

| Message pattern                          | Routing                                   |
|------------------------------------------|-------------------------------------------|
| Simple Q&A, small talk                   | Answered directly like `/chat`            |
| Complex multi-step tasks (coding, research, config changes) | Handed to the `/task` multi-agent flow |
| "Remind me every day at 9..."            | A `/cron` job is created automatically    |
| An image asking to be analyzed           | Handed to `/task` image recognition       |

While classifying, the bot sends an "Analyzing your request..." notice.

```sh
go run main.go -smart_mode=true
SMART_MODE=true ./MuseBot
```

When disabled, every message is treated as plain chat and complex tasks require the explicit `/task` command. You can also toggle the `smart_mode` config key at runtime from the admin panel (`http://127.0.0.1:18080`).

---

## 3. Task Tool Approvals & Auto-Approval (TASK_AUTO_APPROVE)

When the `/task` workflow performs a sensitive operation (changing bot config, running commands, expanding the file sandbox), it asks for authorization first by default:

```
⚠️ Task operation requires approval.
Tool: bot_config
Target: config.set smart_mode
Detail: ...
Reply `/y` within 5 minutes to approve, or `/n` to deny.
```

- Reply **`/y`** (or `/approve`) to approve, **`/n`** (or `/deny`) to deny; you may include the 8-digit approval token from the message;
- Unanswered requests expire after 5 minutes and the step fails;
- Only one pending approval exists per user per chat.

### Auto-Approval

In trusted environments you can skip manual confirmation entirely:

```sh
go run main.go -task_auto_approve=true

TASK_AUTO_APPROVE=true ./MuseBot
```

With auto-approval on, every task tool operation is executed immediately without an `/y` prompt. The `task_auto_approve` config key can also be toggled at runtime from the admin panel.

### Security Notes

- Adding or enabling an MCP server and changing `task_auto_approve` or the admin and allow lists always ask for `/y`, so injected text cannot start a process or turn auto-approval on by itself;
- Auto-approval means tasks can modify bot config and run allowlisted commands without confirmation — enable it only for **private or trusted deployments**;
- The shell tool only runs for users in `admin_user_ids`. Run `./MuseBot doctor` to see whether auto-approval plus an interpreter such as `bash` in the allowlist leaves the host open;
- Even with auto-approval, shell commands remain restricted by the `ALLOWED_COMMANDS` allowlist; newly approved commands are persisted in `data/runtime_boundary.json` and survive restarts.

---

## 4. Runtime Behavior Tuning

These less-visible settings control streaming, retries, memory, context compression and platform niceties. Every flag has an environment variable of the same name (upper case).

| Flag | Default | Description |
|------|---------|-------------|
| `-is_streaming` | `false` | Stream replies segment by segment instead of one message |
| `-llm_retry_times` | `3` | Attempts per LLM request before giving up / failing over |
| `-llm_retry_interval` | `100` | Milliseconds to wait between retry attempts |
| `-llm_option_param` | `false` | Enable the sampling parameters (temperature, top_p, stop, ...) — see [deepseek config](./deepseekconf.md) |
| `-enable_memory` | `true` | Long-term memory extraction and injection per user |
| `-memory_max_count` | `20` | Max long-term memory items kept per user |
| `-memory_interval` | `3600` | Min seconds between two memory extractions per user |
| `-enable_auto_compress` | `true` | Compress accumulated context history automatically |
| `-compress_threshold` | `8000` | Accumulated context tokens that trigger compression |
| `-compress_keep_pairs` | `3` | Recent Q/A pairs kept uncompressed |
| `-enable_typing` | `true` | Typing indicator while the LLM generates (platforms that support it) |
| `-enable_reaction` | `true` | React on the user's message while processing and on completion |
| `-context_expire_time` | `86400` | Seconds a conversation context stays alive |
| `-powered` | `""` | Footer appended to every reply (e.g. `powered by MuseBot`) |
| `-custom_path` | `""` | Override the API request path for non-standard relays (default `/v1/chat/completions`) |
| `-image_path` | `./conf/img/` | Where generated images are stored |
| `-send_mcp_media_to_llm` | `false` | Send MCP tool media results back to the LLM |
| `-task_max_execution_loops` | `3` | EXECUTE rounds a `/task` run may loop through before abort |

---

## Related Docs

- [Commands & parameters overview](./param_conf.md)
- [Function Call / MCP tools](./functioncall.md)
- [Admin panel](./admin.md)
- [Cron jobs](./cron.md)
