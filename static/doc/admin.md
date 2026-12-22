# MuseBot Admin

[Documentation](README.md) · [Secure deployment](../../README.md#secure-deployment) · [Frontend development](../../admin/packages/adminui/README.md)

Use MuseBot Admin to manage bot instances, users, model settings and tasks. The Docker image already runs the admin service. For standalone deployments, restrict access with a firewall before startup. The service listens on all interfaces on port `18080` by default. `ADMIN_PORT` changes only the port number.

## Standalone setup

Build and run from the repository root. Release archives already include `MuseBotAdmin`.

```sh
go build -o MuseBotAdmin ./admin
./MuseBotAdmin
```

### Configuration

| Environment variable | Purpose | Default |
|---|---|---|
| `DB_TYPE` | Select SQLite or MySQL | `sqlite3` |
| `DB_CONF` | Admin database path or MySQL connection string | `data/muse_bot_admin.db` next to the executable |
| `SESSION_KEY` | Session signing key. Keep it stable across restarts. | Generated and saved to `data/admin_session_key` |
| `SESSION_SECURE` | Set to `true` when serving the console over HTTPS so browsers send the session cookie only over HTTPS | `false` |
| `ADMIN_PORT` | Admin HTTP port | `18080` |
| `CHECK_BOT_SEC` | Health check interval in seconds | `10` |

## First login

Open [MuseBot Admin](http://127.0.0.1:18080) on the host. For a new database, the username and password are both `admin`. Set a strong, unique password immediately. For remote access, follow the [SSH tunnel instructions](../../README.md#secure-deployment).

![Admin sign-in page](https://github.com/user-attachments/assets/f6bf8ae6-4c0e-44d9-9115-7e744fc20dc3)

### Upgrading

* Passwords are now stored as bcrypt hashes. Old unsalted MD5 passwords still
  work and are transparently re-hashed on your next successful login.
* If you never set `SESSION_KEY`, a random key is generated and saved to
  `data/admin_session_key`, invalidating existing login sessions once.

-----

## Platform Modules Overview

### Home Page

![image](https://github.com/user-attachments/assets/b12925ca-8d02-4537-84bd-6b0e1ca1686f)

An overview of the platform's home page.

### Admin Page

![image](https://github.com/user-attachments/assets/0f5ccb12-1733-44d4-8922-c0dbd9966372)

A list of administrators for the management platform.

#### Add Admin

![image](https://github.com/user-attachments/assets/89c46bc4-4ff5-455d-8dcd-6bfdc275659a)

On this page, you can add new administrator accounts and grant them platform management permissions.

### Bot Management

![image](https://github.com/user-attachments/assets/518f9341-9e30-41b5-a71f-fff3e398ace0)

Manage your configured MuseBot instances.

#### Add Bot

Configure and add new MuseBot instances on this page. For enhanced security, it's highly recommended to use **mutual TLS**.
Start the main service with your own certificates and private key. Replace the example paths with your local paths.

```sh
./MuseBot \
  -telegram_bot_token=xxx \
  -deepseek_token=sk-xxx \
  -crt_file=/path/to/certs/server.crt \
  -ca_file=/path/to/certs/ca.crt \
  -key_file=/path/to/certs/server.key
```

Enter the connection settings in the admin console.

![image](https://github.com/user-attachments/assets/2a518841-abf6-4a31-b1b3-b26b258a5fab)

For local testing, run the [certificate generation script](../../admin/shell/generate_cert.sh) in a separate temporary directory.

#### Bot Start Parameter

![image](https://github.com/user-attachments/assets/94c65d03-e097-479e-bf2a-f3d5aad431cc)

Show all Parameters when starting the MuseBot.

#### Bot Config

![image](https://github.com/user-attachments/assets/0e6d3c32-5311-4769-ac42-e9591d4651ad)

Modify the configuration of your bot.

### MCP Shop
![image](https://github.com/user-attachments/assets/9ade4136-b261-462c-b59b-8755d71fb7a5)
multi mcp clients for telegram deepseek bot

### Add MCP 
![image](https://github.com/user-attachments/assets/9c6679d4-1417-49fa-ad55-3279e2b55995)
add mcp client for telegram deepseek bot


### Bot Users

![image](https://github.com/user-attachments/assets/5534971a-e1e2-42d1-9552-0ce37b18444f)

View and manage all users who interact with your bots.

### Add Token to User

![image](https://github.com/user-attachments/assets/b9ffc006-764c-46b7-a5ce-703b052c5368)

Allocate and manage API tokens for specific users to control their access and usage limits for the bot.

### Chat History Page

![image](https://github.com/user-attachments/assets/7b0a834f-0e62-4bec-9d57-1be22da0828d)

This page displays the complete chat history between the bot and users, making it easy to track and analyze
conversations.

### Chat Page
![image](https://github.com/user-attachments/assets/b8c9c3e0-467b-44b2-9186-f0c9344b5633)
chat with your telegram deepseek bot 

### Task Flow Page

This page visualizes every `/task` multi-agent workflow run on the selected bot:

* **Running tasks** are listed on top (polled every 2s) and show the current state-machine stage (`PLAN` → `EXECUTE` → `REFLECT` ⇄ loop → `SUMMARIZE` → terminal state) and the execution loop counter.
* Click a run to open the detail view: a flow diagram of the stages with the current one highlighted, plan step cards (`pending` / `running` / `done` / `failed` with per-step results), a live event timeline (stage switches, plan creation, step start/finish, tool calls with duration, approval requests), and the final answer.
* Finished runs are persisted in the `task_runs` table and browsable in the history list with duration and outcome.
