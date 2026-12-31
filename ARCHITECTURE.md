# MuseBot 架构与重构记录

[文档目录](static/doc/README.md) · [开发约定](AGENTS.md) · [重构记录与验证](#refactoring) · [平台适配](#channels) · [模型与工具](#tools) · [配置加载](#configuration)

本文件集中维护系统架构、重构决策和回归测试入口。使用者需要的环境变量与启动示例见 [中文 README](README_ZH.md)。

## 1. 程序入口与启动顺序

### [主服务](main.go)

1. 初始化日志、配置和国际化，创建数据表并同步用户的文本模型配置。
2. 启动媒体清理，加载工具与知识库，再启动 HTTP 服务并注册指标。
3. 启动聊天渠道、服务注册和定时任务，等待进程退出信号。

`MuseBot doctor` 只调用 `conf.LoadConf` 读取配置，不落盘也不启动服务，由 [doctor](doctor/doctor.go) 检查访问范围、命令白名单、监听地址、密钥文件权限和日志中的令牌，有失败项时退出码为 1。正常启动时同一组检查的警告写入日志。[审批](llm/tool_approval.go)中 `start_mcp_server` 和 `change_security_config` 两类操作不受 `task_auto_approve` 影响，始终等待用户回复：`bot_config` 新增或启用 MCP 服务时提示完整 argv 或地址，修改 `task_auto_approve`、`admin_user_ids`、`allowed_user_ids`、`allowed_group_ids` 时提示新值，`mcp_conf_path` 不允许运行时修改。`shell` 工具在 `executeTaskShellTool` 入口用 `conf.IsAdminUser` 校验调用者，非管理员直接拒绝，与审批和自动同意无关。

### [管理后台](admin/main.go)

后台独立加载[配置](admin/conf/conf.go)，初始化会话、管理数据库和实例健康检查。[登录](admin/controller/login_limit.go)按来源 IP（5 次）和用户名（20 次）统计 15 分钟内的失败，达到上限后锁定 15 分钟并返回 429。它通过同一 HTTP 服务提供嵌入的[管理界面](admin/packages/adminui/README.md)、用户接口和机器人代理接口。主服务与后台的端口和访问方式见[安全部署](README_ZH.md#安全部署)。

## 2. 模块划分（顶层包）

| 包 | 职责 |
|----|------|
| `conf` | 配置结构体 + 加载/热更新；含 MCP、Cron、Grafana、systemd 子资源 |
| `db` | [主服务数据表](db/db.go)、查询与持久化 |
| `robot` | 各 IM 平台适配 + 统一消息处理主流程 |
| `llm` | 大模型抽象层 + 具体厂商实现 + Function Call/任务编排 |
| `http` | 主服务对外 HTTP：配置管理、webhook 回调、指标、SSE |
| `rag` | 聊天附件解析、知识库分块和向量检索 |
| `mcpclient` | MCP 配置读取、客户端连接及模型工具声明转换 |
| `websearch` | 内置联网搜索、服务商选择和结果清洗 |
| `taskflow` | 任务状态与进度跟踪 |
| `register` | etcd 服务注册 |
| `metrics` | Prometheus 指标定义 |
| `param` | 常量、枚举（平台类型、模型名）、错误码 |
| `i18n` / `logger` / `utils` | 国际化 / 日志（写入前隐藏 Telegram 令牌，启动配置日志隐藏密钥）/ 工具函数 |
| `admin` | 独立后台：`conf`/`db`/`controller`/`checkpoint` |

<a id="channels"></a>

## 3. 消息接入与平台适配

[RobotInfo](robot/robot.go) 编排消息处理流程，具体平台实现 `Robot` 接口。适配器内嵌 `baseRobot` 共享命令、提示词和附件状态。SDK 消息结构留在平台文件里。

| 入口 | 平台实现 | 需要保持的行为 |
|---|---|---|
| `GetPlatform` | `platform()` | 平台名参与媒体目录命名，隔离不同平台的同名会话 |
| `GetChatIdAndMsgIdAndUserID` | `messageIDs()` | 按会话、消息、用户的顺序返回 ID。Telegram 内联回调可以没有消息，Discord 系统消息可以没有作者 |
| `SendMsg` | `sendReply(ctx, outgoingMessage)` | 保留目标、回复 ID、格式与键盘。各平台自行处理发送、编辑和返回值 |

适配器包括 Telegram、Discord、Slack、飞书、钉钉、企业微信、QQ、微信、个人 QQ 和 Web。需要随主服务启动的渠道在各自的文件中调用 `RegisterChannel`。[启动注册表](robot/registry.go) 检查配置，跳过缺少必要参数的渠道。

### 从消息到模型请求

1. [RobotInfo.Exec](robot/robot.go) 获取会话、消息和用户 ID。需要校验时，用户或群组任一通过白名单即可继续。
2. `AddUserInfo` 查找或创建用户，并写入请求上下文。平台校验通过后，`ackDocument` 确认收到附件，`smartMode` 判断是否继续调用 `requestLLM`。
3. 平台适配器组织收发。通常由 `ExecLLM` 解析附件、构造模型请求并写入消息通道，由 `HandleUpdate` 读取结果并回复用户。

### 其它分支
- **命令/回调**：`ExecCmd`、`handleModelUpdate`、`changeType`/`changeModel`、`cronList`、`deleteChatCrons` 等处理 `/model`、`/mode`、`/cron` 等。
- **停止生成**：`TalkingPreCheck` 取得对话名额后，按用户和会话登记本轮的取消函数，[停止登记表](robot/stop.go)在释放名额时注销。`/stop` 取消同一用户在同一会话中所有进行中的轮次，被取消的普通对话和 `/task` 不再发送失败提示。
- **多模态**：`CreatePhoto`（生图）、`CreateVideo`（生视频）、`GetAudioContent`（语音转文字）、`GetVoiceBaseTTS`/`sendVoice`（TTS 回发）、`recPhoto`（识图）。
- **多智能体**：`sendMultiAgent`根据类型构造 `llm.LLMTaskReq`，调 `ExecuteMcp()` 或 `ExecuteTask()`。

### 命令和模型菜单

`ExecCmd` 匹配命令时只去掉一个开头的 `/` 或 `$`，回调仍收到原始命令。服务商选择共用 `handleProviderCommand`。Telegram 展示按钮，普通渠道还支持直接输入服务商名称。

`robot/model_menu.go` 的 `handleModelCommand` 处理文本、图片、视频、语音识别和语音合成命令。用户给出模型名时直接更新配置。未给出模型名时，按用户的服务商选择模型列表或外部链接。普通渠道用 `sendModelList` 发送文本，Telegram 用 `sendModelKeyboard` 生成按钮。

[模型选择](utils/llm.go) 中的 `modelCatalog` 按用途和服务商列出固定模型集合及回退值。菜单通过 `ModelNames` 读取候选项，调用时由 `resolveModel` 检查模型名。OpenAI 旧型号替换和中转服务自定义名称单独处理。外部链接由 [modelMenuFor](robot/model_menu.go) 决定。

服务商列表的顺序决定回退优先级。文本沿用用户已保存的服务商。媒体在用户配置缺失时使用系统默认值，配置存在但所选服务商不可用时优先选择列表首项。火山语音识别和合成同时需要音频应用 ID 与音频令牌。

<a id="tools"></a>

## 4. llm 层：模型抽象与调用

### 抽象
- **`LLMClient` 接口**（`llm/llm.go`）：`Send`（流式）、`SyncSend`（同步）、`GetMessage`/`GetImageMessage`、`AppendMessages`、`GetModel`。
- **`LLM` 结构体**：承载一次请求的全部状态——内容、图片、模型名、各厂商工具集（Deepseek/Vol/OpenAI/Gemini Tools）、`MessageChan`、上下文 `Cs`。
- **实现选择**由 [NewChatClient](llm/registry.go) 按服务商查询已注册的构造函数，未命中时使用 OpenAI 兼容客户端。

### [CallLLM 请求流程](llm/llm.go)

1. `getPrompt` 合并问题与检索结果，`InsertCharacter` 注入人设，`GetMessages` 组装历史与本轮消息。
2. 客户端通过 `GetModel` 选择模型。记录请求计数后，`sendWithFailover` 负责重试和切换服务商。
3. 调用成功后，`InsertOrUpdate` 保存对话和用量。请求或保存失败时向调用方返回错误。

[请求执行](llm/request.go)区分单次接口调用与工具回合。`retryLLMRequest` 记录每次接口尝试的耗时和结果。`runRounds` 控制最多 30 轮请求，每轮结束后关闭响应流。需要继续时，先按顺序追加工具结果，再清空本轮调用和结果，保留连续失败计数。

[备用模型切换](llm/failover.go)仅适用于支持 OpenAI 协议且未固定服务商的聊天请求。主模型和备用模型都在上下文取消、超时、达到轮数上限或已输出部分正文时停止重试。历史压缩与长期记忆合并使用 `requestUtilityText` 同步发送已组装的提示词，避免再次加载历史。

### Function Call / MCP（`llm/mcp.go`、`conf/tools_conf.go`）
1. `mcpclient/tools.go` 的 `CompileTools` 遍历 MCP 工具定义，将 DeepSeek、火山、OpenAI 和 Gemini 的声明放入同一个 `ToolSet`。内置工具与外部 MCP 服务共用这条转换路径。
2. 普通聊天通过 `conf.ChatTools()` 读取最近一次发布的工具集。关闭 `UseTools` 时集合为空。重建时跳过 Skill 和内置工具，已发出的请求继续使用原来的集合。
3. 任务通过 `AgentInfo.ToolSet()` 获取分配给当前步骤的工具。未分配智能体时不携带工具。两种入口都用 `llm.WithTools` 把工具集交给模型。
4. [OpenAI](llm/openai.go) 和 [Ollama](llm/ollama.go) 负责各自的请求格式和工具消息转换。同步和流式调用共用 `runRounds`，流式分片由 [receiveLLMStream](llm/protocol.go) 处理。内置搜索由 `websearch.Search` 选择服务商。

[搜索入口](websearch/search.go) 统一处理服务商名称、查询长度、超时和响应格式。`ParseProviders` 把逗号分隔的配置解析成有序列表，名称未知时整项拒绝。`Search` 依次调用，每个服务商单独计算 45 秒超时，第一个成功的结果即返回。请求被取消时立即停止，不再尝试后面的服务商。全部失败时用 `errors.Join` 汇总各家的原因。新增服务商时，在 `providers` 注册并补齐[搜索测试](websearch/search_test.go)。各服务商的配置和密钥见[任务联网搜索](README_ZH.md#任务联网搜索)。

`WEB_SEARCH_PROVIDER` 的列表包含 `webrouter` 时，搜索智能体额外获得 `web_read`。搜索和网页读取共用 [runWebRouter](websearch/webrouter.go)，统一处理命令参数、子进程环境、取消和错误。外层超时为 45 秒，CLI 超时为 40 秒。搜索和读取的标准输出上限分别为 512 KiB 和 4 MiB，返回给模型的网页正文最多 20,000 个字符。

### 任务编排（`llm/task.go`，多智能体）
[ExecuteTask](llm/task.go) 调用 `planTask` 拆分任务，交给 `executePlan` 执行。需要复查时，`reflectTask` 根据结果调整后续步骤，最后由 `summarizeTask` 汇总。联网搜索由规划器按需安排。

### 多模态生成（独立函数）
`GenerateOpenAIImg` / `GenerateGeminiImg` / `GenerateGeminiVideo` / `GenerateOpenAIText`（ASR）/ `OpenAITTS`，分散在 `openai.go`、`gemini.go`。

## 5. 数据流总览

```
IM 平台消息
   │  (各平台 SDK / webhook)
   ▼
robot.RobotInfo.Exec ──► 白名单/建档/校验/smartMode
   │
   ▼ requestLLM → executeLLM
   ├── go ExecLLM ──► llm.NewLLM → CallLLM
   │                     ├─ 组装消息 + 人设 + MCP 工具
   │                     ├─ OpenAIReq/OllamaReq.Send|SyncSend
   │                     │     └─ Function Call 循环（MostLoop） / task 编排
   │                     ├─ metrics 打点
   │                     └─ db 落库 records + token
   │                        └─ 结果 → MessageChan
   └── go HandleUpdate ◄── MessageChan  ──► 回发（文本/图片/视频/TTS语音）
```

### 附件和知识库

[文档加载器](rag/document.go) 统一选择 TXT、Markdown、CSV、HTML、PDF、Word 和 Excel 解析方式。[Office 解析](rag/office.go) 只用标准库读取 zip 和 XML：docx 读 `word/document.xml`，xlsx 按工作簿顺序读取工作表、共享字符串和内联字符串。单个压缩项最多解压 64 MiB，整份文件 128 MiB，提取的文本 4 MiB，超出时报错。`DetectDocumentType` 用压缩包里的 `word/document.xml` 或 `xl/workbook.xml` 识别没有文件名的 Office 文件，扩展名与内容不符时拒绝。聊天附件额外接受 HTM，对未知扩展名先判断是否为文本。知识库的首次扫描和目录监听都调用 [loadKnowledgeFile](rag/rag.go)，跳过目录、未支持的格式和已有内容。单个文件解析失败时记录错误并继续扫描。

[音频转换](utils/audio.go) 中的 `runAudioFFmpeg` 处理标准输入、输出和诊断信息。每种转换保留自己的采样率、编码参数和错误文本。

[实时语音协议](utils/dialog.go) 由 `BinaryProtocol.Marshal` 编码、`Unmarshal` 解码。头部依次携带版本与头长度、消息类型与标志、序列化与压缩方式、保留字节。读取消息时按标志处理序列号、事件和会话信息，再读取负载。

## 6. 存储（db 包）

| 表 | 关键内容 | 主要方法 |
|----|---------|---------|
| `users` | 用户、LLMConfig(JSON)、token 用量 | `InsertUser`/`GetUserByID`/`UpdateUserLLMConfig`/`AddToken` |
| `records` | 对话记录、图片记录、token | `InsertMsgRecord`/`GetMsgRecord`/`GetLastImageRecord`/`GetTokenByUserIdAndTime` |
| `rag_files` | RAG 文件与向量 ID 映射 | `InsertRagFile`/`UpdateVectorIdByFileMd5` |
| `cron` | 定时任务配置 | `InsertCron`/`GetActiveCrons`/`UpdateCronStatus` |
| [`memories`](db/memory.go) | 用户长期记忆 | `GetMemories` / `ReplaceMemories` |
| [`webhooks`](db/webhook.go) | 触发凭据摘要、目标和提示词模板 | `InsertWebhook` / `GetWebhookByTokenHash` |
| [`task_runs`](db/task_runs.go) | 任务状态、执行步骤与事件 | `InsertTaskRun` / `GetTaskRunByRunID` |

`users` 和 `records` 除总量 `token` 外还分别累计 `prompt_token`、`completion_token`。拆分来自服务商返回的用量，只用于统计展示，额度仍按总量扣减。生图、语音等按固定值计费的部分只计入总量。历史数据的拆分为 0。

**表结构升级。** 主服务的表结构定义在 [db/schema.go](db/schema.go)，后台的在 [admin/db/db.go](admin/db/db.go)，两者都在启动时交给 [migrate.Upgrade](db/migrate/migrate.go)。它按声明补建缺失的表、列和索引，把 MySQL 老版本的 `user_id` 整数列和 `TEXT` 正文列改成当前类型，并把放错表的同名索引移回原表。每一步执行前先检查当前状态，所以重复启动不会再改动。SQLite 的全部改动放在一个事务里，失败时整体回滚；需要改已有表时先用 `VACUUM INTO` 在数据库旁写一份 `.bak-时间戳` 备份，全新的库不备份。MySQL 的 DDL 不能回滚，每一步失败后会重新检查结果，已经生效的步骤不会让启动失败，再次启动会从未完成的步骤继续。后台从 v1.0.26 之前的 `users` 表升级时，会把管理员账号复制到 `admin_users`，原表保留。

新增列时，在 `Columns` 里加一行，并给出带默认值的定义。修改类型时，在 `Retypes` 里写明旧类型。[db/testdata/legacy](db/testdata/legacy) 和 [admin/db/testdata/legacy](admin/db/testdata/legacy) 保存了每个发布版本的建表语句，升级测试会逐个建库、写入旧数据、升级，再跑一遍当前的读写路径。

用户和记录的列表与计数分别复用 `userFilter` 和 `recordFilter`。`db/query.go` 统一处理分页与按时间分组的统计。用户统计按用户 ID 去重，记录统计按行计数。

请求上下文里的用户信息通过 `db.GetCtxUserInfo(ctx)` 取用（贯穿 llm 层选择模型/配置）。

## 7. 定时任务（Cron）

- [调度器](robot/cron.go)启动后等待 10 秒，再从数据库恢复已启用的任务。启动恢复、聊天创建和 HTTP 注册共用 `AddCron`，按秒解析表达式并回写调度 ID。
- [聊天命令](robot/cron_command.go)负责从会话中选择私聊或群聊目标，处理斜杠命令和自然语言操作。[HTTP 管理接口](http/cron.go)创建任务时仍要求 `target_id` 非空才立即注册。只有 `group_id` 的任务会保存，更新或重启恢复时可注册。
- `/cron_del` 仅接受正整数 ID。`/cron_clear` 和对话中的清空操作共用删除流程。数据库更新成功后，按机器人、创建者和任务 ID 移除本进程的调度项，避免只清理第一页记录。已经开始执行的任务会继续运行。
- [平台消息分发](robot/task_message.go)由 `ExecCron` 和 `ExecWebhook` 共用。每次触发共用一个日志 ID，每个收件人单独创建 `RobotInfo`，跳过交互检查并关闭历史记录。Telegram 先私聊后群聊，个人 QQ 顺序相反。钉钉保留会话 Webhook 原文。`ExecWebhook` 额外把 `ContextState.External` 置为真，[LLM.adminCaller](llm/caller.go) 据此拒绝管理员专属工具，防止持有触发令牌的外部调用方借用目标用户或创建者的管理员身份。

## 8. HTTP 接口（http 包）

主服务同时暴露一组 HTTP 端点，供管理后台调用及作为部分平台的 webhook 入口：
- 配置：`/conf/get|update`、`/command/get`、`/restart`、`/stop`、`/log`
- MCP：`/mcp/get|update|disable|delete|sync`
- 用户/记录：`/user/list`、`/user/token/add`、`/record/list`、`/user/insert/record`
- RAG：`/rag/list|create|delete|get|clear`
- Cron：`/cron/create|update|update_status|delete|list`
- 平台回调：`/com/wechat`、`/wechat`、`/qq`、`/onebot`、`/communicate`（Web API，SSE 流式）
- 运维：`/metrics`、`/pong`（健康检查）、`/dashboard`、`/image`
- OpenAI 兼容：`/v1/chat/completions`、`/v1/models`

[OpenAI 兼容接口](http/openai_compat.go) 不走管理接口的本机限制，改用 `openai_api_keys` 中的 Bearer 密钥鉴权，未配置密钥时返回 404。每个密钥对应用户 `openai_api:<名称>`，沿用该用户的服务商、额度（`token_per_user`）和并发上限（`max_user_chat`），请求里的 `model` 只覆盖本次的文本模型。[llm.Complete](llm/completion.go) 只发送客户端传入的消息，不拼接服务端历史、长期记忆、人设和知识库，也不写聊天记录。工具只开放内置 `web_search`，需要 `use_tools` 且搜索服务未关闭。客户端自带的 `tools` 会被拒绝。多段 `content`（文本与 `image_url`）原样透传。`usage` 的输入和输出 token 由各客户端从服务商响应中累加到 `LLM.usage`。上游错误只返回通用的 502 或 429，详细原因写日志。

[管理接口的本机限制](http/management_auth.go)拒绝带 `Origin` 或任一 `Sec-Fetch-*` 头的请求，浏览器（包括 Playwright MCP 驱动的浏览器）在本机打开地址栏或页面内发请求都会被挡下，命令行工具和后台代理不受影响。`shell`、`bot_config` 和 `browser_run_code`、`browser_run_code_unsafe` 只对管理员开放。

管理接口用 [readJSON 和 parseForm](http/request.go) 解析请求。解析失败时，辅助函数已写入参数错误响应，调用方应立即返回。成功和失败响应共用 [writeResponse](utils/http.go) 记录指标。公开的 Webhook 触发接口保留独立的请求体限制与 HTTP 状态码。

[配置读写](http/conf.go) 只开放 `base`、`audio`、`llm`、`photo`、`rag`、`video` 六个分区。持久化和对话管理支持的 `register`、`tools` 不在这份清单中。

## 9. 服务注册与后台纳管

- **主服务注册**（`register/etcd.go`）：若配置 `RegisterConfInfo.Type == "etcd"`，起后台 goroutine 持续把自身以 lease 租约写入 `/services/musebot/{md5(host)}/{botName}`，实现自动上线/心跳续约。
- **后台发现**（`admin/checkpoint/bot.go`）：
  - 配了 etcd → `InitEtcdRegister` 从 `/services/musebot/` 前缀拉取实例并入库；
  - 未配 etcd → `ManualCheckPoint` 定时对每个 bot 的 `/pong` 做批量健康检查，写入 `BotMap`（online/offline）。
- **后台请求转发**（`admin/controller/bot.go`）：`botProxy` 负责查找机器人、构造请求和处理错误。`forward` 只转发响应体。需要解析内容的处理器调用 `request` 并关闭响应体。SSE 单独处理。拼接到转发地址里的查询参数一律用 `url.QueryEscape` 转义，避免名称或文件名里的 `+`、`&`、`#` 改变参数，回归入口见[后台代理](admin/controller/proxy_test.go)。
- **后台控制**（`admin/controller/bot.go`）：通过 HTTP 反向调用各主服务的接口，实现远程 CreateBot/Restart/Stop、配置/MCP 下发、用户与记录查询、日志拉取、`/communicate` 转发（SSE）。

<a id="configuration"></a>

## 10. 配置系统（conf 包）

- `BaseConf`集中所有平台 token、LLM 开关、`IsStreaming`、`SmartMode`、`Character`(人设模板) 等；另有 `LLMConf`、`AudioConf`、`RagConf`、`RegisterConf` 等分域配置。
- `configSections()` 列出八个配置分区。启动加载与 `SaveConf` 共用该清单。显式配置文件可只包含基础字段，也可以按分区组织。指定 `-conf` 或 `CONFIG` 会跳过隐式保存的文件，二者同时存在时优先用 `-conf`。
- `InitConf` 在加载文件后应用环境变量。空字符串保留已有值。`conf/env.go` 提供按类型解析的函数，基础开关的特殊布尔规则在 `applyEnvConf` 中显式处理。
- 命令行参数展示和后台配置页面共用 `utils.VisitConfigFields` 遍历字段。命令行按默认值过滤，后台按 `SkipKey` 过滤。
- Skill 默认目录为可执行文件旁的 `data/skills`。显式指定的目录继续生效，环境变量优先使用 `SKILL_PATH`，兼容 `SKILLS_PATH`。
- MCP 默认配置文件为 `conf/mcp/mcp.json`。Docker 镜像内该文件初始为空配置，部署时可挂载自己的配置目录。

### MCP 配置与重载

启动、HTTP 管理接口和对话式管理都通过 [ReadConfigFile](mcpclient/client.go) 读取配置。写入前调用 `ClearDescriptions` 清理仅用于展示的描述。HTTP 和对话入口保留各自的文件创建方式、末尾换行和错误响应。完整同步调用 `conf.ReloadTools`，依次清理 MCP 客户端和任务工具，再重新初始化。单个服务的启停仍走原有路径。

<a id="refactoring"></a>

## 11. 重构记录与验证

前三轮从 `fe62b52` 开始，第四轮以补测后的 `f0c62c5` 为基线，第五轮从 `c935e37` 开始，第六轮从 `88805d9` 开始，第七轮从 `efe0bb7` 开始。行数统计仅包含非测试 Go 文件，包含新增文件，不含文档。七轮重构合计净减少 **2,063 行**，不计轮次间的修复与补测。

| 轮次 | 重构决策 | 业务代码净减少 | 验证结果 |
|---|---|---:|---|
| 第一轮 | 把四套模型工具声明合为一次构建的快照。共用流式回合、模型菜单和后台请求转发 | 630 行 | 三个内置工具在四种协议下的定义逐字节一致。用本地 HTTP 服务核对工具回放、转发路径和错误响应 |
| 第二轮 | 配置按类型解析，读写共用分区清单。列表与计数共用筛选条件，音频转换共用管道 | 738 行 | 固定测试程序路径后，172 个变量各 7 组输入的输出逐字节一致。用 SQLite 核对查询，用模拟 FFmpeg 核对九条转换路径 |
| 第三轮 | 将平台路由移回适配器。统一命令前缀、服务商菜单、MCP 配置读取与文档加载 | 204 行 | 在上一轮快照和本轮工作区运行相同的新增测试，覆盖十个平台的标识、Telegram 键盘、微信被动回复、Web 输出、配置读写和知识库扫描 |
| 第四轮 | 统一管理接口请求解析、JSON 响应和指标记录。配置读写共用分区清单，定时任务与 Webhook 共用状态和删除校验 | 63 行 | 重构前后运行同一组测试，核对 21 个处理函数的参数错误、响应计数和配置分区边界 |
| 第五轮 | 五类模型菜单与调用共用模型清单，集中判断服务商凭据与媒体回退顺序 | 171 行 | 覆盖 512 组配置组合，核对服务商顺序、菜单和模型选择。仅对无序的模型菜单排序，重构前后 6,262 条输出逐字节一致 |
| 第六轮 | 分离调度注册、聊天命令和平台消息构造，统一启动恢复和运行时注册 | 190 行 | 重构前后核对七个平台的收件顺序、消息与上下文。用 SQLite 和未启动的秒级调度器验证聊天与 HTTP 的增删改、重复启停和异常输入 |
| 第七轮 | 两种协议的同步和流式请求共用工具回合循环。合并辅助模型请求和任务重试处理 | 67 行 | 用本地 HTTP 服务回放 16 组配置，48 次聊天请求的路径、正文及各组最终结果逐字节一致。历史压缩和记忆合并的两次请求也一致 |

第六轮另附删除修复，未计入重构行数。测试覆盖空 ID、无效 ID、跨用户删除、删除后停止调度，以及超过 1,000 条记录时清空任务。

第七轮另附两项修复，未计入重构行数。首个备用模型请求失败后，按配置继续尝试后续服务商。任务规划收到错误 JSON、空计划或缺少必填字段的步骤时重新生成一次，两次均无效则返回错误。

**兼容范围。** 第一轮调整了 Go 内部工具集接口，仓库调用方已迁移到 `CompileTools` 和 `WithTools`。第三轮为 `Robot` 增加三个平台方法。第六轮将七个按平台导出的 `ExecXxx` 函数收进内部消息分发，外部调用方应使用 `ExecCron` 或 `ExecWebhook`。后台代理、MCP 读取和知识库解析的部分错误日志已合并。配置键、命令形式和数据库表结构保持原样。

### 构建与发布

- [持续集成](.github/workflows/ci.yml) 检查 Go 模块、格式、静态分析和翻译键，运行竞态测试并构建主服务与管理后台。
- [发布脚本](release.sh) 使用本机 Go 构建 macOS 版本，通过 Docker 和 xgo 交叉编译 Linux 与 Windows 版本。用 `LOCAL_TARGETS` 和 `XGO_TARGETS` 指定目标，空字符串跳过对应类别。归档写入 `release/`。配置示例、MCP 配置和管理界面从 `HEAD` 导出，已跟踪文件有未提交修改时脚本退出，本地的 `conf/mcp/mcp.json` 除外。
- [镜像脚本](docker.sh) 会构建并推送多架构镜像。通过 `BUILD_CONTEXT_ARGS` 指定构建上下文，`BUILD_PROXY_ARGS` 传递构建代理，`DOCKER_HUB_PROXY` 指定推送 Docker Hub 的代理，设为空字符串时直连。仅验证本地镜像时使用 [Docker 构建命令](README_ZH.md#-docker-部署)。

### 回归测试入口

| 范围 | 仓库内的测试 |
|---|---|
| 模型请求 | [流式与同步回放](llm/tool_replay_test.go) · [轮数和输出限制](llm/interaction_limits_test.go) · [模型切换](llm/failover_test.go) · [提示词构造](llm/llm_test.go) · [任务规划](llm/task_test.go) |
| 工具声明、回放和后台转发 | [模型协议](mcpclient/client_test.go) · [内置工具](conf/builtin_tools_test.go) · [工具快照](conf/tools_conf_test.go) · [消息回放](llm/tool_replay_test.go) · [OpenAI 与 Ollama](llm/provider_contract_test.go) · [后台代理](admin/controller/proxy_test.go) |
| 数据库升级 | [主服务历史版本](db/upgrade_test.go) · [后台历史版本](admin/db/upgrade_test.go) · [升级步骤与回滚](db/migrate/migrate_test.go) |
| 配置、查询和音频 | [环境变量](conf/env_conf_test.go) · [运行时配置重载](conf/overrides_test.go) · [启动优先级与落盘](conf/startup_conf_test.go) · [命令行展示](http/config_fields_test.go) · [后台展示](admin/controller/config_fields_test.go) · [SQLite 查询](db/query_test.go) · [音频管道](utils/audio_conversion_test.go) |
| 安全自检与权限 | [自检项](doctor/doctor_test.go) · [shell 管理员校验](llm/shell_tools_test.go) · [Webhook 与主机代码工具](llm/caller_test.go) · [Webhook 调用方标记](robot/task_message_test.go) · [浏览器访问管理接口](http/management_auth_test.go) · [后台登录限流](admin/controller/login_limit_test.go) · [MCP 与安全配置审批](robot/config_approval_test.go) |
| 平台、命令和菜单 | [平台路由](robot/routing_test.go) · [平台回复](robot/reply_test.go) · [命令分发](robot/command_dispatch_test.go) · [停止生成](robot/stop_test.go) · [模型菜单](robot/model_menu_test.go) · [服务商优先级与模型回退](utils/llm_test.go) |
| MCP 与文档处理 | [HTTP 配置](http/mcp_config_test.go) · [MCP 禁用与删除](http/mcp_mutation_test.go) · [对话配置](robot/mcp_config_test.go) · [聊天附件](rag/document_test.go) · [Word 与 Excel](rag/office_test.go) · [知识库](rag/knowledge_test.go) · [向量检索与重试](rag/qdrant_test.go) |
| 定时任务与消息 | [平台分发](robot/task_message_test.go) · [聊天操作](robot/cron_command_test.go) · [HTTP 调度](http/cron_test.go) · [注册异常](robot/cron_test.go) |
| HTTP 与搜索 | [管理接口参数与配置](http/request_test.go) · [指标路由](http/http_test.go) · [Webhook](http/webhook_test.go) · [OpenAI 兼容接口与 SDK](http/openai_compat_test.go) · [搜索请求与响应限制](websearch/http_test.go) · [搜索服务回退](websearch/failover_test.go) · [WebRouter 搜索](llm/webrouter_search_test.go) · [网页读取](llm/webrouter_read_test.go) |

在仓库根目录运行 `go test ./... -count=1`。七轮全仓回归均有 19 个包含测试的包通过。表格中的逐字节比较属于重构时的一次性验证，常规测试覆盖代表性用例。

**验证边界。** 测试使用本地 HTTP 服务、临时文件、SQLite 和模拟命令。没有逐个平台向真实用户发送消息，也未验证线上模型、搜索服务、外部向量库和实际 FFmpeg 编码器。MySQL 升级测试默认跳过，设置 `MUSEBOT_TEST_MYSQL_DSN=user:pass@tcp(host:port)/` 后会对每个历史版本建临时库运行。
