# MuseBot 管理平台

[文档目录](README.md) · [安全部署](../../README_ZH.md#安全部署) · [前端开发](../../admin/packages/adminui/README.md)

管理平台用于管理机器人实例、用户、模型配置和任务。Docker 镜像已包含管理后台。单独运行时，先通过防火墙限制管理端口的访问范围。后台默认在所有网络接口监听 `18080`，`ADMIN_PORT` 只改变端口号。

## 独立运行

在仓库根目录构建并启动。使用发行包时可直接运行其中的 `MuseBotAdmin`。

```sh
go build -o MuseBotAdmin ./admin
./MuseBotAdmin
```

### 配置

| 环境变量 | 用途 | 默认值 |
|---|---|---|
| `DB_TYPE` | 选择 SQLite 或 MySQL | `sqlite3` |
| `DB_CONF` | 管理数据库路径或 MySQL 连接字符串 | 可执行文件旁的 `data/muse_bot_admin.db` |
| `SESSION_KEY` | 会话签名密钥，需在重启后保持不变 | 自动生成并保存到 `data/admin_session_key` |
| `SESSION_SECURE` | 通过 HTTPS 访问后台时设置为 `true`，浏览器只通过 HTTPS 发送会话 Cookie | `false` |
| `ADMIN_PORT` | 管理平台 HTTP 端口 | `18080` |
| `CHECK_BOT_SEC` | 实例健康检查间隔，单位为秒 | `10` |

## 首次登录

在宿主机打开 [管理平台](http://127.0.0.1:18080)。新数据库的初始用户名和密码均为 `admin`，登录后请立即设置独立的强密码。远程访问请按[安全部署](../../README_ZH.md#安全部署)建立 SSH 隧道。

![管理平台登录页](https://github.com/user-attachments/assets/f6bf8ae6-4c0e-44d9-9115-7e744fc20dc3)

### 旧版升级

* 密码现在使用 bcrypt 存储。旧的无盐 MD5 密码仍然可以登录，并在下次登录成功时自动升级为 bcrypt。
* 如果从未设置过 `SESSION_KEY`，将自动生成随机密钥并保存到 `data/admin_session_key`，已登录的会话会因此失效一次。

-----

## 平台模块概览

### 首页

![image](https://github.com/user-attachments/assets/b12925ca-8d02-4537-84bd-6b0e1ca1686f)
平台首页概览。

### 管理员页面

![image](https://github.com/user-attachments/assets/0f5ccb12-1733-44d4-8922-c0dbd9966372)
管理平台管理员列表。

#### 添加管理员

![image](https://github.com/user-attachments/assets/89c46bc4-4ff5-455d-8dcd-6bfdc275659a)
在此页面，您可以添加新的管理员账户并授予其平台管理权限。

### 机器人管理

![image](https://github.com/user-attachments/assets/518f9341-9e30-41b5-a71f-fff3e398ace0)
管理您已配置的 MuseBot 实例。

#### 添加机器人

添加 MuseBot 实例时，建议启用双向 TLS 认证。

使用自己签发的证书和私钥启动主服务。请将示例中的路径替换为实际路径。

```sh
./MuseBot \
  -telegram_bot_token=xxx \
  -deepseek_token=sk-xxx \
  -crt_file=/path/to/certs/server.crt \
  -ca_file=/path/to/certs/ca.crt \
  -key_file=/path/to/certs/server.key
```

在管理页面填写连接配置。

![image](https://github.com/user-attachments/assets/2a518841-abf6-4a31-b1b3-b26b258a5fab)

本地测试可在独立的临时目录中运行[证书生成脚本](../../admin/shell/generate_cert.sh)。

#### 机器人启动参数

![image](https://github.com/user-attachments/assets/94c65d03-e097-479e-bf2a-f3d5aad431cc)
显示启动 MuseBot 时所有参数。

#### 机器人配置

![image](https://github.com/user-attachments/assets/0e6d3c32-5311-4769-ac42-e9591d4651ad)
修改您的机器人配置。

### 机器人用户

![image](https://github.com/user-attachments/assets/5534971a-e1e2-42d1-9552-0ce37b18444f)
查看和管理所有与您的机器人交互的用户。

### 为用户添加 Token

![image](https://github.com/user-attachments/assets/b9ffc006-764c-46b7-a5ce-703b052c5368)
为特定用户分配和管理 API token，以控制他们对机器人的访问和使用限制。

### 聊天记录页面

![image](https://github.com/user-attachments/assets/7b0a834f-0e62-4bec-9d57-1be22da0828d)
此页面显示机器人与用户之间的完整聊天记录，便于跟踪和分析对话。

### 任务流程页面

此页面可视化所选机器人上每次 `/task` 多智能体工作流的执行过程：

* **运行中的任务**置顶展示（每 2 秒轮询刷新），显示当前状态机阶段（`PLAN` → `EXECUTE` → `REFLECT` ⇄ 循环 → `SUMMARIZE` → 终态）和执行轮次。
* 点击任务进入详情页：高亮当前阶段的流程图、计划步骤卡片（`pending` / `running` / `done` / `failed`，含每步结果）、实时事件时间线（阶段切换、计划生成、步骤开始/结束、工具调用及耗时、授权请求）以及最终回答。
- 结束的任务会持久化到 `task_runs` 表，可在历史列表中按耗时和结果浏览。
