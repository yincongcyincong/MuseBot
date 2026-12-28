# OpenAI-compatible API

The MuseBot service exposes `POST /v1/chat/completions` and `GET /v1/models`. OpenAI SDKs and ChatGPT-style front ends can use MuseBot as an OpenAI API. Requests go to the model provider MuseBot is configured with and keep its failover, retries and usage accounting.

## Enable it

The endpoints are off by default. List the allowed keys in `openai_api_keys` as comma-separated `name:key` pairs:

```bash
./MuseBot -deepseek_token=sk-xxx \
  -openai_api_keys="app:sk-musebot-$(openssl rand -hex 24),ci:sk-musebot-$(openssl rand -hex 24)"
```

You can also set `OPENAI_API_KEYS`. Keys need at least 16 characters. Entries without a name or key are ignored. The startup log shows `<redacted>` instead of the keys.

## Call it

Set `base_url` to the service address plus `/v1`, and `api_key` to one of the configured keys:

```python
from openai import OpenAI

client = OpenAI(base_url="http://127.0.0.1:36060/v1", api_key="sk-musebot-...")
resp = client.chat.completions.create(
    model="deepseek-chat",
    messages=[{"role": "user", "content": "Hello"}],
)
print(resp.choices[0].message.content)
```

```bash
curl http://127.0.0.1:36060/v1/chat/completions \
  -H "Authorization: Bearer sk-musebot-..." \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-chat","stream":true,"messages":[{"role":"user","content":"Hello"}]}'
```

`GET /v1/models` lists the models of the default text provider.

## Behavior

| Topic | Details |
|---|---|
| History | Stateless. Only the request's `messages` are sent. MuseBot does not add stored history, long-term memory, the persona or the knowledge base, and it does not save chat records |
| Model | `model` applies to that request only. Without it, the key's user default model is used |
| Provider | The default text provider, with `enable_failover` switching when configured. Ollama is not supported yet and returns 501 |
| Streaming | `stream: true` returns OpenAI `chat.completion.chunk` events ending with `data: [DONE]`. `stream_options.include_usage` adds a usage chunk |
| Tools | Only the built-in `web_search`, when `use_tools=true` and `web_search_provider` is not `disabled`. Requests with their own `tools` get 400 |
| Quota and concurrency | Each key maps to the user `openai_api:<name>`, limited by `token_per_user` and `max_user_chat`. Over the limit returns 429. Adjust that user's quota in the admin console |
| Image input | `content` can be an OpenAI multi-part array. `text` and `image_url` parts (a URL or a `data:` base64 image) are passed to the provider unchanged. The selected model must support vision, otherwise the provider returns an error |
| Usage | `usage` reports `prompt_tokens`, `completion_tokens` and `total_tokens` as returned by the provider, summed across web search rounds. Providers that don't split usage report 0 for the first two |

Errors use the OpenAI shape `{"error":{"message","type","code"}}`:

| Status | `code` | Cause |
|---|---|---|
| 401 | `invalid_api_key` | Missing or wrong Bearer key |
| 400 | `invalid_json` / `invalid_messages` / `tools_unsupported` | Malformed request |
| 404 | `not_found` | `openai_api_keys` is not set |
| 429 | `insufficient_quota` / `rate_limit_exceeded` | Quota used up, too many concurrent requests or upstream rate limiting |
| 502 / 504 | `upstream_error` / `timeout` | The model provider failed or timed out. Details go to the log only |

## Deployment

These endpoints use key authentication instead of the local-only rule for management routes. To serve them publicly, put an HTTPS reverse proxy in front that forwards only `/v1/` to `127.0.0.1:36060`. Keep the rest of the service private. To revoke a leaked key, remove it from `openai_api_keys` and restart.
