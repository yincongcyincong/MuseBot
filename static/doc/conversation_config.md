# Conversation Configuration

Configuration requests run inside the unified `/task` workflow. Administrators
send the request to `/task` directly, or enable smart mode (`SMART_MODE=true`)
and phrase it naturally—the classifier routes system requests to `/task`
automatically:

```text
/task Enable smart mode.
/task Add an MCP server named weather, URL https://example.com/mcp, description "Query weather data".
/task Reload skills.
/task Create a skill named release_notes for writing release notes; instructions: write concise user-facing release notes.
/task Create a cron at 08:00 every day with prompt "summarize AI news".
/task Run git status.
```

Inside `/task`, the planner assigns the built-in `bot_config` agent, which
calls the `bot_config` tool with a validated action. MuseBot executes the
action locally and reports each result as part of the task output.

## Access Control

Set admin IDs before using this command:

```bash
export ADMIN_USER_IDS=123456,654321
./MuseBot -admin_user_ids=123456,654321
```

Only users in `admin_user_ids` can run the built-in `shell` and `bot_config` tools. With no admins, or with `0` in the list, both tools are off for everyone. The same rule covers MCP tools that run code on the bot host, such as Playwright's `browser_run_code`. Webhook-triggered runs never count as an admin. The planner rejects empty admin lists and redacts sensitive values when queried. Bot name, HTTP host, database type, database connection, the command allowlist, the file root, the skill path and `mcp_conf_path` cannot be changed at runtime because they define the process security boundary.

### Self-check

Run `./MuseBot doctor` with the same flags, environment variables or `-conf` file as the service. It loads the config without writing it, prints each finding, and exits with code 1 when any check fails. The service also logs the warnings and failures at startup.

| Check | Reports |
|---|---|
| access | `allowed_user_ids` and `allowed_group_ids` are both empty |
| admins | admins are set while the bot is open to everyone |
| commands | `task_auto_approve` is on and the allowlist contains an interpreter such as `bash`, `python3` or `node` (fails); interpreters that still need approval (warns) |
| files | the file root is `/` or the home directory; the saved config, `data/runtime_boundary.json` or the SQLite file is readable by other users |
| network | `http_host` listens on every interface without `ca_file`, naming `/v1/chat/completions` and `/webhook/{token}` when enabled |
| logs | `log/muse_bot.log` still holds a full Telegram bot token |

## Built-in Commands and Files

Commands are executed as argv arrays only—no shell strings or shell operators are parsed—and must be allowlisted before startup:

```bash
export ALLOWED_COMMANDS=git,ls
./MuseBot -allowed_commands=git,ls -command_timeout_sec=60
```

- `-allowed_commands`: comma-separated executable allowlist; equivalent environment variable is `ALLOWED_COMMANDS`.
- `-command_timeout_sec`: maximum command runtime (default 600 seconds); equivalent environment variable is `COMMAND_TIMEOUT_SEC`.
- Commands run inside the file root. A natural-language request may select an existing working directory inside that root.
- A command outside the allowlist triggers an interactive approval: the user can add it to the allowlist and run it right away. Approvals are persisted to `data/runtime_boundary.json` and survive restarts.
- `-task_auto_approve`: auto approve task tool operations (command runs and runtime config changes) without the interactive `/y` confirmation; equivalent environment variable is `TASK_AUTO_APPROVE` (default `false`). Two operations always ask, even with auto-approval: adding or enabling an MCP server (`start_mcp_server`, the prompt shows the full argv or URL), and changing `task_auto_approve`, `admin_user_ids`, `allowed_user_ids` or `allowed_group_ids` (`change_security_config`).

There is no separate file tool: all file operations (list, read, write, edit,
create, move) go through allowlisted shell commands (`ls`, `cat`, `tee`,
`mkdir`, `mv`, ...). Commands run with a working directory inside the
configured file root; a path outside the root used as a working directory is
rejected. Approving a new command persists it to `data/runtime_boundary.json`.

## Supported Operations

- General config: list fields, get a value, and set a supported runtime field.
- MCP: list, add/update, enable, disable, delete, and synchronize servers.
- Skills: list, create, reload, and change the skill directory.
- Cron: list, get, create, update, enable, disable, delete, and clear.
- Commands: run an allowlisted command (including all file operations) and return truncated output.

Configuration actions are part of the `/task` multi-agent workflow: the task
planner sees the `bot_config` agent, the assigned sub-agent emits a constrained
JSON action, and MuseBot validates and executes it locally before reporting
the result.
