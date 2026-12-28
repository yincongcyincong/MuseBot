package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/logger"
	botUtils "github.com/yincongcyincong/MuseBot/utils"
)

var (
	sqlite3TableSQLs = map[string]string{
		"users": `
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
		);
		CREATE INDEX IF NOT EXISTS idx_users_user_id ON users(user_id);
	`,
		"records": `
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
			record_type INTEGER NOT NULL DEFAULT 0, -- SQLite中用INTEGER代替tinyint
			from_bot VARCHAR(255) NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_records_user_id ON records(user_id);
		CREATE INDEX IF NOT EXISTS idx_records_create_time ON records(create_time);
	`,
		"rag_files": `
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
	`,
		"cron": `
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
	`,
		"memories": `
		CREATE TABLE IF NOT EXISTS memories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id varchar(100) NOT NULL DEFAULT '0',
			content TEXT NOT NULL,
			create_time INTEGER NOT NULL DEFAULT '0',
			is_deleted INTEGER NOT NULL DEFAULT '0'
		);
		CREATE INDEX IF NOT EXISTS idx_memories_user_id ON memories(user_id);
	`,
		"webhooks": `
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
	`,
		"task_runs": `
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
	`,
	}

	mysqlInitializeSQLs = []string{
		`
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
           llm_config TEXT NOT NULL,
           
           -- 嵌入索引：idx_users_user_id
           INDEX idx_users_user_id (user_id)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
		`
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
           from_bot VARCHAR(255) NOT NULL DEFAULT '',
           
           -- 嵌入索引：idx_records_user_id 和 idx_records_create_time
           INDEX idx_records_user_id (user_id),
           INDEX idx_records_create_time (create_time)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
		`CREATE TABLE IF NOT EXISTS rag_files (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          file_name VARCHAR(255) NOT NULL DEFAULT '',
          file_md5 VARCHAR(255) NOT NULL DEFAULT '',
          vector_id TEXT NOT NULL,
          create_time INT(10) NOT NULL DEFAULT 0,
          update_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,
          from_bot VARCHAR(255) NOT NULL DEFAULT ''
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
		`CREATE TABLE IF NOT EXISTS cron (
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
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
		`CREATE TABLE IF NOT EXISTS memories (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          user_id varchar(100) NOT NULL DEFAULT '0',
          content TEXT NOT NULL,
          create_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,

          INDEX idx_memories_user_id (user_id)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
		`CREATE TABLE IF NOT EXISTS webhooks (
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
          create_by VARCHAR(255) NOT NULL DEFAULT '',

          UNIQUE INDEX idx_webhooks_token_hash (token_hash)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
		`CREATE TABLE IF NOT EXISTS task_runs (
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
          from_bot VARCHAR(255) NOT NULL DEFAULT '',

          INDEX idx_task_runs_start_time (start_time)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`,
	}
)

var (
	DB *sql.DB
)

type DailyStat struct {
	Date     string `json:"date"`
	NewCount int    `json:"new_count"`
}

func InitTable() {
	var err error
	if _, err = os.Stat(botUtils.GetAbsPath("data")); os.IsNotExist(err) {
		err := os.MkdirAll(botUtils.GetAbsPath("data"), 0755)
		if err != nil {
			logger.Fatal("create direction fail:", "err", err)
			return
		}
		logger.Info("✅ create direction success")
	}

	DB, err = sql.Open(conf.BaseConfInfo.DBType, conf.BaseConfInfo.DBConf)
	if err != nil {
		logger.Fatal(err.Error())
	}

	switch conf.BaseConfInfo.DBType {
	case "sqlite3":
		err = initializeSqlite3Table(DB)
		if err != nil {
			logger.Fatal("create sqlite table fail", "err", err)
		}
	case "mysql":
		err = initializeMySQLTables(DB)
		if err != nil {
			logger.Fatal("create mysql table fail", "err", err)
		}
	}
	if err = addMissingColumns(DB, conf.BaseConfInfo.DBType); err != nil {
		logger.Fatal("migrate table columns fail", "err", err)
	}

	InsertRecord(context.Background())

	logger.Info("db initialize successfully")
}

func initializeMySQLTables(db *sql.DB) error {
	for i, sqlStr := range mysqlInitializeSQLs {
		_, err := db.Exec(sqlStr)
		if err != nil {
			logger.Error("check table fail", "err", err)
			return fmt.Errorf("execute SQL batch %d fail: %v\nSQL: %s", i+1, err, sqlStr)
		}
	}

	return nil
}

func initializeSqlite3Table(db *sql.DB) error {
	for tableName, createSQL := range sqlite3TableSQLs {
		_, err := db.Exec(createSQL)
		if err != nil {
			logger.Error("check table fail", "tableName", tableName, "err", err)
			return fmt.Errorf("create table %s fail: %v", tableName, err)
		}
	}

	return nil
}

type tableColumn struct {
	table      string
	name       string
	definition map[string]string
}

var addedColumns = []tableColumn{
	{"users", "prompt_token", map[string]string{"sqlite3": "INTEGER NOT NULL DEFAULT 0", "mysql": "BIGINT NOT NULL DEFAULT 0"}},
	{"users", "completion_token", map[string]string{"sqlite3": "INTEGER NOT NULL DEFAULT 0", "mysql": "BIGINT NOT NULL DEFAULT 0"}},
	{"records", "prompt_token", map[string]string{"sqlite3": "INTEGER NOT NULL DEFAULT 0", "mysql": "INT(10) NOT NULL DEFAULT 0"}},
	{"records", "completion_token", map[string]string{"sqlite3": "INTEGER NOT NULL DEFAULT 0", "mysql": "INT(10) NOT NULL DEFAULT 0"}},
}

func addMissingColumns(db *sql.DB, dbType string) error {
	for _, column := range addedColumns {
		definition, ok := column.definition[dbType]
		if !ok {
			continue
		}
		exists, err := columnExists(db, dbType, column.table, column.name)
		if err != nil {
			return fmt.Errorf("check column %s.%s: %w", column.table, column.name, err)
		}
		if exists {
			continue
		}
		if _, err := db.Exec("ALTER TABLE " + column.table + " ADD COLUMN " + column.name + " " + definition); err != nil {
			return fmt.Errorf("add column %s.%s: %w", column.table, column.name, err)
		}
		logger.Info("added table column", "table", column.table, "column", column.name)
	}
	return nil
}

func columnExists(db *sql.DB, dbType, table, column string) (bool, error) {
	var count int
	var err error
	switch dbType {
	case "sqlite3":
		err = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, column).Scan(&count)
	case "mysql":
		err = db.QueryRow("SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?", table, column).Scan(&count)
	}
	return count > 0, err
}
