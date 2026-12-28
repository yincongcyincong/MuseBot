package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
)

var legacyStatement = regexp.MustCompile(`;\s*(?:\n|$)`)

func legacySchemas(t *testing.T, dialect string) map[string]string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("testdata", "legacy", dialect+"_*.sql"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	schemas := make(map[string]string, len(paths))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		version := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), dialect+"_"), ".sql")
		schemas[version] = string(raw)
	}
	return schemas
}

func execLegacy(t *testing.T, db *sql.DB, script string) {
	t.Helper()
	for _, stmt := range legacyStatement.Split(script, -1) {
		if strings.TrimSpace(stmt) != "" {
			_, err := db.Exec(stmt)
			require.NoError(t, err, stmt)
		}
	}
}

func seedLegacyRows(t *testing.T, db *sql.DB, dialect string) {
	t.Helper()
	for table, values := range map[string]map[string]string{
		"users":   {"user_id": "1001", "name": "1001"},
		"records": {"user_id": "1001", "name": "1001", "question": "old question", "answer": "old answer"},
	} {
		columns, err := legacyColumns(db, dialect, table)
		require.NoError(t, err)
		var names, args []string
		for _, column := range columns {
			value, known := values[column.name]
			if !known && !column.required {
				continue
			}
			if !known {
				value = column.zero
			}
			names = append(names, column.name)
			args = append(args, value)
		}
		placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(args)), ", ")
		anyArgs := make([]any, len(args))
		for i := range args {
			anyArgs[i] = args[i]
		}
		_, err = db.Exec("INSERT INTO "+table+" ("+strings.Join(names, ", ")+") VALUES ("+placeholders+")", anyArgs...)
		require.NoError(t, err, table)
	}
}

type legacyColumn struct {
	name     string
	required bool
	zero     string
}

func legacyColumns(db *sql.DB, dialect, table string) ([]legacyColumn, error) {
	query := `SELECT name, "notnull" = 1 AND dflt_value IS NULL AND pk = 0, lower(type) FROM pragma_table_info(?)`
	if dialect == "mysql" {
		query = `SELECT COLUMN_NAME, IS_NULLABLE = 'NO' AND COLUMN_DEFAULT IS NULL AND COLUMN_KEY <> 'PRI', DATA_TYPE
			FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION`
	}
	rows, err := db.Query(query, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns []legacyColumn
	for rows.Next() {
		var c legacyColumn
		var dataType string
		if err := rows.Scan(&c.name, &c.required, &dataType); err != nil {
			return nil, err
		}
		if strings.Contains(dataType, "int") {
			c.zero = "0"
		}
		columns = append(columns, c)
	}
	return columns, rows.Err()
}

func useTestDB(t *testing.T, db *sql.DB, dialect string) {
	t.Helper()
	prevDB, prevConf := DB, *conf.BaseConfInfo
	DB = db
	conf.BaseConfInfo.DBType = dialect
	conf.BaseConfInfo.BotName = "upgrade-test"
	t.Cleanup(func() { DB, *conf.BaseConfInfo = prevDB, prevConf })
}

func exerciseCurrentSchema(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	userID := "openai_api:客户端"

	_, err := InsertUser(userID, `{"txt_type":"deepseek"}`)
	require.NoError(t, err)
	user, err := GetUserByID(userID)
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Equal(t, "deepseek", user.LLMConfigRaw.TxtType)
	require.NoError(t, UpdateUserLLMConfig(userID, `{"txt_type":"openai"}`))
	require.NoError(t, AddAvailToken(userID, 10))
	require.NoError(t, AddTokenUsage(userID, TokenUsage{Total: 3, Prompt: 2, Completion: 1}))
	users, err := GetUserByPage(1, 10, userID)
	require.NoError(t, err)
	require.Len(t, users, 1)
	_, err = GetUsers()
	require.NoError(t, err)

	question := strings.Repeat("长", 30000)
	id, err := InsertRecordInfo(ctx, &Record{UserId: userID, Question: question, Answer: "a", Content: "c", Token: 4, PromptToken: 3, CompletionToken: 1})
	require.NoError(t, err)
	require.NoError(t, UpdateRecordInfo(&Record{ID: id, UserId: userID, Answer: "b", Token: 1}))
	require.NoError(t, AddRecordToken(ctx, id, userID, 1))
	require.NoError(t, AddRecordContent(id, "data"))
	records, err := GetRecordList(userID, 1, 10, -1, "")
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, question, records[0].Question)
	usage, err := GetTokenByUserIdAndTime(userID, 0, time.Now().Unix()+1)
	require.NoError(t, err)
	require.Equal(t, 6, usage.Total)
	_, err = GetRecordCount(userID, -1, "")
	require.NoError(t, err)

	_, err = InsertRagFile("doc.md", "md5")
	require.NoError(t, err)
	require.NoError(t, UpdateVectorIdByFileMd5("md5", "v1"))
	files, err := GetRagFileByFileName("doc.md")
	require.NoError(t, err)
	require.Len(t, files, 1)

	cronID, err := InsertCron("daily", "0 0 9 * * *", "t", "g", "/chat", "hi", "telegram", userID)
	require.NoError(t, err)
	require.NoError(t, UpdateCronJobId(cronID, 3))
	crons, err := GetActiveCrons()
	require.NoError(t, err)
	require.NotEmpty(t, crons)

	require.NoError(t, ReplaceMemories(ctx, userID, []string{"likes tea"}))
	require.Len(t, GetMemories(userID), 1)

	_, err = InsertWebhook("hook", "hash-"+userID, "generic", "telegram", "t", "g", "/chat", "{{.body}}", userID)
	require.NoError(t, err)
	hook, err := GetWebhookByTokenHash("hash-" + userID)
	require.NoError(t, err)
	require.NotNil(t, hook)

	require.NoError(t, InsertTaskRun(&TaskRunRecord{RunId: "run-1", UserId: userID, Content: "task", StartTime: time.Now().Unix()}))
	run, err := GetTaskRunByRunID("run-1")
	require.NoError(t, err)
	require.NotNil(t, run)
}

func upgradeLegacy(t *testing.T, db *sql.DB, dialect, dsn, script string) {
	t.Helper()
	execLegacy(t, db, script)
	seedLegacyRows(t, db, dialect)
	useTestDB(t, db, dialect)

	require.NoError(t, upgradeSchema(db, dialect, dsn))
	exerciseCurrentSchema(t)

	var oldRows int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM records WHERE question = 'old question'").Scan(&oldRows))
	require.Equal(t, 1, oldRows, "legacy rows survive the upgrade")

	require.NoError(t, upgradeSchema(db, dialect, dsn), "a second start is a no-op")
}

func TestUpgradeEveryReleasedSqliteSchema(t *testing.T) {
	for version, script := range legacySchemas(t, "sqlite3") {
		t.Run(version, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "muse_bot.db")
			db, err := sql.Open("sqlite3", path)
			require.NoError(t, err)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { db.Close() })

			upgradeLegacy(t, db, "sqlite3", path, script)

			backups, err := filepath.Glob(path + ".bak-*")
			require.NoError(t, err)
			require.Len(t, backups, 1, "an upgrade of an existing database leaves one backup")
			backup, err := sql.Open("sqlite3", backups[0])
			require.NoError(t, err)
			defer backup.Close()
			var oldRows int
			require.NoError(t, backup.QueryRow("SELECT COUNT(*) FROM records").Scan(&oldRows))
			require.Equal(t, 1, oldRows, "the backup holds the pre-upgrade data")
		})
	}
}

func TestUpgradeEveryReleasedMySQLSchema(t *testing.T) {
	base := os.Getenv("MUSEBOT_TEST_MYSQL_DSN")
	if base == "" {
		t.Skip("set MUSEBOT_TEST_MYSQL_DSN=user:pass@tcp(host:port)/ to run the MySQL upgrade matrix")
	}
	admin, err := sql.Open("mysql", base)
	require.NoError(t, err)
	defer admin.Close()
	for version, script := range legacySchemas(t, "mysql") {
		t.Run(version, func(t *testing.T) {
			name := "musebot_upgrade_" + strings.NewReplacer(".", "_", "-", "_").Replace(version)
			_, err := admin.Exec("DROP DATABASE IF EXISTS " + name)
			require.NoError(t, err)
			_, err = admin.Exec("CREATE DATABASE " + name + " CHARACTER SET utf8mb4")
			require.NoError(t, err)
			t.Cleanup(func() { _, _ = admin.Exec("DROP DATABASE IF EXISTS " + name) })

			dsn := fmt.Sprintf("%s%s?charset=utf8mb4", base, name)
			db, err := sql.Open("mysql", dsn)
			require.NoError(t, err)
			t.Cleanup(func() { db.Close() })

			upgradeLegacy(t, db, "mysql", dsn, script)
		})
	}
}

func TestFreshDatabaseNeedsNoBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fresh.db")
	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	defer db.Close()
	useTestDB(t, db, "sqlite3")

	require.NoError(t, upgradeSchema(db, "sqlite3", path))
	exerciseCurrentSchema(t)
	backups, err := filepath.Glob(path + ".bak-*")
	require.NoError(t, err)
	require.Empty(t, backups)
}
