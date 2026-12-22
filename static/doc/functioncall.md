## Configuring the `MCP_CONF_PATH` Environment Variable for MCP Servers (Go Binary)

This document guides you on configuring the **`MCP_CONF_PATH`** environment variable when using the Go binary of the **`MuseBot`** project. This allows you to use a custom MCP server configuration.

### Multiple MCP servers with the same tools

Give each entry in `mcpServers` a distinct name, such as `grafana-one` and `grafana-two`. Use `description` to explain which environment each server connects to. The model sees names and descriptions, so keep credentials out of them.

- With `USE_TOOLS=true`, ordinary chat receives all enabled external MCP tools. For example, `mcp__grafana-one__lookup` and `mcp__grafana-two__lookup` both call `lookup` on the selected server. Long or special names get a short alias. MuseBot rejects ambiguous bare names.
- With `USE_TOOLS=false`, ordinary chat omits these tools. Use `/task` or `/mcp` to select a server by name and description. Each execution step receives only the selected server's tools. Both commands share a planner that can use recent conversation history when enabled, subject to context and expiry limits.

### 1. Create the MCP Configuration File

First, you'll need to create a JSON file that defines your MCP servers. Here's an example configuration, including settings for GitHub, Playwright, Amap (amap-mcp-server), and Amap Maps (amap-maps) MCP servers. You can modify this file to suit your specific needs.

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

**Please note:**

* Replace **<YOUR\_TOKEN>** with your actual GitHub personal access token and Amap API key.
* The **`url`** fields for **`amap-mcp-server`** and **`playwright`** MCP servers point to services running locally. Ensure these services are running and accessible.
* You can add or remove MCP server configurations as needed.

Save this file to a directory of your choice. For instance, you might name it **`mcp_config.json`** and place it in the project's root directory.

### 2. Run locally

Set `MCP_CONF_PATH` to the configuration file before starting MuseBot.

```sh
MCP_CONF_PATH=/path/to/mcp_config.json ./MuseBot
```

### 3. Docker

Save the configuration as `mcp.json` in a dedicated host directory. Add `-v /path/to/mcp:/app/conf/mcp` to the [Docker command](../../README.md#deploy-with-docker). Give the container user `appuser` read access and grant write access only if you edit MCP settings through MuseBot. Keep credentials out of the image.

---

### 4. Example: a keyless remote MCP server (deed.page)

Remote servers only need a `url`. MuseBot detects Streamable HTTP or SSE from the
endpoint. For example, [deed.page](https://deed.page) is a free static hosting
service with a keyless MCP endpoint. With it, `/task` or `/mcp` runs can publish
an HTML page and reply with its URL:

```json
{
    "mcpServers": {
       "deed-page": {
          "url": "https://deed.page/mcp"
       }
    }
}
```

You can also add it at runtime through the MCP management in `/task`, for example
"add an MCP server named deed-page with url https://deed.page/mcp".

**Please note:**

* **Published pages are public.** Anyone with the URL can open them, so don't ask the bot to publish secrets or private chat content.
* MuseBot exposes every tool the server lists (about two dozen, including `publish_site`, `get_site` and `delete_site`). Remove the entry or set `"disabled": true` when you don't need it.
* `publish_site` returns the page URL and a management token, which shows up in the tool result. Keep the token if you want to update or delete the page. Ask for `ttl_seconds` to make a page expire on its own.
* See the [deed.page docs](https://deed.page/docs) for limits and the full tool list.
