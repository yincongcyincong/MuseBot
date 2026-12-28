package migrate

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

var testSchema = Schema{
	Tables: []Table{{Name: "items", SQLite: `CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL DEFAULT '', size INTEGER NOT NULL DEFAULT 0)`}},
	Columns: []Column{
		{Table: "items", Name: "name", SQLite: "TEXT NOT NULL DEFAULT ''"},
		{Table: "items", Name: "size", SQLite: "INTEGER NOT NULL DEFAULT 0"},
	},
	Indexes: []Index{{Table: "items", Name: "idx_items_name", Columns: []string{"name"}}},
}

func openSQLite(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db, path
}

func TestUpgradeCreatesFreshSchemaWithoutBackup(t *testing.T) {
	db, path := openSQLite(t)
	result, err := Upgrade(db, SQLite, path, testSchema)
	require.NoError(t, err)
	require.Empty(t, result.Backup)
	require.Equal(t, []string{"create table items", "create index idx_items_name on items"}, result.Changes)

	again, err := Upgrade(db, SQLite, path, testSchema)
	require.NoError(t, err)
	require.Empty(t, again.Changes)
}

func TestUpgradeAddsColumnsAndMovesMisplacedIndex(t *testing.T) {
	db, path := openSQLite(t)
	_, err := db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY);
		CREATE TABLE other (name TEXT);
		CREATE INDEX idx_items_name ON other(name);
		INSERT INTO items (id) VALUES (7);`)
	require.NoError(t, err)

	result, err := Upgrade(db, SQLite, path, testSchema)
	require.NoError(t, err)
	require.Equal(t, []string{
		"add column items.name",
		"add column items.size",
		"move index idx_items_name from other to items",
	}, result.Changes)
	require.FileExists(t, result.Backup)

	var name string
	var size int
	require.NoError(t, db.QueryRow("SELECT name, size FROM items WHERE id = 7").Scan(&name, &size))
	require.Equal(t, "", name)
	require.Equal(t, 0, size)
	owner, err := indexOwner(db, SQLite, "items", "idx_items_name")
	require.NoError(t, err)
	require.Equal(t, "items", owner)
}

func TestFailedSQLiteUpgradeRollsBack(t *testing.T) {
	db, path := openSQLite(t)
	_, err := db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY)`)
	require.NoError(t, err)
	broken := testSchema
	broken.Columns = append([]Column{}, testSchema.Columns...)
	broken.Columns = append(broken.Columns, Column{Table: "items", Name: "bad", SQLite: "NOT A TYPE ((("})

	_, err = Upgrade(db, SQLite, path, broken)
	require.ErrorContains(t, err, "add column items.bad")
	exists, err := columnExists(db, SQLite, "items", "name")
	require.NoError(t, err)
	require.False(t, exists, "earlier steps are rolled back with the failed one")
}

func TestSQLiteBackupPath(t *testing.T) {
	for dsn, want := range map[string]string{
		"/data/muse_bot.db":                      "/data/muse_bot.db",
		"file:/data/muse_bot.db?_busy_timeout=9": "/data/muse_bot.db",
		":memory:":                               "",
		"file::memory:?cache=shared":             "",
		"file:test.db?mode=memory":               "",
		"":                                       "",
	} {
		require.Equal(t, want, sqliteFile(dsn), dsn)
	}
}

func TestUnsupportedDialect(t *testing.T) {
	db, _ := openSQLite(t)
	_, err := Upgrade(db, "postgres", "", testSchema)
	require.ErrorContains(t, err, "unsupported database type")
}
