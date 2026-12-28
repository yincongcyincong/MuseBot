# OpenAI 兼容接口

MuseBot 主服务提供 `POST /v1/chat/completions` 和 `GET /v1/models`。OpenAI SDK、ChatGPT 风格的前端等客户端可以把 MuseBot 当作 OpenAI API 调用，请求会转发到 MuseBot 配置好的模型服务商，并沿用故障切换、重试和用量统计。

## 开启

接口默认关闭。用 `openai_api_keys` 配置允许调用的密钥，格式为逗号分隔的 `名称:密钥`：

```bash
./MuseBot -deepseek_token=sk-xxx \
  -openai_api_keys="app:sk-musebot-$(openssl rand -hex 24),ci:sk-musebot-$(openssl rand -hex 24)"
```

也可以用环境变量 `OPENAI_API_KEYS`。密钥至少 16 个字符，格式不对或缺少名称的项会被忽略。启动日志里只显示 `<redacted>`。

## 调用

`base_url` 填主服务地址加 `/v1`，`api_key` 填上面配置的密钥：

```python
from openai import OpenAI

client = OpenAI(base_url="http://127.0.0.1:36060/v1", api_key="sk-musebot-...")
resp = client.chat.completions.create(
    model="deepseek-chat",
    messages=[{"role": "user", "content": "你好"}],
)
print(resp.choices[0].message.content)
```

```bash
curl http://127.0.0.1:36060/v1/chat/completions \
  -H "Authorization: Bearer sk-musebot-..." \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-chat","stream":true,"messages":[{"role":"user","content":"你好"}]}'
```

`GET /v1/models` 列出当前默认文本服务商的可用模型。

## 行为说明

| 项目 | 说明 |
|---|---|
| 对话历史 | 无状态。只发送请求里的 `messages`，不拼接 MuseBot 保存的历史、长期记忆、人设和知识库，也不写聊天记录 |
| 模型 | 请求里的 `model` 只对本次请求生效。为空时使用该密钥用户的默认模型 |
| 服务商 | 使用默认文本服务商，开启 `enable_failover` 时按配置切换。Ollama 暂不支持，返回 501 |
| 流式 | 支持 `stream: true`，按 OpenAI 的 `chat.completion.chunk` 格式输出，以 `data: [DONE]` 结束。`stream_options.include_usage` 会追加一个用量块 |
| 工具 | 只开放内置的 `web_search`，需要 `use_tools=true` 且 `web_search_provider` 不是 `disabled`。请求里自带 `tools` 会返回 400 |
| 额度与并发 | 每个密钥对应用户 `openai_api:<名称>`，受 `token_per_user` 和 `max_user_chat` 限制，超出时返回 429。可在管理平台调整该用户的额度 |
| 图片输入 | `content` 可以是 OpenAI 的多段数组，`text` 和 `image_url`（URL 或 `data:` base64）原样转给服务商。所选模型需要支持识图，否则由服务商返回错误 |
| 用量 | `usage` 返回 `prompt_tokens`、`completion_tokens` 和 `total_tokens`，按服务商返回的数累加，联网搜索多轮调用会合计。服务商不返回拆分时前两项为 0 |

错误按 OpenAI 格式返回 `{"error":{"message","type","code"}}`：

| 状态码 | `code` | 原因 |
|---|---|---|
| 401 | `invalid_api_key` | 缺少或错误的 Bearer 密钥 |
| 400 | `invalid_json` / `invalid_messages` / `tools_unsupported` | 请求格式不对 |
| 404 | `not_found` | 没有配置 `openai_api_keys` |
| 429 | `insufficient_quota` / `rate_limit_exceeded` | 额度用完、并发超限或上游限流 |
| 502 / 504 | `upstream_error` / `timeout` | 模型服务商请求失败或超时，详细原因只写日志 |

## 部署

这组接口靠密钥鉴权，不受管理接口的本机限制。对公网开放时，用 HTTPS 反向代理只转发 `/v1/` 路径到 `127.0.0.1:36060`，不要公开整个主服务。密钥泄露后从 `openai_api_keys` 删除并重启即可失效。
