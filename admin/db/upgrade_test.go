package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/admin/conf"
	"github.com/yincongcyincong/MuseBot/db/migrate"
	"github.com/yincongcyincong/MuseBot/utils"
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
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(strings.ToLower(stmt), "insert into") {
			continue
		}
		_, err := db.Exec(stmt)
		require.NoError(t, err, stmt)
	}
}

const legacyPassword = "legacy-secret"

func seedLegacyAdmin(t *testing.T, db *sql.DB, dialect string) {
	t.Helper()
	table := "users"
	if ok, err := migrate.ColumnExists(db, dialect, "admin_users", "username"); err == nil && ok {
		table = "admin_users"
	}
	insertRow(t, db, dialect, table, map[string]any{
		"id": 1, "username": "ops", "password": utils.MD5(legacyPassword), "create_time": 1, "update_time": 1,
	})
	insertRow(t, db, dialect, "bot", map[string]any{"address": "http://10.0.0.5:36060"})
}

func insertRow(t *testing.T, db *sql.DB, dialect, table string, values map[string]any) {
	t.Helper()
	query := `SELECT name, "notnull" = 1 AND dflt_value IS NULL AND pk = 0 FROM pragma_table_info(?)`
	if dialect == "mysql" {
		query = `SELECT COLUMN_NAME, IS_NULLABLE = 'NO' AND COLUMN_DEFAULT IS NULL AND COLUMN_KEY <> 'PRI'
			FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`
	}
	rows, err := db.Query(query, table)
	require.NoError(t, err)
	var names []string
	var args []any
	for rows.Next() {
		var name string
		var required bool
		require.NoError(t, rows.Scan(&name, &required))
		if value, ok := values[name]; ok {
			names, args = append(names, name), append(args, value)
		} else if required {
			names, args = append(names, name), append(args, "")
		}
	}
	require.NoError(t, rows.Close())
	_, err = db.Exec("INSERT INTO "+table+" ("+strings.Join(names, ", ")+") VALUES (?"+strings.Repeat(", ?", len(args)-1)+")", args...)
	require.NoError(t, err, table)
}

func upgradeLegacyAdmin(t *testing.T, db *sql.DB, dialect, dsn, script string) {
	t.Helper()
	prevDB, prevType := DB, conf.BaseConfInfo.DBType
	DB, conf.BaseConfInfo.DBType = db, dialect
	t.Cleanup(func() { DB, conf.BaseConfInfo.DBType = prevDB, prevType })

	execLegacy(t, db, script)
	seedLegacyAdmin(t, db, dialect)

	require.NoError(t, upgradeSchema(db, dialect, dsn))
	require.NoError(t, ensureAdminUser())
	require.NoError(t, ensureDefaultBot())

	user, err := GetUserByUsername("ops")
	require.NoError(t, err, "the legacy admin account is kept")
	ok, _ := VerifyPassword(legacyPassword, user.Password)
	require.True(t, ok, "the legacy password still works")
	var admins int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM admin_users").Scan(&admins))
	require.Equal(t, 1, admins, "no default admin is added next to the legacy one")

	bots, total, err := ListBots(0, 10, "")
	require.NoError(t, err)
	require.Equal(t, 1, total, "the legacy bot is kept and no default bot is seeded")
	require.Equal(t, "http://10.0.0.5:36060", bots[0].Address)
	require.NoError(t, CreateBot("http://127.0.0.1:1", "new", "", "", "", "-a"))
	require.NoError(t, UpdateBotCommand(bots[0].ID, "-bot_name=old"))

	require.NoError(t, upgradeSchema(db, dialect, dsn), "a second start is a no-op")
}

func TestUpgradeEveryReleasedAdminSqliteSchema(t *testing.T) {
	for version, script := range legacySchemas(t, "sqlite3") {
		t.Run(version, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "muse_bot_admin.db")
			db, err := sql.Open("sqlite3", path)
			require.NoError(t, err)
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { db.Close() })
			upgradeLegacyAdmin(t, db, "sqlite3", path, script)
		})
	}
}

func TestUpgradeEveryReleasedAdminMySQLSchema(t *testing.T) {
	base := os.Getenv("MUSEBOT_TEST_MYSQL_DSN")
	if base == "" {
		t.Skip("set MUSEBOT_TEST_MYSQL_DSN=user:pass@tcp(host:port)/ to run the MySQL upgrade matrix")
	}
	server, err := sql.Open("mysql", base)
	require.NoError(t, err)
	defer server.Close()
	for version, script := range legacySchemas(t, "mysql") {
		t.Run(version, func(t *testing.T) {
			name := "musebot_admin_upgrade_" + strings.NewReplacer(".", "_", "-", "_").Replace(version)
			_, err := server.Exec("DROP DATABASE IF EXISTS " + name)
			require.NoError(t, err)
			_, err = server.Exec("CREATE DATABASE " + name + " CHARACTER SET utf8mb4")
			require.NoError(t, err)
			t.Cleanup(func() { _, _ = server.Exec("DROP DATABASE IF EXISTS " + name) })

			dsn := fmt.Sprintf("%s%s?charset=utf8mb4", base, name)
			db, err := sql.Open("mysql", dsn)
			require.NoError(t, err)
			t.Cleanup(func() { db.Close() })
			upgradeLegacyAdmin(t, db, "mysql", dsn, script)
		})
	}
}
