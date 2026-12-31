# 对话式配置

配置请求现在统一在 `/task` 工作流里执行。管理员直接发给 `/task`，或者开启智能模式（`SMART_MODE=true`）后用自然语言表达——分类器会把系统请求自动路由到 `/task`：

```text
/task 开启智能模式。
/task 添加一个叫 weather 的 MCP，地址是 https://example.com/mcp，描述是查询天气数据。
/task 重新加载 skill。
/task 创建一个叫 release_notes 的 skill，用于编写发布说明，指令：输出简洁、面向用户的发布说明。
/task 每天早上 8 点创建一个定时任务，提示词是“总结 AI 新闻”。
/task 运行 git status。
```

在 `/task` 内部，规划器会分派内建的 `bot_config` agent，由它调用 `bot_config` 工具提交经过校验的动作；MuseBot 在本地执行后把结果并入任务输出。

## 权限

使用前先设置管理员 ID：

```bash
export ADMIN_USER_IDS=123456,654321
./MuseBot -admin_user_ids=123456,654321
```

只有 `admin_user_ids` 里的用户能调用内置的 `shell` 和 `bot_config` 工具。没有管理员或列表含 `0` 时，两个工具对所有人关闭。在主机上执行代码的 MCP 工具（如 Playwright 的 `browser_run_code`）同样只对管理员开放。Webhook 触发的任务永远不算管理员。配置规划器拒绝空管理员列表；查询敏感值时会脱敏。机器人名称、HTTP 监听地址、数据库类型和连接信息、命令白名单、文件根目录、Skill 目录和 `mcp_conf_path` 属于进程启动配置，不能在运行中修改。

### 自检

用与服务相同的参数、环境变量或 `-conf` 文件运行 `./MuseBot doctor`。它只读取配置不落盘，逐项打印结果，有检查失败时退出码为 1。服务启动时也会把警告和失败写入日志。

| 检查项 | 报告内容 |
|---|---|
| access | `allowed_user_ids` 和 `allowed_group_ids` 都为空 |
| admins | 设置了管理员，但机器人对所有人开放 |
| commands | 开启 `task_auto_approve` 且白名单含 `bash`、`python3`、`node` 等解释器（失败）；白名单含解释器但仍需审批（警告） |
| files | 文件根目录是 `/` 或用户主目录；保存的配置、`data/runtime_boundary.json` 或 SQLite 文件可被其他用户读取 |
| network | `http_host` 监听所有网卡且未配置 `ca_file`，并列出已开启的 `/v1/chat/completions` 和 `/webhook/{token}` |
| logs | `log/muse_bot.log` 中仍有完整的 Telegram 机器人令牌 |

## 内置命令与文件

命令只使用 argv 数组执行，不解析 shell 字符串或 shell 操作符，且必须事先配置白名单：

```bash
export ALLOWED_COMMANDS=git,ls
./MuseBot -allowed_commands=git,ls -command_timeout_sec=60
```

* `-allowed_commands`：逗号分隔的可执行文件白名单，等价环境变量是 `ALLOWED_COMMANDS`。
* `-command_timeout_sec`：单次命令最长执行时间（默认 600 秒），等价环境变量是 `COMMAND_TIMEOUT_SEC`。
* 命令在文件根目录内执行；也可以通过自然语言指定根目录内的已存在工作目录。
* 不在白名单里的命令会触发交互审批：用户批准后该命令会加入白名单并立即执行。审批结果持久化到 `data/runtime_boundary.json`，重启后仍然生效。
* `-task_auto_approve`：自动同意任务工具操作（命令执行、配置修改），无需交互输入 `/y` 确认；等价环境变量是 `TASK_AUTO_APPROVE`（默认 `false`）。以下两类操作即使开启自动同意也必须确认：新增或启用 MCP 服务（`start_mcp_server`，提示里列出完整的启动命令或地址），以及修改 `task_auto_approve`、`admin_user_ids`、`allowed_user_ids`、`allowed_group_ids`（`change_security_config`）。

没有独立的文件工具：所有文件操作（列出、读取、写入、编辑、创建、移动）都通过白名单内的 shell 命令完成（`ls`、`cat`、`tee`、`mkdir`、`mv` 等）。命令的工作目录限制在配置的文件根目录内，根外路径作为工作目录会被拒绝。批准的新命令会持久化到 `data/runtime_boundary.json`。

## 支持范围

- 常规配置：列出字段、查询值、修改支持的运行时字段。
- MCP：列出、添加/更新、启用、禁用、删除和同步。
- Skill：列出、创建、重载和修改 Skill 目录。
- 定时任务：列出、查询、创建、更新、启用、禁用、删除和清空。
- 命令：运行白名单内命令（含所有文件操作），并返回截断后的输出。

配置动作是 `/task` 多智能体工作流的一部分：任务规划器能看到 `bot_config` agent，被分派的子 agent 生成受限的 JSON 动作，MuseBot 在本地校验并执行，然后返回结果。
