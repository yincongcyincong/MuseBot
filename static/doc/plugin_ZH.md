# 插件化扩展指南（Provider / Channel 注册表）

MuseBot 内部用**注册表**管理两类扩展点：

- **LLM Provider**（`llm` 包）：语音识别（Recognizer）、聊天协议（LLMClient）、OpenAI 兼容端点
- **聊天渠道**（`robot` 包）：Telegram / Discord / Slack / Lark / 钉钉 / 企业微信 / QQ / 微信

协议客户端、语音识别器和渠道通过 `init()` 注册。OpenAI 兼容服务商共用客户端，端点和凭据由 [openaiEndpoints](../../llm/openai.go) 管理。

## 1. 排查配置

启动时查看 `channel disabled, missing config` 日志，按 `missing` 列表补齐环境变量。语音识别报 `no recognizer registered` 时，对照 [识别器注册表](../../llm/registry.go) 和 [可用服务商](../../utils/llm.go) 检查当前类型。

## 2. 新增模型服务商

### 2.1 OpenAI 兼容模型

仅需更换兼容接口地址时，参见 [CUSTOM_URL 配置](advanced_ZH.md)。要将服务商加入内置菜单，先参照现有服务商的实现和测试，再按以下顺序修改。

1. 在 [param](../../param/param.go) 中添加类型常量，在 [基础配置](../../conf/conf.go) 中声明凭据字段和命令行参数，并在 `applyEnvConf` 中用 `envString` 读取环境变量。
2. 在 [openaiEndpoints](../../llm/openai.go) 中加入凭据读取函数和接口地址。
3. 在 [utils/llm.go](../../utils/llm.go) 的 `GetAvailTxtType` 中确定展示顺序，由 `availableProviders` 根据凭据判断可用性。检查 `modelCatalog` 中的候选模型和默认值。
4. 在 [服务商测试](../../utils/llm_test.go) 中验证凭据缺失、可用顺序和模型回退。提供语音识别时，还需配置 `GetAvailRecType` 并注册识别器。

### 2.2 自定义协议的聊天客户端

厂商协议不是 OpenAI 兼容格式时，实现 `llm.LLMClient` 接口（`Send` / `SyncSend` / `GetMessage` / `GetImageMessage` / `AppendMessages` / `GetModel`，完整定义见 `llm/llm.go`），然后注册：

```go
func init() {
    RegisterChatClient(param.Moonshot, func() LLMClient { return &MoonshotReq{} })
}
```

查不到注册项的类型一律回落 OpenAI 兼容客户端（`OpenAIReq`）。完整示例参考 `llm/ollama.go`。

### 2.3 语音识别（Recognizer）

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

约定：

- 无法返回精确 token 时，返回 `param.AudioTokenUsage`（固定计费值）即可
- 识别请求需要特殊凭证时（不共用厂商主 token），把实现放到 `utils` 包，注册处做适配，参考 `llm/vol.go`（火山音频走 `utils.FileRecognize`）

---

## 3. 新增聊天渠道

**第 1 步**：新建 `robot/xxx.go`，实现 `StartXxxRobot(ctx context.Context)`。共享消息状态直接嵌入 `baseRobot`（见 `robot/robot.go`），再实现 `Robot` 接口的平台差异方法，完整例子参考 `robot/qq.go`。

**第 2 步**：同文件 `init()` 里注册：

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

约定：

- `Name` 使用 `param` 包里的渠道常量
- `MissingCfg` 返回**环境变量名**，启动日志会原样展示给部署者
- 调度器为每个渠道执行 `go ch.Start(ctx)`，长轮询可以直接在 `Start` 内运行。
- 调度器为每个渠道执行 `go ch.Start(ctx)`，长轮询可以直接在 `Start` 内运行。

**第 3 步**：`conf/conf.go` 加凭证字段 + flag + env 读取（同 2.1 第 1 步）。

---

## 4. 行为细节

| 行为 | 说明 |
| --- | --- |
| 注册时机 | 全部发生在 `init()`，早于 `main()`，`StartRobot()` 只读注册表 |
| 渠道启动顺序 | 各文件 `init()` 按文件名字母序执行，渠道按注册顺序依次 `go Start(ctx)`，顺序无功能影响 |
| 重复注册 | Recognizer / ChatClient 后注册覆盖先注册；渠道则追加 |
| 非法注册 | 名称为空或回调为 nil 直接 panic，进程启动即失败（fail-fast），不会带病运行 |

---

## 5. 相关文件索引

| 文件 | 内容 |
| --- | --- |
| `llm/registry.go` | `RegisterRecognizer` / `RecognizeAudio` / `RegisterChatClient` / `NewChatClient` |
| `llm/openai.go` | `openaiEndpoints`：OpenAI 兼容厂商的 token + baseURL 表 |
| `llm/ollama.go` | 自有协议聊天客户端注册示例 |
| `llm/vol.go` | 特殊凭证 Recognizer 注册示例 |
| `robot/registry.go` | `Channel` / `RegisterChannel` / `required` / `startChannels` |
| `utils/llm.go` | `GetAvailTxtType` 等类型可用性判断 |

> 另外，**工具扩展**（MCP Server，`conf/mcp`）与**技能扩展**（`data/skills` 的 `SKILL.md`）是免编译的文件级扩展，放置配置即生效，参见 [functioncall](functioncall_ZH.md) 与 [skills](skills_ZH.md) 文档。
