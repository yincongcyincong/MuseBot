CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id varchar(100) NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			token INTEGER NOT NULL DEFAULT '0',
			avail_token INTEGER NOT NULL DEFAULT 0,
			create_time INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			llm_config TEXT NOT NULL
		);

CREATE INDEX IF NOT EXISTS idx_users_user_id ON users(user_id);

CREATE TABLE IF NOT EXISTS records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id varchar(100) NOT NULL DEFAULT '0',
			question TEXT NOT NULL,
			answer TEXT NOT NULL,
			content TEXT NOT NULL,
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			token INTEGER NOT NULL DEFAULT 0,
			mode VARCHAR(100) NOT NULL DEFAULT '',
			record_type INTEGER NOT NULL DEFAULT 0, -- SQLite中用INTEGER代替tinyint
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		);

CREATE INDEX IF NOT EXISTS idx_records_user_id ON records(user_id);

CREATE INDEX IF NOT EXISTS idx_records_create_time ON records(create_time);

CREATE TABLE IF NOT EXISTS rag_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_name VARCHAR(255) NOT NULL DEFAULT '',
			file_md5 VARCHAR(255) NOT NULL DEFAULT '',
			vector_id TEXT NOT NULL DEFAULT '',
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		);

CREATE TABLE IF NOT EXISTS cron (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cron_name VARCHAR(255) NOT NULL DEFAULT '',
			cron VARCHAR(255) NOT NULL DEFAULT '',
			target_id TEXT NOT NULL,
			group_id TEXT NOT NULL,
			command VARCHAR(255) NOT NULL DEFAULT '',
			prompt TEXT NOT NULL,
			status INTEGER NOT NULL DEFAULT 1, -- 0:disable 1:enable
			cron_job_id INTEGER NOT NULL DEFAULT '0',
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
		    type VARCHAR(255) NOT NULL DEFAULT '',
		    create_by VARCHAR(255) NOT NULL DEFAULT ''
		);

CREATE TABLE IF NOT EXISTS memories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id varchar(100) NOT NULL DEFAULT '0',
			content TEXT NOT NULL,
			create_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0'
		);

CREATE INDEX IF NOT EXISTS idx_memories_user_id ON memories(user_id);

CREATE TABLE IF NOT EXISTS webhooks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			webhook_name VARCHAR(255) NOT NULL DEFAULT '',
			token_hash VARCHAR(255) NOT NULL,
			source VARCHAR(255) NOT NULL DEFAULT 'generic',
			type VARCHAR(255) NOT NULL DEFAULT '',
			target_id TEXT NOT NULL,
			group_id TEXT NOT NULL,
			command VARCHAR(255) NOT NULL DEFAULT '',
			prompt_template TEXT NOT NULL,
			status INTEGER NOT NULL DEFAULT 1, -- 0:disable 1:enable
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			create_by VARCHAR(255) NOT NULL DEFAULT ''
		);

CREATE UNIQUE INDEX IF NOT EXISTS idx_webhooks_token_hash ON webhooks(token_hash);

CREATE TABLE IF NOT EXISTS task_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id VARCHAR(64) NOT NULL,
			user_id VARCHAR(128) NOT NULL DEFAULT '',
			chat_id VARCHAR(128) NOT NULL DEFAULT '',
			content TEXT NOT NULL,
			state VARCHAR(16) NOT NULL DEFAULT '',
			loop_count INTEGER NOT NULL DEFAULT 0,
			steps TEXT NOT NULL DEFAULT '',
			events TEXT NOT NULL DEFAULT '',
			final_result TEXT NOT NULL DEFAULT '',
			err_msg TEXT NOT NULL DEFAULT '',
			start_time INTEGER NOT NULL DEFAULT '0',
			end_time INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		);

CREATE INDEX IF NOT EXISTS idx_task_runs_start_time ON task_runs(start_time);
