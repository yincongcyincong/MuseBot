package db

import (
	"database/sql"

	"github.com/yincongcyincong/MuseBot/db/migrate"
	"github.com/yincongcyincong/MuseBot/logger"
)

func upgradeSchema(db *sql.DB, dialect, dsn string) error {
	result, err := migrate.Upgrade(db, dialect, dsn, botSchema)
	if err != nil {
		return err
	}
	if result.Backup != "" {
		logger.Info("backed up database before schema upgrade", "backup", result.Backup)
	}
	for _, change := range result.Changes {
		logger.Info("database schema upgraded", "change", change)
	}
	return nil
}

const (
	sqliteInt  = "INTEGER NOT NULL DEFAULT 0"
	sqliteText = "TEXT NOT NULL DEFAULT ''"
	mysqlInt   = "INT(10) NOT NULL DEFAULT 0"
	mysqlBig   = "BIGINT NOT NULL DEFAULT 0"
)

func varchar(n string) (string, string) {
	return "VARCHAR(" + n + ") NOT NULL DEFAULT ''", "VARCHAR(" + n + ") NOT NULL DEFAULT ''"
}

func column(table, name, sqlite, mysql string) migrate.Column {
	return migrate.Column{Table: table, Name: name, SQLite: sqlite, MySQL: mysql}
}

func varcharColumn(table, name, n string) migrate.Column {
	sqlite, mysql := varchar(n)
	return column(table, name, sqlite, mysql)
}

var botSchema = migrate.Schema{
	Tables: botTables,
	Columns: []migrate.Column{
		column("users", "update_time", sqliteInt, mysqlInt),
		column("users", "token", sqliteInt, mysqlBig),
		column("users", "prompt_token", sqliteInt, mysqlBig),
		column("users", "completion_token", sqliteInt, mysqlBig),
		column("users", "avail_token", sqliteInt, mysqlBig),
		column("users", "create_time", sqliteInt, mysqlInt),
		varcharColumn("users", "from_bot", "255"),
		column("users", "llm_config", sqliteText, "TEXT NOT NULL"),

		column("records", "content", sqliteText, "MEDIUMTEXT NOT NULL"),
		column("records", "create_time", sqliteInt, mysqlInt),
		column("records", "update_time", sqliteInt, mysqlInt),
		column("records", "is_deleted", sqliteInt, mysqlInt),
		column("records", "token", sqliteInt, mysqlInt),
		column("records", "prompt_token", sqliteInt, mysqlInt),
		column("records", "completion_token", sqliteInt, mysqlInt),
		varcharColumn("records", "mode", "100"),
		column("records", "record_type", sqliteInt, "TINYINT(1) NOT NULL DEFAULT 0"),
		varcharColumn("records", "from_bot", "255"),

		column("rag_files", "vector_id", sqliteText, "TEXT NOT NULL"),
		varcharColumn("rag_files", "from_bot", "255"),

		column("cron", "cron_job_id", sqliteInt, mysqlInt),
		varcharColumn("cron", "type", "255"),
		varcharColumn("cron", "create_by", "255"),
	},
	Retypes: []migrate.Retype{
		{Table: "users", Name: "user_id", From: []string{"int", "bigint"}, MySQL: "VARCHAR(100) NOT NULL DEFAULT '0'"},
		{Table: "records", Name: "user_id", From: []string{"int", "bigint"}, MySQL: "VARCHAR(100) NOT NULL DEFAULT '0'"},
		{Table: "records", Name: "question", From: []string{"text"}, MySQL: "MEDIUMTEXT NOT NULL"},
		{Table: "records", Name: "answer", From: []string{"text"}, MySQL: "MEDIUMTEXT NOT NULL"},
		{Table: "records", Name: "content", From: []string{"text"}, MySQL: "MEDIUMTEXT NOT NULL"},
	},
	Indexes: []migrate.Index{
		{Table: "users", Name: "idx_users_user_id", Columns: []string{"user_id"}},
		{Table: "records", Name: "idx_records_user_id", Columns: []string{"user_id"}},
		{Table: "records", Name: "idx_records_create_time", Columns: []string{"create_time"}},
		{Table: "memories", Name: "idx_memories_user_id", Columns: []string{"user_id"}},
		{Table: "webhooks", Name: "idx_webhooks_token_hash", Columns: []string{"token_hash"}, Unique: true},
		{Table: "task_runs", Name: "idx_task_runs_start_time", Columns: []string{"start_time"}},
	},
}

var botTables = []migrate.Table{
	{
		Name: "users",
		SQLite: `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id varchar(100) NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			token INTEGER NOT NULL DEFAULT '0',
			prompt_token INTEGER NOT NULL DEFAULT 0,
			completion_token INTEGER NOT NULL DEFAULT 0,
			avail_token INTEGER NOT NULL DEFAULT 0,
			create_time INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			llm_config TEXT NOT NULL
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS users (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			user_id varchar(100) NOT NULL DEFAULT '0',
			update_time INT(10) NOT NULL DEFAULT 0,
			token BIGINT NOT NULL DEFAULT 0,
			prompt_token BIGINT NOT NULL DEFAULT 0,
			completion_token BIGINT NOT NULL DEFAULT 0,
			avail_token BIGINT NOT NULL DEFAULT 0,
			create_time INT(10) NOT NULL DEFAULT 0,
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			llm_config TEXT NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
	{
		Name: "records",
		SQLite: `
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
			prompt_token INTEGER NOT NULL DEFAULT 0,
			completion_token INTEGER NOT NULL DEFAULT 0,
			mode VARCHAR(100) NOT NULL DEFAULT '',
			record_type INTEGER NOT NULL DEFAULT 0,
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS records (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			user_id varchar(100) NOT NULL DEFAULT '0',
			question MEDIUMTEXT NOT NULL,
			answer MEDIUMTEXT NOT NULL,
			content MEDIUMTEXT NOT NULL,
			create_time INT(10) NOT NULL DEFAULT 0,
			update_time INT(10) NOT NULL DEFAULT 0,
			is_deleted INT(10) NOT NULL DEFAULT 0,
			token INT(10) NOT NULL DEFAULT 0,
			prompt_token INT(10) NOT NULL DEFAULT 0,
			completion_token INT(10) NOT NULL DEFAULT 0,
			mode VARCHAR(100) NOT NULL DEFAULT '',
			record_type tinyint(1) NOT NULL DEFAULT 0 COMMENT '0:text, 1:image 2:video 3: web',
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
	{
		Name: "rag_files",
		SQLite: `
		CREATE TABLE IF NOT EXISTS rag_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_name VARCHAR(255) NOT NULL DEFAULT '',
			file_md5 VARCHAR(255) NOT NULL DEFAULT '',
			vector_id TEXT NOT NULL DEFAULT '',
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS rag_files (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			file_name VARCHAR(255) NOT NULL DEFAULT '',
			file_md5 VARCHAR(255) NOT NULL DEFAULT '',
			vector_id TEXT NOT NULL,
			create_time INT(10) NOT NULL DEFAULT 0,
			update_time INT(10) NOT NULL DEFAULT 0,
			is_deleted INT(10) NOT NULL DEFAULT 0,
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
	{
		Name: "cron",
		SQLite: `
		CREATE TABLE IF NOT EXISTS cron (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cron_name VARCHAR(255) NOT NULL DEFAULT '',
			cron VARCHAR(255) NOT NULL DEFAULT '',
			target_id TEXT NOT NULL,
			group_id TEXT NOT NULL,
			command VARCHAR(255) NOT NULL DEFAULT '',
			prompt TEXT NOT NULL,
			status INTEGER NOT NULL DEFAULT 1,
			cron_job_id INTEGER NOT NULL DEFAULT '0',
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			type VARCHAR(255) NOT NULL DEFAULT '',
			create_by VARCHAR(255) NOT NULL DEFAULT ''
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS cron (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			cron_name VARCHAR(255) NOT NULL DEFAULT '',
			cron VARCHAR(255) NOT NULL DEFAULT '',
			target_id TEXT NOT NULL,
			group_id TEXT NOT NULL,
			command VARCHAR(255) NOT NULL DEFAULT '',
			prompt TEXT NOT NULL,
			status tinyint(1) NOT NULL DEFAULT 1 COMMENT '0:disable 1:enable',
			cron_job_id INT(10) NOT NULL DEFAULT 0,
			create_time INT(10) NOT NULL DEFAULT 0,
			update_time INT(10) NOT NULL DEFAULT 0,
			is_deleted INT(10) NOT NULL DEFAULT 0,
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			type VARCHAR(255) NOT NULL DEFAULT '',
			create_by VARCHAR(255) NOT NULL DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
	{
		Name: "memories",
		SQLite: `
		CREATE TABLE IF NOT EXISTS memories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id varchar(100) NOT NULL DEFAULT '0',
			content TEXT NOT NULL,
			create_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0'
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS memories (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			user_id varchar(100) NOT NULL DEFAULT '0',
			content TEXT NOT NULL,
			create_time INT(10) NOT NULL DEFAULT 0,
			is_deleted INT(10) NOT NULL DEFAULT 0
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
	{
		Name: "webhooks",
		SQLite: `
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
			status INTEGER NOT NULL DEFAULT 1,
			create_time INTEGER NOT NULL DEFAULT '0',
			update_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0',
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			create_by VARCHAR(255) NOT NULL DEFAULT ''
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS webhooks (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			webhook_name VARCHAR(255) NOT NULL DEFAULT '',
			token_hash VARCHAR(255) NOT NULL,
			source VARCHAR(255) NOT NULL DEFAULT 'generic',
			type VARCHAR(255) NOT NULL DEFAULT '',
			target_id TEXT NOT NULL,
			group_id TEXT NOT NULL,
			command VARCHAR(255) NOT NULL DEFAULT '',
			prompt_template TEXT NOT NULL,
			status tinyint(1) NOT NULL DEFAULT 1 COMMENT '0:disable 1:enable',
			create_time INT(10) NOT NULL DEFAULT 0,
			update_time INT(10) NOT NULL DEFAULT 0,
			is_deleted INT(10) NOT NULL DEFAULT 0,
			from_bot VARCHAR(255) NOT NULL DEFAULT '',
			create_by VARCHAR(255) NOT NULL DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
	{
		Name: "task_runs",
		SQLite: `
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
		)`,
		MySQL: `
		CREATE TABLE IF NOT EXISTS task_runs (
			id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			run_id VARCHAR(64) NOT NULL,
			user_id VARCHAR(128) NOT NULL DEFAULT '',
			chat_id VARCHAR(128) NOT NULL DEFAULT '',
			content MEDIUMTEXT NOT NULL,
			state VARCHAR(16) NOT NULL DEFAULT '',
			loop_count INT NOT NULL DEFAULT 0,
			steps MEDIUMTEXT NOT NULL,
			events MEDIUMTEXT NOT NULL,
			final_result MEDIUMTEXT NOT NULL,
			err_msg TEXT NOT NULL,
			start_time INT NOT NULL DEFAULT 0,
			end_time INT NOT NULL DEFAULT 0,
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	},
}
