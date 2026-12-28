package db

import (
	"database/sql"
	"fmt"
	"os"
	"slices"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/yincongcyincong/MuseBot/admin/conf"
	"github.com/yincongcyincong/MuseBot/db/migrate"
	"github.com/yincongcyincong/MuseBot/logger"
	botUtils "github.com/yincongcyincong/MuseBot/utils"
)

var adminSchema = migrate.Schema{
	Tables: []migrate.Table{
		{
			Name: "admin_users",
			SQLite: `
			CREATE TABLE admin_users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username VARCHAR(255) NOT NULL DEFAULT '',
				password VARCHAR(100) NOT NULL DEFAULT '',
				create_time int(10) NOT NULL DEFAULT '0',
				update_time int(10) NOT NULL DEFAULT '0'
			)`,
			MySQL: `
			CREATE TABLE IF NOT EXISTS admin_users (
				id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				username VARCHAR(255) NOT NULL DEFAULT '',
				password VARCHAR(100) NOT NULL DEFAULT '',
				create_time int(10) NOT NULL DEFAULT '0',
				update_time int(10) NOT NULL DEFAULT '0'
			)`,
		},
		{
			Name: "bot",
			SQLite: `
			CREATE TABLE bot (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				address VARCHAR(255) NOT NULL DEFAULT '',
				name VARCHAR(255) NOT NULL DEFAULT '',
				key_file TEXT NOT NULL,
				crt_file TEXT NOT NULL,
				ca_file TEXT NOT NULL,
				command TEXT NOT NULL,
				create_time int(11) NOT NULL DEFAULT '0',
				update_time int(11) NOT NULL DEFAULT '0',
				is_deleted int(10) NOT NULL DEFAULT '0'
			)`,
			MySQL: `
			CREATE TABLE IF NOT EXISTS bot (
				id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				address VARCHAR(255) NOT NULL DEFAULT '',
				name VARCHAR(255) NOT NULL DEFAULT '',
				key_file TEXT NOT NULL,
				crt_file TEXT NOT NULL,
				ca_file TEXT NOT NULL,
				command TEXT NOT NULL,
				create_time int(11) NOT NULL DEFAULT '0',
				update_time int(11) NOT NULL DEFAULT '0',
				is_deleted int(10) NOT NULL DEFAULT '0'
			)`,
		},
	},
	Columns: []migrate.Column{
		{Table: "bot", Name: "name", SQLite: "VARCHAR(255) NOT NULL DEFAULT ''", MySQL: "VARCHAR(255) NOT NULL DEFAULT ''"},
		{Table: "bot", Name: "key_file", SQLite: "TEXT NOT NULL DEFAULT ''", MySQL: "TEXT NOT NULL"},
		{Table: "bot", Name: "ca_file", SQLite: "TEXT NOT NULL DEFAULT ''", MySQL: "TEXT NOT NULL"},
		{Table: "bot", Name: "command", SQLite: "TEXT NOT NULL DEFAULT ''", MySQL: "TEXT NOT NULL"},
	},
	Relax: []migrate.Relax{
		{Table: "bot", Name: "secret_file", MySQL: "TEXT NULL"},
	},
}

var (
	DB *sql.DB
)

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

	if err := upgradeSchema(DB, conf.BaseConfInfo.DBType, conf.BaseConfInfo.DBConf); err != nil {
		logger.Fatal("upgrade database schema fail", "err", err)
	}

	if err := ensureAdminUser(); err != nil {
		logger.Fatal("ensure admin user fail", "err", err)
	}

	if err := ensureDefaultBot(); err != nil {
		logger.Fatal("ensure default bot fail", "err", err)
	}

	logger.Info("db initialize successfully")
}

const (
	defaultBotAddress = "http://127.0.0.1:36060"
	defaultBotName    = "MuseBot"
	defaultBotCommand = "-bot_name=MuseBot\n-http_host=127.0.0.1:36060"
)

func ensureDefaultBot() error {
	var count int
	err := DB.QueryRow(`SELECT COUNT(*) FROM bot WHERE is_deleted = 0`).Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		now := time.Now().Unix()
		_, err = DB.Exec(`INSERT INTO bot (address, name, key_file, crt_file, ca_file, create_time, update_time, is_deleted, command) VALUES (?, ?, '', '', '', ?, ?, 0, ?)`,
			defaultBotAddress, defaultBotName, now, now, defaultBotCommand)
		if err != nil {
			return err
		}
		logger.Info("no bot configured, seeded default local bot", "address", defaultBotAddress)
	}

	return nil
}

func ensureAdminUser() error {
	var count int
	err := DB.QueryRow(`SELECT COUNT(*) FROM admin_users`).Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		hash, err := HashPassword(DefaultAdminPassword)
		if err != nil {
			return err
		}
		now := time.Now().Unix()
		_, err = DB.Exec(`INSERT INTO admin_users (username, password, create_time, update_time) VALUES ('admin', ?, ?, ?)`,
			hash, now, now)
		if err != nil {
			return err
		}
		logger.Warn("initial admin account created with the default password; change it after first login",
			"username", "admin", "password", DefaultAdminPassword)
		return nil
	}

	return nil
}

func upgradeSchema(db *sql.DB, dialect, dsn string) error {
	result, err := migrate.Upgrade(db, dialect, dsn, adminSchema)
	if err != nil {
		return err
	}
	if result.Backup != "" {
		logger.Info("backed up database before schema upgrade", "backup", result.Backup)
	}
	for _, change := range result.Changes {
		logger.Info("database schema upgraded", "change", change)
	}
	if slices.Contains(result.Changes, "create table admin_users") {
		copied, err := copyLegacyAdminUsers(db, dialect)
		if err != nil {
			return fmt.Errorf("copy admin accounts from users: %w", err)
		}
		if copied > 0 {
			logger.Info("copied admin accounts from the legacy users table", "count", copied)
		}
	}
	return nil
}

func copyLegacyAdminUsers(db *sql.DB, dialect string) (int64, error) {
	for _, column := range []string{"username", "password"} {
		if ok, err := migrate.ColumnExists(db, dialect, "users", column); err != nil || !ok {
			return 0, err
		}
	}
	result, err := db.Exec(`INSERT INTO admin_users (id, username, password, create_time, update_time)
		SELECT id, username, password, create_time, update_time FROM users`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
