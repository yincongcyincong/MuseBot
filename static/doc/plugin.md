# Plugin-Style Extension Guide (Provider / Channel Registries)

MuseBot manages two kinds of extension points through **registries**:

- **LLM providers** (`llm` package): speech recognition (Recognizer), chat protocol (LLMClient), OpenAI-compatible endpoints
- **Chat channels** (`robot` package): Telegram / Discord / Slack / Lark / DingTalk / ComWechat / QQ / WeChat

Chat clients, speech recognizers and channels register through `init()`. OpenAI-compatible providers share a client and use [openaiEndpoints](../../llm/openai.go) for credentials and base URLs.

## 1. Check configuration

Look for `channel disabled, missing config` in the startup log and supply the variables listed under `missing`. For a `no recognizer registered` error, check the [recognizer registry](../../llm/registry.go) and [provider selection](../../utils/llm.go).

## 2. Add a model provider

### 2.1 OpenAI-compatible models

For a different endpoint, see [CUSTOM_URL](advanced.md). To add a built-in provider, follow the existing implementations and tests.

1. Add a type constant in [param](../../param/param.go). Add the credential field and command-line flag in [configuration](../../conf/conf.go), then read the environment variable with `envString` in `applyEnvConf`.
2. Register the credential getter and base URL in [openaiEndpoints](../../llm/openai.go).
3. Set the display order in `GetAvailTxtType` and check credentials in `availableProviders` in [utils/llm.go](../../utils/llm.go). Review model choices and defaults in `modelCatalog`.
4. Cover missing credentials, ordering and fallback in the [provider tests](../../utils/llm_test.go). For speech recognition, update `GetAvailRecType` and register a recognizer as well.

### 2.2 Chat clients with a custom protocol

When the vendor protocol is not OpenAI-compatible, implement the `llm.LLMClient` interface (`Send` / `SyncSend` / `GetMessage` / `GetImageMessage` / `AppendMessages` / `GetModel` — see `llm/llm.go`) and register it:

```go
func init() {
    RegisterChatClient(param.Moonshot, func() LLMClient { return &MoonshotReq{} })
}
```

Types without a registered chat client fall back to the OpenAI-compatible client (`OpenAIReq`). Full example: `llm/ollama.go`.

### 2.3 Speech recognition (Recognizer)

```go
type Recognizer func(ctx context.Context, audioContent []byte) (string, int, error)
```

```go
func init() {
    RegisterRecognizer(param.Moonshot, func(ctx context.Context, audioContent []byte) (string, int, error) {
        text, token, err := moonshotTranscribe(ctx, audioContent)
        return text, token, err
    })
}
```

Conventions:

- If exact token accounting is unavailable, return `param.AudioTokenUsage` (the flat default cost)
- If recognition needs dedicated credentials (not the vendor's main token), put the implementation in the `utils` package and adapt at the registration site — see `llm/vol.go` (Volcano Engine audio goes through `utils.FileRecognize`)

---

## 3. Adding a chat channel

**Step 1** — create `robot/xxx.go` with `StartXxxRobot(ctx context.Context)`. Embed `baseRobot` (see `robot/robot.go`) for the shared per-message state, implement the platform-specific methods of the `Robot` interface; a complete example is `robot/qq.go`.

**Step 2** — register in the same file's `init()`:

```go
func init() {
    RegisterChannel(Channel{
        Name: param.Xxx,
        MissingCfg: func() []string {
            var missing []string
            missing = required(missing, "XXX_APP_ID", conf.BaseConfInfo.XxxAppID)
            return required(missing, "XXX_APP_SECRET", conf.BaseConfInfo.XxxAppSecret)
        },
        Start: StartXxxRobot,
    })
}
```

Conventions:

- `Name` uses the channel constants from the `param` package
- `MissingCfg` returns **environment variable names** — they are shown verbatim in the startup log
- The dispatcher calls `go ch.Start(ctx)` for each channel. A long-polling loop can run inside `Start`.
- The dispatcher calls `go ch.Start(ctx)` for each channel. A long-polling loop can run inside `Start`.

**Step 3** — add the credential fields + flag + env read in `conf/conf.go` (same as step 1 in 2.1).

---

## 4. Behavior details

| Behavior | Details |
| --- | --- |
| Registration timing | All registrations happen in `init()`, before `main()`; `StartRobot()` only reads the registry |
| Channel start order | File `init()`s run in file-name order; channels start as goroutines in registration order — order has no functional impact |
| Duplicate registration | Recognizer / ChatClient: later registration wins; channels are appended |
| Invalid registration | Empty name or nil callback panics immediately at process start (fail-fast) — no half-initialized runtime |

---

## 5. File index

| File | Contents |
| --- | --- |
| `llm/registry.go` | `RegisterRecognizer` / `RecognizeAudio` / `RegisterChatClient` / `NewChatClient` |
| `llm/openai.go` | `openaiEndpoints`: token + baseURL table for OpenAI-compatible vendors |
| `llm/ollama.go` | Example: custom-protocol chat client registration |
| `llm/vol.go` | Example: Recognizer with dedicated credentials |
| `robot/registry.go` | `Channel` / `RegisterChannel` / `required` / `startChannels` |
| `utils/llm.go` | `GetAvailTxtType` etc. — type availability checks |

> Separately, **tool extensions** (MCP servers, `conf/mcp`) and **skill extensions** (`SKILL.md` under `data/skills`) are compile-free, file-level extensions that take effect by dropping in configuration — see the [functioncall](functioncall.md) and [skills](skills.md) docs.
