## 配置 `MCP_CONF_PATH` 环境变量以使用 MCP 服务器 (Go 二进制文件)

本文档将指导您如何在 `MuseBot` 项目中使用 Go 二进制文件时配置 `MCP_CONF_PATH` 环境变量，以便使用自定义的 MCP 服务器配置。

### 多个 MCP 实例提供同名工具

在 `mcpServers` 里给每个实例设置不同的名称，例如 `grafana-one` 和 `grafana-two`。用 `description` 说明对应的环境和用途。模型可以看到这些名称和描述，请勿在描述中填写密码或令牌。

- `USE_TOOLS=true` 时，普通聊天会收到所有启用的外部 MCP 工具。两个实例的 `lookup` 会分别显示为 `mcp__grafana-one__lookup` 和 `mcp__grafana-two__lookup`。调用时，MuseBot 将原始名称 `lookup` 发给选中的实例。工具名过长或含特殊字符时会自动生成短别名。仅返回同名工具的原始名称时，系统会拒绝有歧义的调用。
- `USE_TOOLS=false` 时，普通聊天不附带这些工具。仍可使用 `/task` 或 `/mcp`，例如 `/task 查询 grafana-two 中的支付看板`。规划器先根据名称和描述选择服务，执行步骤只接收选中服务的工具。两种命令共用规划流程，启用历史记录时可继续追问，历史长度和有效期受上下文配置限制。

### 1. 创建 MCP 配置文件

首先，您需要创建一个 JSON 文件来定义您的 MCP 服务器。以下是一个示例配置，其中包含了 GitHub、Playwright、高德地图 (amap-mcp-server) 和高德地图 (amap-maps) 的 MCP 服务器设置。您可以根据您的需求修改此文件。

```json
{
    "mcpServers": {
       "github": {
          "command": "docker",
          "args": [
             "run",
             "-i",
             "--rm",
             "-e",
             "GITHUB_PERSONAL_ACCESS_TOKEN",
             "ghcr.io/github/github-mcp-server"
          ],
          "env": {
             "GITHUB_PERSONAL_ACCESS_TOKEN": "<YOUR_TOKEN>"
          }
       },
       "playwright": {
          "url": "http://localhost:8931/sse"
       },
       "amap-mcp-server": {
          "url": "http://localhost:8000/mcp"
       },
       "amap-maps": {
          "command": "npx",
          "args": [
             "-y",
             "@amap/amap-maps-mcp-server"
          ],
          "env": {
             "AMAP_MAPS_API_KEY": "<YOUR_TOKEN>"
          }
       }
    }
}
```

**请注意：**

* 将 **<YOUR\_TOKEN>** 替换为您的实际 GitHub 个人访问令牌和高德地图 API 密钥。
* `amap-mcp-server` 和 `playwright` MCP 服务器的 `url` 字段指向本地运行的服务。您需要确保这些服务正在运行并可访问。
* 您可以根据需要添加或删除 MCP 服务器配置。

将此文件保存到您选择的目录，例如，您可以将其命名为 **mcp\_config.json** 并放置在项目根目录下。

### 2. 设置 `MCP_CONF_PATH` 环境变量

对于 Go 二进制文件，设置 `MCP_CONF_PATH` 环境变量的方法与 Python 脚本类似，主要是在运行二进制文件之前，确保环境变量已被正确设置。

#### 方法一：直接在命令行中设置 (临时)

如果您只是想临时运行二进制文件并测试配置，可以在运行之前在命令行中设置环境变量：

**Linux/macOS:**

```bash
export MCP_CONF_PATH=/path/to/your/mcp_config.json
./MuseBot # 假设这是您的 Go 二进制文件
```

#### 方法二：在 Docker Compose 或 Dockerfile 中设置 (如果您使用 Docker)

如果您通过 Docker 部署 `MuseBot`，您可以在文件 `Dockerfile` 中设置环境变量。


**在 `Dockerfile` 中设置：**

```dockerfile
# ... 其他 Dockerfile 指令 ...

COPY mcp_config.json /app/mcp_config.json

ENV MCP_CONF_PATH /app/mcp_config.json

# ... 其他 Dockerfile 指令 ...
```

### 3. 运行 `MuseBot` Go 二进制文件

在设置好 `MCP_CONF_PATH` 环境变量后，您可以正常运行 `MuseBot` 的 Go 二进制文件。项目将加载您指定的 MCP 配置文件，并能够使用其中定义的 MCP 服务器。

例如：

```bash
./MuseBot \
-telegram_bot_token=xxxx \
-deepseek_token=sk-xxx \
-use_tools=true
```

现在，您的 `MuseBot` 应该能够与您配置的 MCP 服务器进行交互。
---

### 4. 示例：无需密钥的远程 MCP 服务器（deed.page）

远程服务器只需要配置 `url`，MuseBot 会自动识别 Streamable HTTP 或 SSE。例如
[deed.page](https://deed.page) 是一个免费的静态托管服务，提供无需密钥的 MCP 端点，
`/task` 或 `/mcp` 可以用它发布 HTML 页面并返回页面链接：

```json
{
    "mcpServers": {
       "deed-page": {
          "url": "https://deed.page/mcp"
       }
    }
}
```

也可以在 `/task` 中通过 MCP 管理功能在运行时添加，例如“添加名为 deed-page、url 为 https://deed.page/mcp 的 MCP 服务器”。

**注意：**

* **发布的页面是公开的**，任何拿到链接的人都能访问，请不要让机器人发布密钥或私密聊天内容。
* MuseBot 会暴露该服务器列出的全部工具（二十多个，包括 `publish_site`、`get_site` 和 `delete_site`）。不需要时请删除该条目或设置 `"disabled": true`。
* `publish_site` 会返回页面链接和管理 token，token 会出现在工具结果中。如需更新或删除页面请保存它；可以让模型设置 `ttl_seconds` 让页面自动过期。
* 限制和完整工具列表见 [deed.page 文档](https://deed.page/docs)。
